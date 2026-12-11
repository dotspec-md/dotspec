"""Submit the task-list forms to one local database across independent processes.

The actions combine Task, Task list, Day plan and Follow-up. The cue shown on
each date comes from specs/requirements/follow-up.requirement.spec.md. The
live and restarted list comparisons exercise specs/requirements/resume-list.requirement.spec.md
and specs/requirements/restart.requirement.spec.md. The failed saves exercise
app/specs/requirements/acknowledge-after-commit.requirement.spec.md.
"""
from contextlib import closing, contextmanager
from datetime import date, datetime, timedelta, timezone
from html.parser import HTMLParser
from pathlib import Path
import os
import sqlite3
import subprocess
import tempfile
import time
from urllib.error import HTTPError
from urllib.parse import urlencode
from urllib.request import urlopen


class TaskPage(HTMLParser):
    def __init__(self, body):
        super().__init__()
        self.body = body
        self.forms = {}
        self.links = set()
        self.form = None
        self.titles = []
        self.in_title = False
        self.item_text = {}
        self.item = None
        self.feed(body)

    def handle_starttag(self, tag, attrs):
        attrs = dict(attrs)
        if tag == "li":
            self.item = []
        if tag == "a":
            self.links.add(attrs["href"])
        if tag == "form":
            assert attrs["method"].lower() == "post"
            self.form = {}
            action = attrs["action"]
            self.forms[action] = self.form
            if self.item is not None and action.endswith("/rename"):
                self.item_text[action.removesuffix("/rename")] = self.item
        if tag == "input" and self.form is not None:
            self.form[attrs["name"]] = attrs.get("value", "")
        if tag == "p" and attrs.get("class") == "task":
            self.in_title = True

    def handle_data(self, data):
        if self.item is not None:
            self.item.append(data)
        if self.in_title:
            self.titles.append(data)

    def handle_endtag(self, tag):
        if tag == "li":
            self.item = None
        if tag == "form":
            self.form = None
        if tag == "p":
            self.in_title = False

    def text_for(self, entry):
        return " ".join(" ".join(self.item_text[entry]).split())

    def entries(self):
        entries = {action.removesuffix("/rename"): fields["title"]
                   for action, fields in self.forms.items() if action.endswith("/rename")}
        assert sorted(entries.values()) == sorted(self.titles), "visible titles differ from editable entries"
        return entries


@contextmanager
def running(binary, db, *, zone=None, calendar=None):
    env = os.environ.copy()
    if zone:
        env["TZ"] = zone
    with tempfile.TemporaryFile() as errors, (db.parent / "address").open("wb") as address:
        args = [binary, "-port", "0", "-db", db]
        if calendar:
            args.extend(["-calendar", calendar])
        process = subprocess.Popen(args, stdout=address, stderr=errors, env=env)
        try:
            deadline = time.monotonic() + 30
            while time.monotonic() < deadline:
                if process.poll() is not None:
                    errors.seek(0)
                    raise RuntimeError(errors.read().decode())
                line = (db.parent / "address").read_bytes()
                if line.endswith(b"\n"):
                    yield line.decode().strip()
                    break
                time.sleep(0.025)
            else:
                raise TimeoutError("task list did not start")
        finally:
            process.kill()
            process.wait(timeout=10)


def page(base, path="/open", data=None):
    with urlopen(base + path, data, timeout=10) as response:
        return TaskPage(response.read().decode())


def submit(base, current, action, **fields):
    form = current.forms[action].copy()
    assert fields.keys() <= form.keys(), f"missing inputs on {action}"
    form.update(fields)
    return page(base, action, urlencode(form).encode())


def rejected(status, base, current, action, *, message=None, **fields):
    try:
        submit(base, current, action, **fields)
    except HTTPError as error:
        with error:
            assert error.code == status, (action, error.code)
            if message:
                body = error.read().decode()
                assert message in body, (action, body)
            return error.url
    else:
        raise AssertionError(f"{action} accepted a submission that should return {status}")


def add(base, title):
    start = page(base)
    before = start.entries()
    current = submit(base, start, "/tasks", title=title)
    after = current.entries()
    entry, = after.keys() - before.keys()
    assert after == before | {entry: title.strip()}
    return current, entry


