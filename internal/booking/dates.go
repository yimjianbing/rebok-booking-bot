package booking

import (
	"context"
	"fmt"
	"time"
)

func singaporeTimezone() *time.Location {
	location, err := time.LoadLocation("Asia/Singapore")
	if err != nil {
		return time.FixedZone("Asia/Singapore", 8*60*60)
	}
	return location
}

func CalcTargetDate(now time.Time, bookingWindowDays int) time.Time {
	location := singaporeTimezone()
	timeNow := now.In(location).AddDate(0, 0, bookingWindowDays)
	return time.Date(timeNow.Year(), timeNow.Month(), timeNow.Day(), 0, 0, 0, 0, location)
}

func BuildWindow(target time.Time, catchupDays int) []time.Time {

	window := make([]time.Time, 0, catchupDays+1)
	for i := 0; i <= catchupDays; i++ {
		date := target.AddDate(0, 0, -i)
		window = append(window, date)
	}
	return window
}

func FireTimestamp(now time.Time, fireTime string) (time.Time, error) {

	location := singaporeTimezone()

	n := now.In(location)

	t, err := time.Parse("15:04:05", fireTime)

	if err != nil {
		return time.Time{}, fmt.Errorf("bad fire time, FIRE_TIME: %q (%w)", fireTime, err)
	}
	return time.Date(n.Year(), n.Month(), n.Day(), t.Hour(), t.Minute(), t.Second(), 0, location), nil
}

func WaitUntil(ctx context.Context, target time.Time) error {
	const spin = 200 * time.Millisecond
	remaining := time.Until(target) //basically target time - current time
	if remaining <= 0 {
		return nil
	}
	if remaining > spin { //wait until we have 0.2 secs before target time
		select {
		case <-time.After(remaining - spin): // sleep until 0.2 secs before target time
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	for time.Now().Before(target) {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default: //default just runs loop alot within this 0.2s til time.now() >= target
		}
	}
	return nil
}
