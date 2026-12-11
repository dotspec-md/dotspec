package tasklists

import (
	"context"
	"database/sql"
	"strings"
)

type List struct {
	Name     string
	Revision int64
}

func Lists(ctx context.Context, tx *sql.Tx) ([]List, error) {
	rows, err := tx.QueryContext(ctx, "SELECT name, revision FROM task_lists ORDER BY name COLLATE NOCASE")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var lists []List
	for rows.Next() {
		var list List
		if err := rows.Scan(&list.Name, &list.Revision); err != nil {
			return nil, err
		}
		lists = append(lists, list)
	}
	return lists, rows.Err()
}

func findList(lists []List, name string) List {
	if strings.EqualFold(name, "Inbox") {
		return List{Name: "Inbox"}
	}
	for _, list := range lists {
		if strings.EqualFold(list.Name, name) {
			return list
		}
	}
	return List{}
}

func ChangeList(ctx context.Context, tx *sql.Tx, change Change, expectedRevision int64) error {
	name := strings.TrimSpace(change.List)
	if name == "" {
		return ErrList
	}
	lists, err := Lists(ctx, tx)
	if err != nil {
		return err
	}
	existing := findList(lists, name)
	if change.Action == "create-list" {
		if existing.Name != "" {
			return ErrDuplicateList
		}
		_, err := tx.ExecContext(ctx, "INSERT INTO task_lists(name) VALUES (?)", name)
		return err
	}
	current := findList(lists, change.Home)
	if current.Revision == 0 || current.Revision != expectedRevision {
		return ErrListChanged
	}
	if existing.Name != "" && existing != current {
		return ErrDuplicateList
	}
	if current.Name == name {
		return nil
	}
	// Use a fresh revision for every name, even when a previous name is reused.
	if _, err := tx.ExecContext(ctx, `UPDATE task_lists SET name = ?,
		revision = (SELECT max(revision) + 1 FROM task_lists) WHERE revision = ?`, name, current.Revision); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE tasks SET revision = revision + 1
		WHERE id IN (SELECT task_id FROM task_filing WHERE name = ?)`, current.Name); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, "UPDATE task_filing SET name = ? WHERE name = ?", name, current.Name)
	return err
}

func file(ctx context.Context, tx *sql.Tx, id int64, name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return ErrList
	}
	if strings.EqualFold(name, "Inbox") {
		_, err := tx.ExecContext(ctx, "DELETE FROM task_filing WHERE task_id = ?", id)
		return err
	}
	lists, err := Lists(ctx, tx)
	if err != nil {
		return err
	}
	if existing := findList(lists, name); existing.Name != "" {
		name = existing.Name
	} else {
		if _, err := tx.ExecContext(ctx, "INSERT INTO task_lists(name) VALUES (?)", name); err != nil {
			return err
		}
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO task_filing(task_id, name) VALUES (?, ?)
		ON CONFLICT(task_id) DO UPDATE SET name = excluded.name`, id, name)
	return err
}
