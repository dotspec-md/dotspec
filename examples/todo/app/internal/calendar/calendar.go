package calendar

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/dotspec-md/dotspec/examples/todo/app/internal/localdate"
)

type Appointment struct{ Time, End, Title string }

type CSV string
type Schedule struct {
	Configured bool
	Events     []Appointment
}

// Calendar entries are local appointments maintained outside the task database.
func (path CSV) Read(day string) (Schedule, error) {
	if path == "" {
		return Schedule{}, nil
	}
	file, err := os.Open(string(path))
	if err != nil {
		return Schedule{Configured: true}, err
	}
	defer file.Close()
	reader := csv.NewReader(file)
	header, err := reader.Read()
	if err != nil || !slices.Equal(header, []string{"date", "start", "end", "title"}) {
		return Schedule{Configured: true}, fmt.Errorf("expected calendar header date,start,end,title")
	}
	var events []Appointment
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return Schedule{Configured: true}, err
		}
		date, start, end, title := record[0], record[1], record[2], strings.TrimSpace(record[3])
		if len(date) != len(time.DateOnly) || !localdate.Valid(date) || !validTime(start) || !validTime(end) || start >= end || title == "" {
			line, _ := reader.FieldPos(0)
			return Schedule{Configured: true}, fmt.Errorf("invalid appointment on line %d", line)
		}
		if date == day {
			events = append(events, Appointment{Time: start, End: end, Title: title})
		}
	}
	slices.SortStableFunc(events, func(a, b Appointment) int { return strings.Compare(a.Time, b.Time) })
	return Schedule{Configured: true, Events: events}, nil
}

func validTime(value string) bool {
	at, err := time.Parse("15:04", value)
	return err == nil && at.Format("15:04") == value
}
