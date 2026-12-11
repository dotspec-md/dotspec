# Appointment schedule

The owner or their calendar tool supplies a local CSV file and updates it whenever the schedule changes. The task list reads the file on each visit to Today. The most recent export determines what it can show.

```csv
date,start,end,title
2026-12-09,14:00,15:00,Dentist
2026-12-09,09:30,10:00,"Call Lee, plumber"
```

Use the exact header shown above. Each additional record describes one appointment. Give the local calendar date as `YYYY-MM-DD`, the start and end as 24-hour `HH:MM`, and a title containing at least one visible character. Quote fields containing commas. Each appointment ends later than it starts on the same day. The times use the same local clock as the day plan.

A header alone is a valid empty schedule. A missing or unreadable configured file, a different header or an invalid record anywhere in the export makes the entire schedule unavailable. The reader returns the requested day’s appointments in start-time order, keeping the input order for equal starts. It leaves other dates in the file for later visits.
