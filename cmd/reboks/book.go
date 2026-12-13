package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/yimjianbing/rebok-booking-bot/internal/auth"
	"github.com/yimjianbing/rebok-booking-bot/internal/booking"
	"github.com/yimjianbing/rebok-booking-bot/internal/catalog"
	"github.com/yimjianbing/rebok-booking-bot/internal/config"
	"github.com/yimjianbing/rebok-booking-bot/internal/notification"
	"github.com/yimjianbing/rebok-booking-bot/internal/ocr"
	"github.com/yimjianbing/rebok-booking-bot/internal/reboks"
)

const (
	schedulesDir  = "data/schedules"
	catalogPath   = "data/reboks-catalog.json"
	reboksBaseURL = "https://reboks.nus.edu.sg/nus_public_web/public/index.php"
)

type stdinSolver struct{}

func (stdinSolver) Solve(ctx context.Context, img []byte) (string, error) {

	err := os.WriteFile("captcha.jpg", img, 0644)
	if err != nil {
		return "", fmt.Errorf("write captcha image to file: %w", err)
	}

	fmt.Print("captcha saved to captcha.jpg, type the code: ")
	var code string
	fmt.Scanln(&code) // waits for you to type + Enter
	return code, nil
}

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


	currTime := time.Now()
	targetDate := booking.CalcTargetDate(currTime, env.BookingWindowDays) // calculate the target date to make bookings for, based on the current time + the offet (booking window days), and account for timezone
	window := booking.BuildWindow(targetDate, env.CatchupDays)            // get the list of target dates to make bookings for based on the prev target date
	fireTimestamp, err := booking.FireTimestamp(currTime, env.FireTime)   // get the exact timestamp to fire the booking requests at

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

	for _, s := range skipped {
		fmt.Println("skipped:", s)
	}

	for _, date := range window {
		key := date.Format("2006-01-02")
		shots := mapOfShots[key]
		fmt.Printf("%s %s: %d shots\n", date.Format("Mon"), key, len(shots))

		for _, sh := range shots {
			fmt.Printf("   p%-2d %-30s %v\n", sh.ScheduleRow.Priority, sh.ScheduleRow.SubVenue, sh.WantedStartHours)
		}
	}
	start := time.Now()
	// get cookeis from reboks

	mapOfCookies, err := auth.Login(ctx, reboksBaseURL, env.ReboksUsername, env.ReboksPassword, env.ChromiumPath)
	if err != nil {
		return fmt.Errorf("login to reboks failed: %w", err)
	}

	fmt.Println("login took", time.Since(start))

	for name := range mapOfCookies {
		fmt.Printf("cookie: %s\n", name)
	}

	client, err := reboks.NewClient(reboksBaseURL, mapOfCookies)
	if err != nil {
		return fmt.Errorf("created reboks client: %w", err)
	}

	html, err := client.FetchHTMLPage("/home")
	if err != nil {
		return fmt.Errorf("fetch home page failed: %w", err)
	}

	fmt.Println("logged in:", strings.Contains(html, "id=\"signout\""))
	fmt.Println("csrf length:", len(client.CSRFToken()))

	err = client.SelectGroup(env.BookingGroupSID)
	if err != nil {
		return fmt.Errorf("select group failed: %w", err)
	}
	err = client.OpenExclusiveSession()
	if err != nil {
		return fmt.Errorf("open exclusive session failed: %w", err)
	}
	fmt.Println("csrf length:", len(client.CSRFToken()))

	key := window[1].Format("2006-01-02")

	if len(mapOfShots[key]) == 0 {
		fmt.Printf("no shots on %s, nothing to search\n", key)
		return nil
	}
	shot := mapOfShots[key][0]

	var solver reboks.CaptchaSolver

	switch env.CaptchaSolver {

	case "sidecar":
		solver = ocr.NewSidecar(env.OCRSidecarAddr)
	case "ocrspace":
		solver = ocr.NewOCRSpace(env.OCRAPIKey)
	case "telegram":
		solver =
			notification.NewTelegram(env.TelegramBotToken, env.TelegramChatID)

	default:
		return fmt.Errorf("unknown CAPTCHA_SOLVER %q", env.CaptchaSolver)
	}

	slots, token, err := client.FetchAvailableSlots(ctx, shot.ReboksIDs, env.GroupFilter1ID, env.GroupFilter2ID, shot.DateFormattedForRebokInput, solver)
	if err != nil {
		return fmt.Errorf("fetch available slots failed: %w", err)
	}

	filteredSlots := booking.FilterWantedSlots(slots, shot.WantedStartHours)

	for _, slot := range filteredSlots {
		fmt.Printf("filtered slot: %v\n", slot)
	}

	fmt.Println("params token:", token)

	return nil

}
