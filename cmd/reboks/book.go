package main

import (
	"context"
	"flag"
	"fmt"
	"time"

	"github.com/yimjianbing/rebok-booking-bot/internal/booking"
	"github.com/yimjianbing/rebok-booking-bot/internal/config"
)

func runBook(ctx context.Context, flags []string) error {

	fs := flag.NewFlagSet("book", flag.ContinueOnError)

	dryRun := fs.Bool("dry-run", false, "dry run (no changes made)")

	noDB := fs.Bool("no-db", false, "do not connect to prod database")

	if err := fs.Parse(flags); err != nil {
		return err
	}

	if *noDB && !*dryRun { // noDB is set to true, but dryRun set to false (real run)
		return fmt.Errorf("--no-db requires --dry-run (a real run must write bookings to the DB)")
	}

	env, err := config.LoadEnv()
	if err != nil {
		return fmt.Errorf("load env: %w", err)
	}

	fmt.Printf("env: %+v\n", env)

	currTime := time.Now()
	targetDate := booking.CalcTargetDate(currTime, env.BookingWindowDays)
	window := booking.BuildWindow(targetDate, env.CatchupDays)

	fmt.Printf("current time: %v\n", currTime)
	fmt.Printf("target date: %v\n", targetDate)
	fmt.Printf("target window: %v\n", window)

	fireTimestamp, err := booking.FireTimestamp(currTime, env.FireTime)

	if err != nil {
		return fmt.Errorf("calculate fire timestamp: %w", err)
	}

	fmt.Printf("fire timestamp: %v\n", fireTimestamp)

	bookingGroupDataStructure, err := booking.CreateScheduleDataStructure("config/")

	if err != nil {
		return fmt.Errorf("create schedule data structure: %w", err)
	}

	fmt.Printf("booking group data structure: %+v\n", bookingGroupDataStructure)

	mapOfShots := booking.CreateMapOfShots(bookingGroupDataStructure, window)

	fmt.Printf("map of shots: %+v\n", mapOfShots)

	return nil

}
