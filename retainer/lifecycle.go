package retainer

import (
	"time"
	"example.com/go71/archive"
)

func Expire(store *archive.Store, cutoff time.Time) int { return store.DeleteBefore(cutoff) }
