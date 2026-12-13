package booking

import (
	"time"

	"github.com/yimjianbing/rebok-booking-bot/internal/catalog"
	"github.com/yimjianbing/rebok-booking-bot/internal/reboks"
)

// Shot is one precomputed (date, group) search: everything the hot path needs
// except the live CSRF token, which is injected when the search URL is built at
// fire time.
type Shot struct {
	Date                       time.Time
	DateFormattedForRebokInput string
	ScheduleRow                scheduleRow
	WantedStartHours           map[int]bool      // map of wanted hours for this shot, keyed by hour (24h format)
	FallbackParams             string            // fallback params string for this shot, in case the live params cannot be cosntructed
	ReboksIDs                  catalog.ReboksIDs //catalog IDs for this court
}

func CreateMapOfShots(mapOfScheduleRows map[time.Weekday][]scheduleRow, window []time.Time, mapOfReboksIDs map[catalog.CatalogKey]catalog.ReboksIDs) (map[string][]Shot, []string) {

	mapOfShots := make(map[string][]Shot, len(window)) //use date string as key to sort sohts by specific dates
	var skipped []string

	for _, date := range window {
		dateStr := date.Format("2006-01-02")

		currScheduleRows := mapOfScheduleRows[date.Weekday()]
		// all weekdays are keyed into groupsByWeekday, so no need to check for ok here as the second variable output

		for _, scheduleRow := range currScheduleRows {
			currShot := Shot{
				Date:        date,
				ScheduleRow: scheduleRow,
			}

			reboksIDs, ok := catalog.LookupReboksIDs(mapOfReboksIDs, scheduleRow.Venue, scheduleRow.SubVenue, scheduleRow.Activity)

			if !ok {
				skipped = append(skipped, dateStr+" "+scheduleRow.Venue+" "+scheduleRow.SubVenue+" "+scheduleRow.Activity)
				continue
			}
			currShot.ReboksIDs = reboksIDs

			wantedStartHours := make(map[int]bool, len(scheduleRow.StartHours))

			for hour := range scheduleRow.StartHours {
				wantedStartHours[hour] = true
			}
			currShot.WantedStartHours = wantedStartHours

			currShot.DateFormattedForRebokInput = reboks.FormatDateForRebokInput(date)

			currShot.FallbackParams = reboks.BuildParamsForRebokRequest(reboksIDs, dateStr)

			mapOfShots[dateStr] = append(mapOfShots[dateStr], currShot)
		}

	}

	return mapOfShots, skipped

}