def expect_waiting(waiting, entry, reason, follow_up, cue):
    text = waiting.text_for(entry)
    assert reason in text and follow_up in text, (entry, text)
    form = waiting.forms[entry + "/update-follow-up"]
    assert form["waiting_for"] == reason and form["follow_up"] == follow_up, (entry, form)
    assert cue in text, (entry, text)
    other = "Upcoming" if cue == "Follow up now" else "Follow up now"
    assert other not in text, (entry, text)


def verify_errands(binary, db):
    with running(binary, db) as base:
        _, books = add(base, "Return the library books")
        current, parcel = add(base, "Mail the parcel")
        submit(base, current, books + "/complete")

    with running(binary, db) as base:
        assert page(base).entries() == {parcel: "Mail the parcel"}, "restart lost or changed open tasks"
        completed = page(base, "/completed")
        assert completed.entries() == {books: "Return the library books"}
        submit(base, completed, books + "/reopen")
        assert page(base).entries() == {books: "Return the library books", parcel: "Mail the parcel"}
        for entry in (books, parcel):
            submit(base, page(base), entry + "/complete")
        with urlopen(base + "/open", timeout=10) as response:
            assert "No open tasks." in response.read().decode()
        with closing(sqlite3.connect(db)) as connection:
            connection.execute("DROP VIEW task_list")
        try:
            page(base)
        except HTTPError as error:
            with error:
                assert error.code == 500
                message = error.read().decode()
                assert "Could not access the task list." in message and "No open tasks." not in message
        else:
            raise AssertionError("unreadable list returned success")


