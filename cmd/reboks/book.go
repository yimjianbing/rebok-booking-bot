package main

import (
	"context"
	"flag"
	"fmt"
	"time"

	"github.com/yimjianbing/rebok-booking-bot/internal/booking"
	"github.com/yimjianbing/rebok-booking-bot/internal/catalog"
	"github.com/yimjianbing/rebok-booking-bot/internal/config"
	"github.com/yimjianbing/rebok-booking-bot/internal/auth"
)

const (
	schedulesDir = "data/schedules"
	catalogPath   = "data/reboks-catalog.json"
	reboksBaseURL = "https://reboks.nus.edu.sg/nus_public_web/public/index.php"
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
	targetDate := booking.CalcTargetDate(currTime, env.BookingWindowDays) // calculate the target date to make bookings for, based on the current time + the offet (booking window days), and account for timezone
	window := booking.BuildWindow(targetDate, env.CatchupDays) // get the list of target dates to make bookings for based on the prev target date

	fmt.Printf("current time: %v\n", currTime)
	fmt.Printf("target date: %v\n", targetDate)
	fmt.Printf("target window: %v\n", window)

	fireTimestamp, err := booking.FireTimestamp(currTime, env.FireTime) // get the exact timestamp to fire the booking requests at

	if err != nil {
		return fmt.Errorf("calculate fire timestamp: %w", err)
	}

	fmt.Printf("fire timestamp: %v\n", fireTimestamp)

	bookingGroupDataStructure, err := booking.CreateScheduleDataStructure(schedulesDir) // create the data structure of the booking groups based on the schedule csv files in the schedulesDir

	if err != nil {
		return fmt.Errorf("create schedule data structure: %w", err)
	}

	loadedCatalogStruct, err := catalog.LoadFromFile(catalogPath) // load the data structure of the catalog mapping the different field strings to ids
	if err != nil {
		return fmt.Errorf("load catalog: %w", err)
	}
	mapOfReboksIDs := catalog.CreateMapOfReboksIDs(loadedCatalogStruct) // create a map of the catalog mapping the different field strings to ids

	mapOfShots, skipped := booking.CreateMapOfShots(bookingGroupDataStructure, window, mapOfReboksIDs) // create a map of shots to make bookings for, keyed by target date

	for _, s := range skipped { fmt.Println("skipped:", s) }

	for _, date := range window {
		key := date.Format("2006-01-02")
		shots := mapOfShots[key]
		fmt.Printf("%s %s: %d shots\n", date.Format("Mon"), key, len(shots))

		for _, sh := range shots {
			fmt.Printf("   p%-2d %-30s %v\n", sh.Group.Priority, sh.Group.SubVenue, sh.Wanted)
		}
	}

	// get cookeis from reboks 

	mapOfCookies, err := auth.Login(ctx, reboksBaseURL, env.ReboksUsername, env.ReboksPassword) 
	if err != nil {
		return fmt.Errorf("login to reboks failed: %w", err)
	}
	for name := range mapOfCookies {
		fmt.Printf("cookie: %s\n", name)
	}
	return nil

}
