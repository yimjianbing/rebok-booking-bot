package main

import (
	"context"
	"flag"
	"fmt"
	"time"

	"github.com/yimjianbing/rebok-booking-bot/internal/auth"
	"github.com/yimjianbing/rebok-booking-bot/internal/booking"
	"github.com/yimjianbing/rebok-booking-bot/internal/catalog"
	"github.com/yimjianbing/rebok-booking-bot/internal/config"
	"github.com/yimjianbing/rebok-booking-bot/internal/database"
	"github.com/yimjianbing/rebok-booking-bot/internal/notification"
	"github.com/yimjianbing/rebok-booking-bot/internal/ocr"
	"github.com/yimjianbing/rebok-booking-bot/internal/reboks"
)

const (
	schedulesDir      = "data/schedules"
	catalogPath       = "data/reboks-catalog.json"
	reboksBaseURL     = "https://reboks.nus.edu.sg/nus_public_web/public/index.php"
	checkoutRemark    = "Sheares Hall Trainings"
	keepaliveInterval = 30 * time.Second
)

func runBook(ctx context.Context, flags []string) error {

	// 1. flags + env              (stays as is)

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

	// 2. plan: dates, fire time,
	// mapOfShots, key: target date (string), value: list of shots to make bookings for on that date
	window, fireTimestamp, mapOfShots, err := planShots(env)
	if err != nil {
		return fmt.Errorf("plan shots: %w", err)
	}

	// 2.5 open database (if not dry run)
	// key: FacilityKey (venue + subVenue), value: facility id
	// 3. database (skipped with --no-db)
	var store *database.Store
	var facilityIDs map[database.FacilityKey]int

	if !*noDB {
		store, facilityIDs, err = openDatabase(ctx, env)
		if err != nil {
			return err
		}
		defer store.Close()
	}

	//  3. log in and open the session
	client, err := connectToReboks(ctx, env)
	if err != nil {
		return fmt.Errorf("connect to reboks: %w", err)
	}

	solver, err := newCaptchaSolver(env)
	if err != nil {
		return fmt.Errorf("create captcha solver: %w", err)
	}

	// 5. clear cart, keepalive, wait for 9am

	err = waitForFire(ctx, client, fireTimestamp)

	if err != nil {
		return fmt.Errorf("wait for fire: %w", err)
	}

	fmt.Println("firing, late by", time.Since(fireTimestamp))

	// 6. fire every date + retry the catch-up dates

	booking.FireWindow(ctx, client, solver, env.GroupFilter1ID, env.GroupFilter2ID, window, mapOfShots)

	// 7. prune + checkout
	// key: catalog key (strings), value: bool
	mapOfWantedCartKeys := booking.WantedCartKeys(mapOfShots)

	keep := func(item reboks.CartItem) bool {
		return booking.IsWantedCartItem(mapOfWantedCartKeys, item)
	}

	//prune and checkout the cart, returning the booked items
	booked, err := checkoutCart(client, keep, *dryRun)
	if err != nil {
		return err
	}

	fmt.Printf("booked %d item(s)\n", len(booked))

	// 8. save bookings to the database
	if store != nil {
		rows := booking.CartItemsToSingleSchedules(mapOfShots, facilityIDs, booked)
		saveBookings(ctx, store, rows, *dryRun)
	}

	// 9. send the summary to Telegram
	telegram := notification.NewTelegram(env.TelegramBotToken, env.TelegramChatID)

	err = telegram.SendMessage(bookingSummary(booked, *dryRun))
	if err != nil {
		fmt.Printf("telegram summary failed: %v\n", err)
	}

	return nil

}

func planShots(env config.Env) ([]time.Time, time.Time, map[string][]booking.Shot, error) {
	currTime := time.Now()
	targetDate := booking.CalcTargetDate(currTime, env.BookingWindowDays) // calculate the target date to make bookings for, based on the current time + the offet (booking window days), and account for timezone
	window := booking.BuildWindow(targetDate, env.CatchupDays)            // get the list of target dates to make bookings for based on the prev target date
	fireTimestamp, err := booking.FireTimestamp(currTime, env.FireTime)   // get the exact timestamp to fire the booking requests at

	if err != nil {
		return nil, time.Time{}, nil, fmt.Errorf("calculate fire timestamp: %w", err)
	}
	bookingGroupDataStructure, err := booking.CreateScheduleDataStructure(schedulesDir) // create the data structure of the booking groups based on the schedule csv files in the schedulesDir

	if err != nil {
		return nil, time.Time{}, nil, fmt.Errorf("create schedule data structure: %w", err)
	}

	loadedCatalogStruct, err := catalog.LoadFromFile(catalogPath) // load the data structure of the catalog mapping the different field strings to ids
	if err != nil {
		return nil, time.Time{}, nil, fmt.Errorf("load catalog: %w", err)
	}
	// key: catalog key (strings), value: reboks id
	mapOfReboksIDs := catalog.CreateMapOfReboksIDs(loadedCatalogStruct) // create a map of the catalog mapping the different field strings to ids

	// key: target date (string), value: list of shots to make bookings for on that date
	mapOfShots, skipped := booking.CreateMapOfShots(bookingGroupDataStructure, window, mapOfReboksIDs) // create a map of shots to make bookings for, keyed by target date

	_ = skipped

	return window, fireTimestamp, mapOfShots, nil
}