def verify(binary, db):
    with running(binary, db) as base:
        current = page(base)
        assert current.entries() == {} and {"/waiting", "/completed"} <= current.links
        rejected(400, base, current, "/tasks", title="  ")
        current, errand = add(base, "Call the plumber")
        rejected(400, base, current, errand + "/rename", title=" ")
        assert page(base).entries() == {errand: "Call the plumber"}
        current = submit(base, current, errand + "/rename", title="  Call Pat & Lee <today>  ")
        submit(base, current, errand + "/complete")
        _, keys = add(base, "  Collect keys  ")
        current, repair = add(base, "Arrange repair")
        today = date.today()
        visit_day = today.isoformat()
        parts_day = (today + timedelta(days=7)).isoformat()
        yesterday = (today - timedelta(days=1)).isoformat()

        # An incomplete handoff leaves the errand actionable.
        for reason, day in [("   ", visit_day), ("Visit time", ""), ("Visit time", "2025-02-29")]:
            rejected(400, base, current, repair + "/wait", waiting_for=reason, follow_up=day)
            assert page(base).entries()[repair] == "Arrange repair" and not page(base, "/waiting").entries()

        after_wait = submit(base, current, repair + "/wait", waiting_for="  Visit time from Lee  ", follow_up=visit_day)
        assert after_wait.entries() == {keys: "Collect keys"}
        # The Complete button in an earlier Open tab belongs to the old state.
        try:
            submit(base, current, repair + "/complete")
        except HTTPError as conflict:
            with conflict:
                assert conflict.code == 409
                body = conflict.read().decode()
                assert "Your action was not applied" in body
                recovery, = TaskPage(body).links
        else:
            raise AssertionError("stale Complete changed a waiting task")
        task_id = repair.rsplit("/", 1)[1]
        assert recovery == f"/waiting#task-{task_id}"
        waiting = page(base, recovery)
        assert f'id="task-{task_id}"' in waiting.body
        expect_waiting(waiting, repair, "Visit time from Lee", visit_day, "Follow up now")
        waiting = submit(base, waiting, repair + "/rename", title="Book sink repair")
        expect_waiting(waiting, repair, "Visit time from Lee", visit_day, "Follow up now")

        current, parts = add(base, "Get replacement parts")
        submit(base, current, parts + "/wait", waiting_for="Dispatch notice", follow_up=yesterday)
        waiting = page(base, "/waiting")
        expect_waiting(waiting, parts, "Dispatch notice", yesterday, "Follow up now")

        # The supplier promises a delivery receipt next week. Both details change together.
        update = parts + "/update-follow-up"
        rejected(400, base, waiting, update, waiting_for="Delivery receipt", follow_up="")
        expect_waiting(page(base, "/waiting"), parts, "Dispatch notice", yesterday, "Follow up now")
        waiting = submit(base, waiting, update, waiting_for="Delivery receipt", follow_up=parts_day)
        expect_waiting(waiting, parts, "Delivery receipt", parts_day, "Upcoming")

        # Two key collections share a title. Only the second needs a pickup time.
        current, second_keys = add(base, "Collect keys")
        submit(base, current, second_keys + "/wait", waiting_for="Pickup time", follow_up=yesterday)
        assert page(base).entries() == {keys: "Collect keys"}
        waiting = page(base, "/waiting")
        expect_waiting(waiting, second_keys, "Pickup time", yesterday, "Follow up now")
        submit(base, waiting, second_keys + "/delete")
        current, replacement = add(base, "Collect keys")
        assert replacement != second_keys
        assert current.entries() == {keys: "Collect keys", replacement: "Collect keys"}
        rejected(404, base, waiting, second_keys + "/resume", message="entry is no longer on your list")
        submit(base, current, replacement + "/delete")

        # A return while the service runs, including a follow-up to a settled errand.
        completed = page(base, "/completed")
        finished = {errand: "Call Pat & Lee <today>"}
        assert completed.entries() == finished and "/open" in completed.links
        assert submit(base, completed, errand + "/reopen").entries() == {}
        assert page(base).entries() == {keys: "Collect keys"} | finished
        submit(base, page(base), errand + "/complete")

        open_entries = {keys: "Collect keys"}
        waiting_entries = {repair: "Book sink repair", parts: "Get replacement parts"}
        assert page(base).entries() == open_entries
        assert page(base, "/completed").entries() == finished
        waiting = page(base, "/waiting")
        assert waiting.entries() == waiting_entries
        expect_waiting(waiting, repair, "Visit time from Lee", visit_day, "Follow up now")
        expect_waiting(waiting, parts, "Delivery receipt", parts_day, "Upcoming")

    with running(binary, db) as base:
        assert page(base).entries() == open_entries, "restart lost or changed open tasks"
        assert page(base, "/completed").entries() == finished, "restart lost or changed completed tasks"
        waiting = page(base, "/waiting")
        assert waiting.entries() == waiting_entries, "restart lost or changed waiting tasks"
        expect_waiting(waiting, repair, "Visit time from Lee", visit_day, "Follow up now")
        expect_waiting(waiting, parts, "Delivery receipt", parts_day, "Upcoming")

        # Two replies: Lee needs a photo, but the receipt establishes delivery.
        after_resume = submit(base, waiting, repair + "/resume")
        assert after_resume.entries() == {parts: waiting_entries[parts]} and "/open" in after_resume.links
        open_page = page(base)
        assert open_page.entries() == open_entries | {repair: waiting_entries[repair]}
        assert "Visit time from Lee" not in open_page.text_for(repair) and visit_day not in open_page.text_for(repair)
        wait_form = open_page.forms[repair + "/wait"]
        assert wait_form["waiting_for"] == wait_form["follow_up"] == ""
        after_complete = submit(base, after_resume, parts + "/complete")
        assert after_complete.entries() == {} and "/completed" in after_complete.links
        completed = page(base, "/completed")
        assert completed.entries() == finished | {parts: waiting_entries[parts]}
        assert "Delivery receipt" not in completed.text_for(parts) and parts_day not in completed.text_for(parts)
        assert page(base, "/waiting").entries() == {}
        submit(base, completed, parts + "/reopen")
        open_page = page(base)
        assert open_page.entries() == open_entries | waiting_entries
        wait_form = open_page.forms[parts + "/wait"]
        assert wait_form["waiting_for"] == wait_form["follow_up"] == ""


