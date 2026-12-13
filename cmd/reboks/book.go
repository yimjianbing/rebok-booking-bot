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

	_ = skipped
	// get cookeis from reboks

	mapOfCookies, err := auth.Login(ctx, reboksBaseURL, env.ReboksUsername, env.ReboksPassword, env.ChromiumPath)
	if err != nil {
		return fmt.Errorf("login to reboks failed: %w", err)
	}

	client, err := reboks.NewClient(reboksBaseURL, mapOfCookies)
	if err != nil {
		return fmt.Errorf("created reboks client: %w", err)
	}

	html, err := client.FetchHTMLPage("/home")
	if err != nil {
		return fmt.Errorf("fetch home page failed: %w", err)
	}

	_ = html

	err = client.SelectGroup(env.BookingGroupSID)
	if err != nil {
		return fmt.Errorf("select group failed: %w", err)
	}
	err = client.OpenExclusiveSession()
	if err != nil {
		return fmt.Errorf("open exclusive session failed: %w", err)
	}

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
	fmt.Println("firing, late by", time.Since(fireTimestamp))

	for _, date := range window {
		key := date.Format("2006-01-02")
		if len(mapOfShots[key]) == 0 {
			fmt.Printf("no shots on %s, nothing to search\n", key)
			continue
		}
		results := booking.FireDate(ctx, client, solver, env.GroupFilter1ID, env.GroupFilter2ID, mapOfShots[key])

		for _, result := range results {
			if result.Err != nil {
				fmt.Printf("fire shot failed: %v\n", result.Err)
			} else {
				fmt.Printf("fire shot succeeded: %v\n", result.Added)
			}

			fmt.Printf("%s: added %d, err %v\n", result.Shot.ScheduleRow.SubVenue, len(result.Added), result.Err)
		}
	}

	wanted := booking.WantedCartKeys(mapOfShots)

	pruned, err := client.PruneCart(func(item reboks.CartItem) bool {
		return booking.IsWantedCartItem(wanted, item)
	})

	if err != nil {
		return fmt.Errorf("prune cart failed: %w", err)
	}

	fmt.Printf("pruned %d unwanted cart item(s)\n", pruned)

	cartItems, err := client.GetCart()
	if err != nil {
		return fmt.Errorf("get cart failed: %w", err)
	}

	for _, cartItem := range cartItems {
		fmt.Printf("cart item: %s %s %s %s\n", cartItem.SubVenue, cartItem.Date, cartItem.TimeFrom, cartItem.TimeTo)
	}

	if *dryRun {
		fmt.Println("dry run, not checking out")
		deletedCount, err := client.ClearCart()
		if err != nil {
			return fmt.Errorf("clear cart failed: %w", err)
		}
		fmt.Printf("dry run, cleared %d items from cart\n", deletedCount)
		cartItems, err := client.GetCart()
		if err != nil {
			return fmt.Errorf("get cart failed: %w", err)
		}

		for _, cartItem := range cartItems {
			fmt.Printf("cart item: %s %s %s %s\n", cartItem.SubVenue, cartItem.Date, cartItem.TimeFrom, cartItem.TimeTo)
		}
		return nil
	}

	if len(cartItems) == 0 {
		fmt.Println("cart empty, nothing to check out")
		return nil
	}

	ok, err := client.Checkout(checkoutRemark)
	if err != nil {
		return fmt.Errorf("checkout failed: %w", err)
	}
	if !ok {
		return fmt.Errorf("checkout failed: booking not submitted")
	}

	return nil

}
