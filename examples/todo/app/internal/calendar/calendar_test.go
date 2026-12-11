package calendar

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestRead(t *testing.T) {
	const day = "2026-12-11"
	const header = "date,start,end,title\n"
	const school = "2026-12-11,09:00,10:00,School\n"
	for _, tc := range []struct {
		name         string
		unconfigured bool
		contents     string
		want         []Appointment
		wantError    bool
	}{
		{name: "unconfigured", unconfigured: true},
		{name: "missing", wantError: true},
		{name: "empty day", contents: header},
		{
			name:     "appointments in time order",
			contents: header + "2026-12-11,14:00,14:45,Dentist\n2026-12-10,14:00,14:30,Lunch\n" + school,
			want:     []Appointment{{"09:00", "10:00", "School"}, {"14:00", "14:45", "Dentist"}},
		},
		{name: "partial schedule is unavailable", contents: header + school + "2026-12-11,25:00,25:30,Dentist\n", wantError: true},
		{name: "zero duration", contents: header + "2026-12-11,14:30,14:30,Dentist\n", wantError: true},
		{name: "overnight", contents: header + "2026-12-11,21:00,07:00,Visit\n", wantError: true},
		{name: "invalid date", contents: header + "2026-02-29,14:00,15:00,Dentist\n", wantError: true},
		{name: "five digit year", contents: header + school + "10000-02-29,14:00,15:00,Dentist\n", wantError: true},
		{name: "missing title", contents: header + "2026-12-11,14:30,16:00,  \n", wantError: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var path CSV
			if !tc.unconfigured {
				path = CSV(filepath.Join(t.TempDir(), "appointments.csv"))
			}
			if tc.contents != "" {
				if err := os.WriteFile(string(path), []byte(tc.contents), 0600); err != nil {
					t.Fatal(err)
				}
			}
			got, err := path.Read(day)
			if (err != nil) != tc.wantError || got.Configured == tc.unconfigured || !slices.Equal(got.Events, tc.want) {
				t.Fatalf("Read returned %+v, %v", got, err)
			}
		})
	}
}
