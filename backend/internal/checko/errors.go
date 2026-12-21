package checko

import "time"

type RateLimitError struct {
	ResetAt time.Time
	Message string
}

func (e *RateLimitError) Error() string { return e.Message }
