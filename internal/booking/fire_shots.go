package booking

import (
	"context"
	"fmt"
	"sync"

	"github.com/yimjianbing/rebok-booking-bot/internal/reboks"
)

const maxParallelSearches = 6

type ShotResult struct {
	Shot  shot
	Added []reboks.Slot
	Err   error
}

func FireShot(ctx context.Context, client *reboks.Client, solver reboks.CaptchaSolver, groupFilter1ID, groupFilter2ID string, shot shot) ([]reboks.Slot, error) {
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

func FireDate(ctx context.Context, client *reboks.Client, solver reboks.CaptchaSolver, groupFilter1ID, groupFilter2ID string, shots []shot) []ShotResult {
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
