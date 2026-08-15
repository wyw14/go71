package retention

import "time"

type Record struct {
	ID      string
	Created time.Time
}

func Keep(records []Record, now time.Time, age time.Duration) []Record {
	cutoff := now.Add(-age)
	out := make([]Record, 0, len(records))
	for _, record := range records {
		if !record.Created.Before(cutoff) {
			out = append(out, record)
		}
	}
	return out
}