def verify_daily_plan(binary, db):
    calendar = db.with_suffix(".csv")
    west_day = datetime.now(timezone(timedelta(hours=-12))).date().isoformat()
    calendar.write_text(
        f"date,time,title\n{west_day},14:00,Dentist\n{west_day},09:30,School visit\n2000-01-01,12:00,Old lunch\n",
        encoding="utf-8",
    )
    with running(binary, db, zone="Etc/GMT+12", calendar=calendar) as base:
        inbox = submit(base, page(base, "/lists"), "/tasks", title="Return library books")
        books, = inbox.entries()
        inbox = submit(base, inbox, "/tasks", title="Mail parcel")
        parcel, = inbox.entries().keys() - {books}
        today = page(base, "/")
        assert today.entries() == {} and today.forms == {}
        assert today.body.index("09:30</time> · School visit") < today.body.index("14:00</time> · Dentist")
        assert "Old lunch" not in today.body
        inbox = submit(base, inbox, books + "/plan")
        inbox = submit(base, inbox, books + "/move", list="Errands & calls")
        assert inbox.entries() == {parcel: "Mail parcel"}
        named, = [url for url in inbox.links if url.startswith("/lists?")]
        assert page(base, named).entries() == {books: "Return library books"}
        current = page(base, "/")
        assert current.entries() == {books: "Return library books"}
        calendar.write_text(f"date,time,title\n{west_day},15:30,Dentist\n", encoding="utf-8")
        current = page(base, "/")
        assert "15:30</time> · Dentist" in current.body and "14:00" not in current.body
        # Keeping the original plan is a complete response to the changed appointment.
        assert current.entries() == {books: "Return library books"}
        assert page(base, "/").entries() == current.entries()
        assert submit(base, current, books + "/unplan").entries() == {}
        submit(base, page(base, "/lists"), parcel + "/plan")
        revised = page(base, "/")
        assert revised.entries() == {parcel: "Mail parcel"}
        assert "15:30</time> · Dentist" in revised.body
        submit(base, revised, parcel + "/unplan")
        assert page(base, named).entries() == {books: "Return library books"}
        submit(base, page(base, named), books + "/plan")
        calendar.write_text("date,time,title\n", encoding="utf-8")
        assert "No appointments today." in page(base, "/").body
        calendar.write_text(f"date,time,title\n{west_day},25:00,Dentist\n", encoding="utf-8")
        assert "Calendar unavailable" in page(base, "/").body
        calendar.unlink()
        current = page(base, "/")
        assert "Calendar unavailable" in current.body and current.entries() == {books: "Return library books"}
        submit(base, inbox, parcel + "/plan")
        assert page(base, "/").entries() == {books: "Return library books", parcel: "Mail parcel"}
        calendar.write_text(f"date,time,title\n{west_day},16:00,Dentist\n", encoding="utf-8")
        restored = page(base, "/")
        assert restored.entries() == {books: "Return library books", parcel: "Mail parcel"}
        assert "16:00</time> · Dentist" in restored.body and "Calendar unavailable" not in restored.body
        current = submit(base, restored, parcel + "/unplan")
        submit(base, inbox, parcel + "/wait", waiting_for="Pickup time", follow_up=west_day)
        stale = current
    with running(binary, db, zone="Etc/GMT+12") as base:
        current = page(base, "/")
        assert books + "/unplan" in current.forms and parcel + "/plan" in current.forms
        assert page(base, named).entries() == {books: "Return library books"}
    with running(binary, db, zone="Etc/GMT-14") as base:
        current = page(base, "/")
        assert "No tasks chosen for today." in current.body
        assert "Unfinished from an earlier plan" in current.text_for(books)
        assert "Follow-up due" in current.text_for(parcel)
        rejected(409, base, stale, books + "/unplan")
        current = submit(base, current, books + "/plan")
        assert books + "/unplan" in current.forms
        current = submit(base, current, books + "/complete")
        assert books not in current.entries()
        submit(base, page(base, "/completed"), books + "/reopen")
        assert books not in page(base, "/").entries()
        current = submit(base, current, parcel + "/plan")
        assert parcel + "/unplan" in current.forms and parcel in page(base, "/waiting").entries()
        current = submit(base, current, parcel + "/unplan")
        assert "Follow-up due" in current.text_for(parcel) and parcel + "/plan" in current.forms
        submit(base, current, parcel + "/delete")
        assert page(base, "/").entries() == {} and page(base, "/waiting").entries() == {}


