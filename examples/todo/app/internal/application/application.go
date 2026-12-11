// Package application coordinates a consistent view and one transaction per owner decision.
package application

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/dotspec-md/dotspec/examples/todo/app/internal/calendar"
	"github.com/dotspec-md/dotspec/examples/todo/app/internal/localdate"
	"github.com/dotspec-md/dotspec/examples/todo/app/internal/planning"
	"github.com/dotspec-md/dotspec/examples/todo/app/internal/tasklists"
)

type Appointments interface {
	Read(day string) (calendar.Schedule, error)
}

type Application struct {
	db           *sql.DB
	appointments Appointments
	fixedDay     string
}

func New(db *sql.DB, appointments Appointments, fixedDay string) (*Application, error) {
	if fixedDay != "" && (len(fixedDay) != len(time.DateOnly) || !localdate.Valid(fixedDay)) {
		return nil, errors.New("expected -day to be a valid local date (YYYY-MM-DD)")
	}
	db.SetMaxOpenConns(1)
	if _, err := db.Exec("PRAGMA foreign_keys = ON"); err != nil {
		return nil, err
	}
	ctx := context.Background()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, tasklists.Schema); err != nil {
		return nil, err
	}
	if _, err := tx.ExecContext(ctx, planning.Schema); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &Application{db: db, appointments: appointments, fixedDay: fixedDay}, nil
}

func (a *Application) today() string {
	if a.fixedDay != "" {
		return a.fixedDay
	}
	return time.Now().Format(time.DateOnly)
}

type View struct {
	Day                            string
	Tasks, Suggestions, Candidates []planning.Item
	Names                          []string
	ListRevision                   int64
	calendar.Schedule
	CalendarError error
}

func (a *Application) Review(ctx context.Context, view, filter string) (View, error) {
	result := View{Day: a.today()}
	if view == "today" {
		result.Schedule, result.CalendarError = a.appointments.Read(result.Day)
	}
	tx, err := a.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return View{}, err
	}
	defer tx.Rollback()
	lists, err := tasklists.Lists(ctx, tx)
	if err != nil {
		return View{}, err
	}
	for _, list := range lists {
		result.Names = append(result.Names, list.Name)
		if view == "lists" && list.Name == filter {
			result.ListRevision = list.Revision
		}
	}
	tasks, err := tasklists.Tasks(ctx, tx, result.Day)
	if err != nil {
		return View{}, err
	}
	days, err := planning.Selections(ctx, tx)
	if err != nil {
		return View{}, err
	}
	if err := tx.Commit(); err != nil {
		return View{}, err
	}

	if view == "search" {
		filter = strings.ToLower(strings.TrimSpace(filter))
	}
	for _, task := range tasks {
		item := planning.Classify(task, days[task.ID], result.Day)
		if view == "today" {
			switch {
			case item.Chosen:
				result.Tasks = append(result.Tasks, item)
			case item.Suggestion != "":
				result.Suggestions = append(result.Suggestions, item)
			case task.State != "completed":
				result.Candidates = append(result.Candidates, item)
			}
			continue
		}
		if includes(view, filter, task) {
			item.Suggestion = ""
			result.Tasks = append(result.Tasks, item)
		}
	}
	if view == "upcoming" {
		slices.SortStableFunc(result.Tasks, func(a, b planning.Item) int {
			return localdate.Compare(a.NextDate(), b.NextDate())
		})
	}
	return result, nil
}

func includes(view, filter string, task tasklists.Task) bool {
	switch view {
	case "lists":
		return task.ListName == filter
	case "search":
		return filter != "" && strings.Contains(strings.ToLower(task.Title), filter)
	case "upcoming":
		return task.NextDate() != ""
	default:
		return task.State == view
	}
}

type Command struct {
	tasklists.Change
	ExpectedState, ExpectedDay string
	ExpectedRevision           int64
	ChooseToday                bool
}

type Conflict struct{ Current tasklists.Task }

func (c *Conflict) Error() string { return "the task has changed" }

var ErrDay = errors.New("The day has changed. Refresh your plan.")
var ErrMissing = errors.New("This entry is no longer on your list.")
var ErrListChanged = tasklists.ErrListChanged

func (a *Application) Change(ctx context.Context, cmd Command) error {
	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	day := a.today()
	switch cmd.Action {
	case "create-list", "rename-list":
		err = tasklists.ChangeList(ctx, tx, cmd.Change, cmd.ExpectedRevision)
	case "":
		if cmd.ChooseToday && cmd.ExpectedDay != day {
			return ErrDay
		}
		var id int64
		id, err = tasklists.Capture(ctx, tx, cmd.Change, cmd.ExpectedRevision)
		if err == nil && cmd.ChooseToday {
			err = planning.Choose(ctx, tx, id, day)
		}
	default:
		err = changeTask(ctx, tx, cmd, day)
	}
	if err != nil {
		return err
	}
	return tx.Commit()
}

func changeTask(ctx context.Context, tx *sql.Tx, cmd Command, day string) error {
	planAction := cmd.Action == "plan" || cmd.Action == "unplan"
	if !planAction && !tasklists.Known(cmd.Action) {
		return tasklists.ErrUnknown
	}
	current, err := tasklists.Current(ctx, tx, cmd.ID)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrMissing
	}
	if err != nil {
		return err
	}
	allowed := tasklists.Allows(cmd.Action, current.State)
	if planAction {
		allowed = current.State != "completed"
	}
	if current.Revision != cmd.ExpectedRevision || current.State != cmd.ExpectedState || !allowed {
		return &Conflict{Current: current}
	}
	if planAction && cmd.ExpectedDay != day {
		return ErrDay
	}
	if err := tasklists.AdvanceRevision(ctx, tx, cmd.ID); err != nil {
		return err
	}
	switch cmd.Action {
	case "plan":
		return planning.Choose(ctx, tx, cmd.ID, day)
	case "unplan":
		return planning.Withdraw(ctx, tx, cmd.ID, day)
	case "complete", "delete":
		if err := planning.Clear(ctx, tx, cmd.ID); err != nil {
			return err
		}
	}
	return tasklists.Apply(ctx, tx, cmd.Change, current.State)
}
