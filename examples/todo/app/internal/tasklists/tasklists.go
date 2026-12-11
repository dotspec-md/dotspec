// Package tasklists owns task identity, filing, progress and follow-up decisions.
package tasklists

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"strings"

	"github.com/dotspec-md/dotspec/examples/todo/app/internal/localdate"
)

type Task struct {
	ID, Revision           int64
	Title, State, ListName string
	WaitingFor, FollowUp   string
	FollowUpNow            bool
	Deadline               string
	Overdue, DueToday      bool
}

type Change struct {
	ID                             int64
	Action, Title, List, Home      string
	WaitingFor, FollowUp, Deadline string
}

var (
	ErrTitle         = errors.New("Enter a task name.")
	ErrList          = errors.New("Enter a list name.")
	ErrDuplicateList = errors.New("A list with that name already exists.")
	ErrListChanged   = errors.New("This list has changed. Review your lists and try again.")
	ErrDeadline      = errors.New("Enter a valid deadline or clear the date.")
	ErrFollowUp      = errors.New("Enter the expected reply and a valid follow-up date.")
	ErrUnknown       = errors.New("unknown task action")
)

const Schema = `CREATE TABLE IF NOT EXISTS tasks (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    title TEXT NOT NULL,
    completed INTEGER NOT NULL DEFAULT 0 CHECK (completed IN (0, 1)),
    revision INTEGER NOT NULL DEFAULT 1,
    deadline TEXT NOT NULL DEFAULT ''
);
CREATE TABLE IF NOT EXISTS pending_replies (
    task_id INTEGER PRIMARY KEY REFERENCES tasks(id),
    waiting_for TEXT NOT NULL,
    follow_up TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS task_filing (
    task_id INTEGER PRIMARY KEY REFERENCES tasks(id) ON DELETE CASCADE,
    name TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS task_lists (
    revision INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT UNIQUE NOT NULL
);
CREATE VIEW IF NOT EXISTS task_list AS
    SELECT id, title, waiting_for, follow_up,
        CASE WHEN completed THEN 'completed'
             WHEN task_id IS NOT NULL THEN 'waiting'
             ELSE 'open' END AS state
    FROM tasks LEFT JOIN pending_replies ON task_id = id;`

var allowedStates = map[string][]string{
	"move":             {"open", "waiting", "completed"},
	"wait":             {"open"},
	"resume":           {"waiting"},
	"update-follow-up": {"waiting"},
	"complete":         {"open", "waiting"},
	"reopen":           {"completed"},
	"rename":           {"open", "waiting", "completed"},
	"deadline":         {"open", "waiting"},
	"delete":           {"open", "waiting", "completed"},
}

func Known(action string) bool { return allowedStates[action] != nil }

func Allows(action, state string) bool { return slices.Contains(allowedStates[action], state) }

func Current(ctx context.Context, tx *sql.Tx, id int64) (Task, error) {
	t := Task{ID: id}
	err := tx.QueryRowContext(ctx, `SELECT state, task_list.title, revision
		FROM task_list JOIN tasks USING(id) WHERE id=?`, id).Scan(&t.State, &t.Title, &t.Revision)
	return t, err
}

