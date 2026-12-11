package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"time"
)

type appointment struct{ Time, Title string }

// Calendar entries are local appointments maintained outside the task database.
func appointments(path, day string) ([]appointment, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	reader := csv.NewReader(file)
	header, err := reader.Read()
	if err != nil || !slices.Equal(header, []string{"date", "time", "title"}) {
		return nil, fmt.Errorf("expected calendar header date,time,title")
	}
	var events []appointment
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		at, err := time.Parse("15:04", record[1])
		if !validFollowUpDate(record[0]) || err != nil || at.Format("15:04") != record[1] || strings.TrimSpace(record[2]) == "" {
			line, _ := reader.FieldPos(0)
			return nil, fmt.Errorf("invalid appointment on line %d", line)
		}
		if record[0] == day {
			events = append(events, appointment{record[1], record[2]})
		}
	}
	slices.SortStableFunc(events, func(a, b appointment) int { return strings.Compare(a.Time, b.Time) })
	return events, nil
}
