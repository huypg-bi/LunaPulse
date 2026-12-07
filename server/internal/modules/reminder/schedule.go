package reminder

import "time"

// A reload this often catches changes the running process did not make itself,
// such as one saved by the old instance during a deploy.
const reloadEvery = 6 * time.Hour

// schedule remembers the reminder times, so the database is only asked when one
// has arrived. Serverless Postgres sleeps (and stops billing) only while idle.
type schedule struct {
	times    []string // "HH:MM"
	loadedAt time.Time
	doneDay  string // the day doneUpTo belongs to
	doneUpTo string // times up to here have been handled
}

// due reports whether a reminder time in from..to still needs handling on day.
func (s *schedule) due(day, from, to string) bool {
	for _, at := range s.times {
		if at >= from && at <= to && (s.doneDay != day || at > s.doneUpTo) {
			return true
		}
	}
	return false
}

func (s *schedule) done(day, to string) { s.doneDay, s.doneUpTo = day, to }
