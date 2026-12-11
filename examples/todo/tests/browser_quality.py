"""Browser checks for the local task list. See the quality walkthrough for setup."""
import argparse
from contextlib import closing
from datetime import date, timedelta
from math import ceil
from pathlib import Path
import sqlite3
import subprocess
import tempfile

from playwright.sync_api import expect, sync_playwright

from acceptance import running


def tab_to(page, role, name):
    control = page.get_by_role(role, name=name, exact=True)
    expect(control).to_have_count(1)
    for _ in range(80):
        page.keyboard.press("Tab")
        if control.evaluate("el => el === document.activeElement"):
            assert control.evaluate("""el => el.matches(':focus-visible') &&
                parseFloat(getComputedStyle(el).outlineWidth) > 0"""), name
            return
    raise AssertionError(f"Tab did not reach {name!r}")


def keyboard_activate(page, role, name):
    tab_to(page, role, name)
    page.keyboard.press("Enter")


def keyboard_journey(page, base):
    page.goto(base + "/lists")
    for title in ("Mail parcel", "Mail parcel label"):
        tab_to(page, "textbox", "New task")
        page.keyboard.type(title)
        keyboard_activate(page, "button", "Add task")
        expect(page.locator("p.task", has_text=title).last).to_be_visible()
    keyboard_activate(page, "button", "Add to Today · Mail parcel")
    keyboard_activate(page, "link", "Today")
    expect(page.locator("p.task")).to_have_text(["Mail parcel"])
    keyboard_activate(page, "button", "Remove from Today · Mail parcel")
    expect(page.get_by_text("No tasks chosen for today.", exact=False)).to_be_visible()
    keyboard_activate(page, "link", "Inbox")
    expect(page.get_by_role("button", name="Add to Today · Mail parcel", exact=True)).to_be_visible()
    expect(page.get_by_role("button", name="Add to Today · Mail parcel label", exact=True)).to_be_visible()


def seed(db):
    today = date.today()
    with closing(sqlite3.connect(db)) as conn, conn:
        for n in range(1, 201):
            task_id = conn.execute("INSERT INTO tasks(title, completed) VALUES (?, ?)",
                                   (f"Errand {n}", n > 160)).lastrowid
            if n > 20:
                conn.execute("INSERT INTO task_filing VALUES (?, ?)", (task_id, f"List {n % 5}"))
            if n <= 15:
                day = today if n <= 10 else today - timedelta(days=1)
                conn.execute("INSERT INTO task_plan VALUES (?, ?)", (task_id, day.isoformat()))


def elapsed(page):
    # The destination is ready and has had a paint opportunity.
    return page.evaluate("""() => new Promise(resolve => requestAnimationFrame(() =>
        requestAnimationFrame(() => resolve(performance.timeOrigin + performance.now() -
            Number(sessionStorage.getItem('quality-start'))))))""")


def timings(page, base, db, check_budget):
    seed(db)
    page.goto(base)
    expect(page.get_by_role("region", name="Appointments")).to_contain_text("Dentist")
    expect(page.get_by_role("region", name="My plan").locator(".task")).to_have_count(10)
    expect(page.get_by_role("region", name="Suggestions").locator(".task")).to_have_count(5)
    captures, plans = [], []
    for i in range(35):
        page.goto(base + "/lists")
        title = f"Timed parcel {i}"
        page.get_by_label("New task").fill(title)
        page.locator("form.add").evaluate("""el => el.addEventListener('submit', () =>
            sessionStorage.setItem('quality-start', performance.timeOrigin + performance.now()))""")
        page.get_by_role("button", name="Add task", exact=True).click()
        page.get_by_text(title, exact=True).first.wait_for()
        capture_ms = elapsed(page)
        today = page.get_by_role("link", name="Today", exact=True)
        today.evaluate("""el => el.addEventListener('click', () =>
            sessionStorage.setItem('quality-start', performance.timeOrigin + performance.now()))""")
        today.click()
        expect(page.get_by_role("button", name="Remove from Today · Errand 1", exact=True)).to_be_enabled()
        plan_ms = elapsed(page)
        with closing(sqlite3.connect(db)) as conn, conn:
            conn.execute("DELETE FROM tasks WHERE title = ?", (title,))
        if i >= 5:
            captures.append(capture_ms)
            plans.append(plan_ms)
    for label, samples in (("Capture", captures), ("Open Today", plans)):
        p95 = sorted(samples)[ceil(.95 * len(samples)) - 1]
        print(f"{label}: p95 {p95:.0f} ms ({len(samples)} observations)")
        if check_budget:
            limit = 150 if label == "Capture" else 125
            assert p95 <= limit, f"{label} exceeded the reference budget of {limit} ms"


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--check-budget", action="store_true", help="enforce the reference machine targets")
    args = parser.parse_args()
    with tempfile.TemporaryDirectory() as directory, sync_playwright() as playwright:
        tmp = Path(directory)
        binary = tmp / "todo"
        subprocess.run(["go", "build", "-o", binary, "."], check=True,
                       cwd=Path(__file__).resolve().parents[1] / "app")
        browser = playwright.chromium.launch(channel="chrome")
        print(f"Chrome {browser.version}")
        page = browser.new_page(viewport={"width": 1280, "height": 800})
        with running(binary, tmp / "keyboard.sqlite") as base:
            keyboard_journey(page, base)
        print("Keyboard journey and accessible control names passed.")
        db = tmp / "timing.sqlite"
        calendar = tmp / "calendar.csv"
        calendar.write_text(f"date,time,title\n{date.today()},14:00,Dentist\n", encoding="utf-8")
        with running(binary, db, calendar=calendar) as base:
            timings(page, base, db, args.check_budget)
        browser.close()


if __name__ == "__main__":
    main()
