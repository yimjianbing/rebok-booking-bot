package booking

import (
	"context"
	"time"

	"github.com/yimjianbing/rebok-booking-bot/internal/reboks"
)

const (
	maxRetryRounds   = 3
	retryBackoffBase = time.Second
)

func RetryFailedShots(ctx context.Context, client *reboks.Client, solver reboks.CaptchaSolver, groupFilter1ID, groupFilter2ID string, results []ShotResult) int {

	retryCount := 0
	failed := failedShots(results)

	for round := 1; round <= maxRetryRounds && len(failed) > 0; round++ {
		retryCount += len(failed)
		time.Sleep(retryBackoffBase << (round - 1))

		var newFailed []Shot
		results = FireDate(ctx, client, solver, groupFilter1ID, groupFilter2ID, failed)

		newFailed = failedShots(results)

		failed = newFailed
	}

	return retryCount
}

func failedShots(results []ShotResult) []Shot {

	var failed []Shot

	for _, shotResult := range results {
		if shotResult.Err != nil || len(shotResult.Added) == 0 {
			failed = append(failed, shotResult.Shot)
		}
	}

	return failed

}
