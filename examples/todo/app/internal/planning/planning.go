// Package planning owns daily selections and the reasons to reconsider unfinished work.
package planning

import (
	"context"
	"database/sql"

	"github.com/dotspec-md/dotspec/examples/todo/app/internal/tasklists"
)

const Schema = `CREATE TABLE IF NOT EXISTS task_plan (
    task_id INTEGER PRIMARY KEY REFERENCES tasks(id) ON DELETE CASCADE,
    day TEXT NOT NULL
);`

type Item struct {
	tasklists.Task
	Chosen     bool
	Suggestion string
}

// Classify gives each task at most one place in Today. An active wait
// takes precedence over the task's deadline and any unfinished plan.
func Classify(task tasklists.Task, selectedDay, today string) Item {
	item := Item{Task: task}
	switch {
	case task.State == "completed":
	case selectedDay == today:
		item.Chosen = true
	case task.FollowUpNow:
		item.Suggestion = "Follow-up due"
	case task.State == "waiting":
		// The owner can choose it, but there is no reply to chase yet.
	case task.Overdue:
		item.Suggestion = "Overdue"
	case task.DueToday:
		item.Suggestion = "Due today"
	case selectedDay != "" && selectedDay < today:
		item.Suggestion = "Unfinished from an earlier plan"
	}
	return item
}

func Selections(ctx context.Context, tx *sql.Tx) (map[int64]string, error) {
	rows, err := tx.QueryContext(ctx, "SELECT task_id, day FROM task_plan")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	days := make(map[int64]string)
	for rows.Next() {
		var id int64
		var day string
		if err := rows.Scan(&id, &day); err != nil {
			return nil, err
		}
		days[id] = day
	}
	return days, rows.Err()
}

func Choose(ctx context.Context, tx *sql.Tx, id int64, day string) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO task_plan(task_id, day) VALUES (?, ?)
        ON CONFLICT(task_id) DO UPDATE SET day = excluded.day`, id, day)
	return err
}

func Withdraw(ctx context.Context, tx *sql.Tx, id int64, day string) error {
	_, err := tx.ExecContext(ctx, "DELETE FROM task_plan WHERE task_id = ? AND day = ?", id, day)
	return err
}

func Clear(ctx context.Context, tx *sql.Tx, id int64) error {
	_, err := tx.ExecContext(ctx, "DELETE FROM task_plan WHERE task_id = ?", id)
	return err
}
