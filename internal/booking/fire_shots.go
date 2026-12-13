package booking

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/yimjianbing/rebok-booking-bot/internal/reboks"
)

const maxParallelSearches = 6

type ShotResult struct {
	Shot  Shot
	Added []reboks.Slot
	Err   error
}

func FireShot(ctx context.Context, client *reboks.Client, solver reboks.CaptchaSolver, groupFilter1ID, groupFilter2ID string, shot Shot) ([]reboks.Slot, error) {
	slots, token, err := client.FetchAvailableSlots(ctx, shot.ReboksIDs, groupFilter1ID, groupFilter2ID, shot.DateFormattedForRebokInput, solver)
	if err != nil {
		return nil, fmt.Errorf("fetch available slots failed: %w", err)
	}

	filteredSlots := FilterWantedSlots(slots, shot.WantedStartHours)

	if len(filteredSlots) == 0 {
		fmt.Println("no wanted slots found, nothing to book")
		return nil, nil
	}

	params := token

	if params == "" {
		params = shot.FallbackParams
	}
	err = client.AddToCart(filteredSlots, params)
	if err != nil {
		return nil, fmt.Errorf("add to cart failed: %w", err)
	}

	return filteredSlots, nil
}

func FireDate(ctx context.Context, client *reboks.Client, solver reboks.CaptchaSolver, groupFilter1ID, groupFilter2ID string, shots []Shot) []ShotResult {
	results := make([]ShotResult, len(shots))

	if len(shots) == 0 {
		return results
	}

	filteredSlots, err := FireShot(ctx, client, solver, groupFilter1ID, groupFilter2ID, shots[0])
	results[0].Shot = shots[0]
	if err != nil {
		results[0].Err = err
	} else {

		results[0].Added = filteredSlots
	}

	limit := make(chan struct{}, maxParallelSearches)
	var wg sync.WaitGroup

	for i := 1; i < len(shots); i++ {
		wg.Go(func() {
			limit <- struct{}{}
			defer func() { <-limit }()

			filteredSlots, err := FireShot(ctx, client, solver, groupFilter1ID, groupFilter2ID, shots[i])

			results[i].Shot = shots[i]
			if err != nil {
				results[i].Err = err
			} else {
				results[i].Added = filteredSlots
			}
		})
	}

	wg.Wait()

	return results

}

func FireWindow(ctx context.Context, client *reboks.Client, solver reboks.CaptchaSolver, groupFilter1ID, groupFilter2ID string, window []time.Time, mapOfShots map[string][]Shot) {
	var catchupResults []ShotResult

	for i, date := range window {
		key := date.Format("2006-01-02")
		if len(mapOfShots[key]) == 0 {
			fmt.Printf("no shots on %s, nothing to search\n", key)
			continue
		}
		results := FireDate(ctx, client, solver, groupFilter1ID, groupFilter2ID, mapOfShots[key])

		for _, result := range results {
			if result.Err != nil {
				fmt.Printf("fire shot failed: %v\n", result.Err)
			} else {
				fmt.Printf("fire shot succeeded: %v\n", result.Added)
			}

			fmt.Printf("%s: added %d, err %v\n", result.Shot.ScheduleRow.SubVenue, len(result.Added), result.Err)

		}
		if i > 0 {
			catchupResults = append(catchupResults, results...)
		}
	}

	retried := RetryFailedShots(ctx, client, solver, groupFilter1ID, groupFilter2ID, catchupResults)
	fmt.Printf("retried %d failed shots\n", retried)
}
