package replay

import (
	"errors"
	"strconv"
	"time"
)

var (
	ErrMissingTimestamp = errors.New("Missing timestamp")
	ErrInvalidTimestamp = errors.New("Invalid timestamp")
	ErrExpiredTimestamp = errors.New("Expired timestamp")
)

type TimeStampValidator struct {
	Now    func() time.Time
	Window time.Duration
	Header string
}

func (v *TimeStampValidator) Validate(rTimestamp string) error {
	if rTimestamp == "" {
		return ErrMissingTimestamp
	}

	secs, err := strconv.ParseInt(rTimestamp, 10, 64)
	if err != nil {
		return ErrInvalidTimestamp
	}

	timestamp := time.Unix(secs, 0)

	now := v.Now()
	if timestamp.Before(now.Add(-v.Window)) || timestamp.After(now.Add(v.Window)) {
		return ErrExpiredTimestamp
	}

	return nil
}