def verify_task_across_views(binary, db):
    title = "Book the repair"
    day = date.today().isoformat()
    with running(binary, db) as base:
        inbox = page(base, "/lists")
        rejected(400, base, inbox, "/tasks", title="   ")
        assert page(base, "/lists").entries() == {}
        inbox = submit(base, inbox, "/tasks", title=title)
        repair, = inbox.entries()
        assert page(base).entries() == {repair: title}
        assert page(base, "/waiting").entries() == page(base, "/").entries() == {}

        inbox = submit(base, inbox, "/tasks", title=title)
        other, = inbox.entries().keys() - {repair}
        inbox = submit(base, inbox, repair + "/wait", waiting_for="Visit time", follow_up=day)
        inbox = submit(base, inbox, repair + "/plan")
        assert submit(base, inbox, repair + "/move", list="Home").entries() == {other: title}
        home = "/lists?name=Home"
        assert page(base, home).entries() == page(base, "/waiting").entries() == {repair: title}
        today = page(base, "/")
        assert today.entries() == {repair: title} and repair + "/unplan" in today.forms
        expect_waiting(page(base, "/waiting"), repair, "Visit time", day, "Follow up now")

        today = submit(base, today, repair + "/unplan")
        assert repair + "/plan" in today.forms and "Follow-up due" in today.text_for(repair)
        expect_waiting(page(base, "/waiting"), repair, "Visit time", day, "Follow up now")
        today = submit(base, today, repair + "/plan")
        assert submit(base, today, repair + "/complete").entries() == {}
        assert page(base, "/waiting").entries() == {}
        assert page(base, "/completed").entries() == {repair: title}
        assert page(base).entries() == {other: title}
        saved = page(base, home)
        assert saved.entries() == {repair: title} and repair + "/reopen" in saved.forms
        reopened = submit(base, saved, repair + "/reopen")
        assert reopened.entries() == {repair: title} and repair + "/wait" in reopened.forms
        assert reopened.forms[repair + "/wait"]["waiting_for"] == reopened.forms[repair + "/wait"]["follow_up"] == ""
        assert page(base).entries() == {repair: title, other: title}
        assert page(base, "/lists").entries() == {other: title}
        assert page(base, "/").entries() == page(base, "/waiting").entries() == {}


def verify_inbox_review(binary, db):
    with running(binary, db) as base:
        for title in ("Parcel", "Library books", "Ask Sam", "Weekend"):
            submit(base, page(base, "/lists"), "/tasks", title=title)
        inbox = page(base, "/lists")
        ids = {title: entry for entry, title in inbox.entries().items()}
        inbox = submit(base, inbox, ids["Parcel"] + "/rename", title="Mail the return parcel")
        inbox = submit(base, inbox, ids["Library books"] + "/move", list="Errands")
        inbox = submit(base, inbox, ids["Ask Sam"] + "/delete")
        assert inbox.entries() == {ids["Parcel"]: "Mail the return parcel", ids["Weekend"]: "Weekend"}
        assert page(base, "/lists?name=Errands").entries() == {ids["Library books"]: "Library books"}
        assert page(base, "/").entries() == {}


def verify_grocery_trip(binary, db):
    groceries = "/lists?name=Groceries"
    with running(binary, db) as base:
        ids = {}
        for title in ("Milk", "Bread", "Apples", "Soap", "Coffee"):
            current, entry = add(base, title)
            submit(base, current, entry + "/move", list="Groceries")
            ids[title] = entry
        current = page(base, groceries)
        for title in ("Milk", "Bread"):
            current = submit(base, current, ids[title] + "/complete")

    with running(binary, db) as base:
        current = page(base, groceries)
        assert current.entries() == {entry: title for title, entry in ids.items()}
        for title, entry in ids.items():
            assert ("Completed" in current.text_for(entry)) == (title in ("Milk", "Bread"))
        for title in ("Apples", "Coffee", "Soap"):
            current = submit(base, current, ids[title] + "/complete")
        current = submit(base, current, ids["Coffee"] + "/reopen")
        assert "Completed" not in current.text_for(ids["Coffee"])
        assert page(base, "/open").entries() == {ids["Coffee"]: "Coffee"}
        assert page(base, "/completed").entries() == {
            entry: title for title, entry in ids.items() if title != "Coffee"
        }


def verify_plan_after_absence(binary, db):
    with running(binary, db) as base:
        current, books = add(base, "Return library books")
        current, parcel = add(base, "Mail parcel")
        current = submit(base, current, books + "/plan")
        submit(base, current, parcel + "/plan")
        current = submit(base, page(base, "/"), parcel + "/unplan")
        assert current.entries() == {books: "Return library books"}

    # Represent three days away by aging the saved selection while the service is stopped.
    with closing(sqlite3.connect(db)) as connection:
        connection.execute("UPDATE task_plan SET day = date(day, '-3 days')")
        connection.commit()

    with running(binary, db) as base:
        today = page(base, "/")
        assert "No tasks chosen for today." in today.body
        assert today.entries() == {books: "Return library books"}
        assert "Unfinished from an earlier plan" in today.text_for(books)
        assert books + "/plan" in today.forms
        assert page(base, "/lists").entries() == page(base, "/open").entries() == {
            books: "Return library books", parcel: "Mail parcel"
        }