func connectToReboks(ctx context.Context, env config.Env) (*reboks.Client, error) {
	mapOfCookies, err := auth.Login(ctx, reboksBaseURL, env.ReboksUsername, env.ReboksPassword, env.ChromiumPath)
	if err != nil {
		return nil, fmt.Errorf("login to reboks failed: %w", err)
	}

	client, err := reboks.NewClient(reboksBaseURL, mapOfCookies)
	if err != nil {
		return nil, fmt.Errorf("created reboks client: %w", err)
	}

	html, err := client.FetchHTMLPage("/home")
	if err != nil {
		return nil, fmt.Errorf("fetch home page failed: %w", err)
	}

	_ = html

	err = client.SelectGroup(env.BookingGroupSID)
	if err != nil {
		return nil, fmt.Errorf("select group failed: %w", err)
	}
	err = client.OpenExclusiveSession()
	if err != nil {
		return nil, fmt.Errorf("open exclusive session failed: %w", err)
	}

	return client, nil
}

func openDatabase(ctx context.Context, env config.Env) (*database.Store, map[database.FacilityKey]int, error) {

	store, err := database.Open(ctx, env.DatabaseURL)

	if err != nil {
		return nil, nil, fmt.Errorf("open database: %w", err)
	}
	facilityIDs, err := store.FacilityIDs(ctx)

	if err != nil {
		store.Close()
		return nil, nil, fmt.Errorf("load facility ids: %w", err)
	}

	fmt.Printf("loaded %d facility ids\n", len(facilityIDs))

	return store, facilityIDs, nil
}

func newCaptchaSolver(env config.Env) (reboks.CaptchaSolver, error) {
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
		return nil, fmt.Errorf("unknown CAPTCHA_SOLVER %q", env.CaptchaSolver)
	}

	return solver, nil
}

func waitForFire(ctx context.Context, client *reboks.Client, fireTimestamp time.Time) error {
	deletedCount, err := client.ClearCart()
	if err != nil {
		return fmt.Errorf("clear cart failed: %w", err)
	}
	fmt.Printf("cleared %d items from cart\n", deletedCount)

	keepaliveCtx, stopKeepalive := context.WithCancel(ctx)
	go client.KeepAlive(keepaliveCtx, keepaliveInterval)

	err = booking.WaitUntil(ctx, fireTimestamp)
	if err != nil {
		stopKeepalive()
		return fmt.Errorf("wait until fire timestamp failed: %w", err)
	}
	stopKeepalive()

	return nil
}

func checkoutCart(client *reboks.Client, keep func(reboks.CartItem) bool, dryRun bool) ([]reboks.CartItem, error) {

	// clear cart of mismatched items, keep only the wanted ones
	pruned, err := client.PruneCart(keep)

	if err != nil {
		return nil, fmt.Errorf("prune cart failed: %w", err)
	}

	fmt.Printf("pruned %d unwanted cart item(s)\n", pruned)

	cartItems, err := client.GetCart()
	if err != nil {
		return nil, fmt.Errorf("get cart failed: %w", err)
	}

	for _, cartItem := range cartItems {
		fmt.Printf("cart item: %s %s %s %s\n", cartItem.SubVenue, cartItem.Date, cartItem.TimeFrom, cartItem.TimeTo)
	}

	if dryRun {
		fmt.Println("dry run, not checking out")
		deletedCount, err := client.ClearCart()

		if err != nil {
			return nil, fmt.Errorf("clear cart failed: %w", err)
		}

		fmt.Printf("dry run, cleared %d items from cart\n", deletedCount)

		return cartItems, nil
	}

	if len(cartItems) == 0 {
		fmt.Println("cart empty, nothing to check out")
		return nil, nil
	}

	ok, err := client.Checkout(checkoutRemark)
	if err != nil {
		return nil, fmt.Errorf("checkout failed: %w", err)
	}
	if !ok {
		return nil, fmt.Errorf("checkout failed: booking not submitted")
	}

	return cartItems, nil
}

func saveBookings(ctx context.Context, store *database.Store, rows []database.SingleSchedule, dryRun bool) {
	for _, row := range rows {
		if dryRun {
			fmt.Printf("dry run, would save facility %d %s hour %d\n", row.FacilityID, row.Date.Format("2006-01-02"), row.Hour)
			continue
		}

		err := store.InsertSingleSchedule(ctx, row)

		if err != nil {
			fmt.Printf("save booking failed: %v\n", err)
		}
	}
}

func bookingSummary(booked []reboks.CartItem, dryRun bool) string {
	title := "REBOKS booking"
	if dryRun {
		title += " (dry run)"
	}
	text := fmt.Sprintf("%s: %d hour(s) booked", title, len(booked))
	for _, item := range booked {
		text += fmt.Sprintf("\n%s %s %s-%s", item.SubVenue, item.Date, item.TimeFrom[:5], item.TimeTo[:5])
	}
	return text
}
