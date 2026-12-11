package application

import (
	"database/sql"
	"errors"
	"slices"
	"testing"

	"github.com/dotspec-md/dotspec/examples/todo/app/internal/calendar"
	"github.com/dotspec-md/dotspec/examples/todo/app/internal/tasklists"
	_ "github.com/ncruces/go-sqlite3/driver"
)

func testDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func TestOpenSavedList(t *testing.T) {
	db := testDB(t)
	app, err := New(db, calendar.CSV(""), "2026-12-11")
	if err != nil {
		t.Fatal(err)
	}
	err = app.Change(t.Context(), Command{Change: tasklists.Change{Title: "Return the books", List: "Errands"}})
	if err != nil {
		t.Fatal(err)
	}
	open := func(name string) (*Application, View) {
		t.Helper()
		app, err := New(db, calendar.CSV(""), "2026-12-11")
		if err != nil {
			t.Fatal(err)
		}
		view, err := app.Review(t.Context(), "lists", name)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(view.Names, []string{name}) || len(view.Tasks) != 1 || view.Tasks[0].Title != "Return the books" {
			t.Fatalf("unexpected saved list: %+v", view)
		}
		return app, view
	}
	app, errands := open("Errands")
	err = app.Change(t.Context(), Command{
		Change:           tasklists.Change{Action: "rename-list", Home: "Errands", List: "Library"},
		ExpectedRevision: errands.ListRevision,
	})
	if err != nil {
		t.Fatal(err)
	}
	app, library := open("Library")
	if library.Tasks[0].ID != errands.Tasks[0].ID || library.Tasks[0].Revision == errands.Tasks[0].Revision {
		t.Fatalf("unexpected saved task: %+v", library.Tasks[0])
	}
	// An old form must not restore the old list name after a rename.
	err = app.Change(t.Context(), Command{
		Change:        tasklists.Change{ID: errands.Tasks[0].ID, Action: "move", List: "Errands"},
		ExpectedState: "open", ExpectedRevision: errands.Tasks[0].Revision,
	})
	var conflict *Conflict
	if !errors.As(err, &conflict) {
		t.Fatalf("expected a conflict, got %v", err)
	}
}

func TestCaptureAndChooseRollback(t *testing.T) {
	db := testDB(t)
	const day = "2026-12-11"
	app, err := New(db, calendar.CSV(""), day)
	if err != nil {
		t.Fatal(err)
	}
	err = app.Change(t.Context(), Command{Change: tasklists.Change{Action: "create-list", List: "Errands"}})
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`CREATE TRIGGER reject_choice BEFORE INSERT ON task_plan
		BEGIN SELECT RAISE(ABORT, 'failed selection'); END`)
	if err != nil {
		t.Fatal(err)
	}
	cmd := Command{
		Change:      tasklists.Change{Title: "Return the books", List: "Errands", Deadline: day},
		ChooseToday: true, ExpectedDay: day,
	}
	if err := app.Change(t.Context(), cmd); err == nil {
		t.Fatal("accepted a failed selection")
	}
	view, err := app.Review(t.Context(), "open", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(view.Tasks) != 0 || !slices.Equal(view.Names, []string{"Errands"}) {
		t.Fatalf("failed save altered the empty list: %+v", view)
	}
	if _, err := db.Exec("DROP TRIGGER reject_choice"); err != nil {
		t.Fatal(err)
	}
	if err := app.Change(t.Context(), cmd); err != nil {
		t.Fatal(err)
	}
	today, err := app.Review(t.Context(), "today", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(today.Tasks) != 1 || !today.Tasks[0].DueToday || today.Tasks[0].ListName != "Errands" || len(today.Suggestions) != 0 {
		t.Fatalf("expected one chosen task after retry: %+v", today)
	}
}

func TestUpcomingOrdersEachTaskByItsEarliestDate(t *testing.T) {
	db := testDB(t)
	app, err := New(db, calendar.CSV(""), "2026-12-11")
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`
		INSERT INTO tasks (id, title, deadline, completed) VALUES
			(1, 'Wait for pickup', '2026-12-15', 0),
			(2, 'Book the repair', '2026-12-10', 0),
			(3, 'Get stamps', '', 0),
			(4, 'Return books', '2026-12-09', 1),
			(5, 'Meet contractor', '', 0);
		INSERT INTO pending_replies (task_id, waiting_for, follow_up) VALUES
			(1, 'Parcel receipt', '2026-12-11'),
			(2, 'Estimate', '2026-12-14'),
			(5, 'Arrival time', '2026-12-13');`)
	if err != nil {
		t.Fatal(err)
	}
	view, err := app.Review(t.Context(), "upcoming", "")
	if err != nil {
		t.Fatal(err)
	}
	var ids []int64
	for _, item := range view.Tasks {
		ids = append(ids, item.ID)
	}
	if !slices.Equal(ids, []int64{2, 1, 5}) {
		t.Fatalf("unexpected upcoming tasks: %v", ids)
	}
}