def verify_changed_day(binary, db):
    # UTC+14 is 26 hours ahead of UTC-12. A date due in the eastern zone
    # is still in the future in the western zone, even near either midnight.
    east = timezone(timedelta(hours=14))
    day = datetime.now(east).date().isoformat()
    with running(binary, db, zone="Etc/GMT+12") as base:
        current, room = add(base, "Reserve library room")
        submit(base, current, room + "/wait", waiting_for="Room confirmation", follow_up=day)
        expect_waiting(page(base, "/waiting"), room, "Room confirmation", day, "Upcoming")
    with running(binary, db, zone="Etc/GMT-14") as base:
        waiting = page(base, "/waiting")
        assert waiting.entries() == {room: "Reserve library room"}
        expect_waiting(waiting, room, "Room confirmation", day, "Follow up now")


def verify_follow_up_calendar(binary, db):
    with running(binary, db) as base:
        current, visit = add(base, "Arrange a visit")
        submit(base, current, visit + "/wait", waiting_for="Visit time", follow_up="10000-02-29")
        waiting = page(base, "/waiting")
        expect_waiting(waiting, visit, "Visit time", "10000-02-29", "Upcoming")
        rejected(400, base, waiting, visit + "/update-follow-up", follow_up="10100-02-29")
        expect_waiting(page(base, "/waiting"), visit, "Visit time", "10000-02-29", "Upcoming")


def verify_failed_save(binary, db, decision, failing_write):
    day = date.today().isoformat()
    with running(binary, db) as base:
        current, repair = add(base, "Book sink repair")
        submit(base, current, repair + "/wait", waiting_for="Visit time", follow_up=day)
        submit(base, page(base, "/waiting"), repair + "/plan")

    with closing(sqlite3.connect(db)) as connection:
        connection.execute(f"""CREATE TRIGGER simulated_failure BEFORE {failing_write}
                               BEGIN SELECT RAISE(ABORT, 'simulated write failure'); END""")

    with running(binary, db) as base:
        waiting = page(base, "/waiting")
        action = f"{repair}/{decision}"
        assert rejected(500, base, waiting, action, message="Could not access the task list.") == base + action, \
            f"failed {decision} redirected"
        waiting = page(base, "/waiting")
        assert waiting.entries() == {repair: "Book sink repair"}
        expect_waiting(waiting, repair, "Visit time", day, "Follow up now")
        assert repair + "/unplan" in page(base, "/").forms
        assert page(base).entries() == page(base, "/completed").entries() == {}


def run(app):
    with tempfile.TemporaryDirectory() as tmp:
        binary = Path(tmp) / ("todo.exe" if os.name == "nt" else "todo")
        subprocess.run(["go", "build", "-mod=readonly", "-o", binary, "."], cwd=app, check=True)
        subprocess.run(["go", "test", "-mod=readonly", "-run", "^TestFollowUpDate", "."], cwd=app, check=True)
        verify_errands(binary, Path(tmp) / "errands.sqlite")
        verify_task_across_views(binary, Path(tmp) / "views.sqlite")
        verify_inbox_review(binary, Path(tmp) / "inbox.sqlite")
        verify_grocery_trip(binary, Path(tmp) / "groceries.sqlite")
        verify_plan_after_absence(binary, Path(tmp) / "absent.sqlite")
        verify(binary, Path(tmp) / "tasks.sqlite")
        verify_follow_up_calendar(binary, Path(tmp) / "dates.sqlite")
        # Complete fails at its second write, after the waiting details were removed in the same transaction.
        verify_failed_save(binary, Path(tmp) / "failed-completion.sqlite", "complete", "UPDATE OF completed ON tasks")
        # Resume fails at its only write, the removal of the waiting details.
        verify_failed_save(binary, Path(tmp) / "failed-resume.sqlite", "resume", "DELETE ON pending_replies")
        if os.name == "posix":  # Go on Unix reads the process's TZ setting.
            verify_daily_plan(binary, Path(tmp) / "plan.sqlite")
            verify_changed_day(binary, Path(tmp) / "calendar.sqlite")


if __name__ == "__main__":
    run(Path(__file__).resolve().parents[1] / "app")
    print("Task forms and persistence across process restart passed.")
