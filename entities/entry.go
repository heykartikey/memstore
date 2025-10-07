package entities

import "time"

type Entry struct {
	Data      any
	ExpiresAt time.Time
}

func (e *Entry) IsExpired() bool {
	if e.ExpiresAt.IsZero() {
		return false
	}

	return time.Now().After(e.ExpiresAt)
}
