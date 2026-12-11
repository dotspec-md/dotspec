package planning

import (
	"testing"

	"github.com/dotspec-md/dotspec/examples/todo/app/internal/tasklists"
)

func TestClassify(t *testing.T) {
	const today = "2026-12-11"
	const earlier = "2026-12-08"
	open := tasklists.Task{State: "open"}
	due := tasklists.Task{State: "open", DueToday: true}
	overdue := tasklists.Task{State: "open", Overdue: true}
	waiting := tasklists.Task{State: "waiting", Overdue: true}
	chase := tasklists.Task{State: "waiting", Overdue: true, FollowUpNow: true}
	completed := tasklists.Task{State: "completed"}
	for _, tc := range []struct {
		name   string
		task   tasklists.Task
		day    string
		chosen bool
		reason string
	}{
		{"completed", completed, today, false, ""},
		{"selected today", open, today, true, ""},
		{"selected due follow-up", chase, today, true, ""},
		{"selected overdue task", overdue, today, true, ""},
		{"selected task waiting for later", waiting, today, true, ""},
		{"due follow-up after withdrawal", chase, "", false, "Follow-up due"},
		{"due follow-up before other reasons", chase, earlier, false, "Follow-up due"},
		{"waiting for later suppresses other reasons", waiting, earlier, false, ""},
		{"overdue before earlier plan", overdue, earlier, false, "Overdue"},
		{"deadline today before earlier plan", due, earlier, false, "Due today"},
		{"return after a missed day", open, earlier, false, "Unfinished from an earlier plan"},
		{"withdrawn", open, "", false, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := Classify(tc.task, tc.day, today)
			if got.Chosen != tc.chosen || got.Suggestion != tc.reason {
				t.Fatalf("got chosen=%v suggestion=%q", got.Chosen, got.Suggestion)
			}
		})
	}
}