func Tasks(ctx context.Context, tx *sql.Tx, day string) ([]Task, error) {
	rows, err := tx.QueryContext(ctx, `SELECT id, task_list.title, state, revision, deadline,
		coalesce(waiting_for,''), coalesce(follow_up,''), coalesce(name,'Inbox')
		FROM task_list JOIN tasks USING(id)
		LEFT JOIN task_filing ON task_filing.task_id=id ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var tasks []Task
	for rows.Next() {
		var t Task
		if err := rows.Scan(&t.ID, &t.Title, &t.State, &t.Revision, &t.Deadline, &t.WaitingFor, &t.FollowUp, &t.ListName); err != nil {
			return nil, err
		}
		t.FollowUpNow = t.State == "waiting" && localdate.Compare(t.FollowUp, day) <= 0
		if t.Deadline != "" && t.State != "completed" {
			distance := localdate.Compare(t.Deadline, day)
			t.Overdue = distance < 0
			t.DueToday = distance == 0
		}
		tasks = append(tasks, t)
	}
	return tasks, rows.Err()
}

// NextDate is the earliest reason to revisit this task in Upcoming.
func (t Task) NextDate() string {
	if t.State == "completed" {
		return ""
	}
	if t.Deadline == "" || (t.FollowUp != "" && localdate.Compare(t.FollowUp, t.Deadline) < 0) {
		return t.FollowUp
	}
	return t.Deadline
}

func Capture(ctx context.Context, tx *sql.Tx, change Change, expectedRevision int64) (int64, error) {
	title := strings.TrimSpace(change.Title)
	if title == "" {
		return 0, ErrTitle
	}
	if change.Deadline != "" && !localdate.Valid(change.Deadline) {
		return 0, ErrDeadline
	}
	// A form from a renamed list must not silently recreate the old list.
	if change.Home != "" && change.Home != "Inbox" {
		var current bool
		err := tx.QueryRowContext(ctx, `SELECT EXISTS(
			SELECT 1 FROM task_lists WHERE name = ? AND revision = ?
		)`, change.Home, expectedRevision).Scan(&current)
		if err != nil {
			return 0, err
		}
		if !current {
			return 0, ErrListChanged
		}
	}
	result, err := tx.ExecContext(ctx, "INSERT INTO tasks (title, deadline) VALUES (?, ?)", title, change.Deadline)
	if err != nil {
		return 0, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}
	if change.List != "" {
		err = file(ctx, tx, id, change.List)
	}
	return id, err
}

// AdvanceRevision invalidates forms issued before any change to the task,
// including changes to its daily selection or outstanding reply.
func AdvanceRevision(ctx context.Context, tx *sql.Tx, id int64) error {
	_, err := tx.ExecContext(ctx, "UPDATE tasks SET revision = revision + 1 WHERE id = ?", id)
	return err
}

func Apply(ctx context.Context, tx *sql.Tx, change Change, state string) error {
	id, action := change.ID, change.Action
	title := strings.TrimSpace(change.Title)
	if action == "rename" && title == "" {
		return ErrTitle
	}
	waitingFor, followUp := strings.TrimSpace(change.WaitingFor), change.FollowUp
	if (action == "wait" || action == "update-follow-up") && (waitingFor == "" || !localdate.Valid(followUp)) {
		return ErrFollowUp
	}
	if state == "waiting" && (action == "complete" || action == "resume" || action == "delete") {
		if _, err := tx.ExecContext(ctx, "DELETE FROM pending_replies WHERE task_id = ?", id); err != nil {
			return err
		}
	}
	var err error
	switch action {
	case "move":
		return file(ctx, tx, id, change.List)
	case "deadline":
		if change.Deadline != "" && !localdate.Valid(change.Deadline) {
			return ErrDeadline
		}
		_, err = tx.ExecContext(ctx, "UPDATE tasks SET deadline = ? WHERE id = ?", change.Deadline, id)
	case "rename":
		_, err = tx.ExecContext(ctx, "UPDATE tasks SET title = ? WHERE id = ?", title, id)
	case "complete", "reopen":
		_, err = tx.ExecContext(ctx, "UPDATE tasks SET completed = ? WHERE id = ?", action == "complete", id)
	case "wait", "update-follow-up":
		_, err = tx.ExecContext(ctx, `INSERT INTO pending_replies (task_id, waiting_for, follow_up)
            VALUES (?, ?, ?) ON CONFLICT(task_id) DO UPDATE
            SET waiting_for = excluded.waiting_for, follow_up = excluded.follow_up`, id, waitingFor, followUp)
	case "resume":
		// Removing the pending reply returns the unfinished task to Open.
	case "delete":
		_, err = tx.ExecContext(ctx, "DELETE FROM tasks WHERE id = ?", id)
	default:
		return ErrUnknown
	}
	return err
}
