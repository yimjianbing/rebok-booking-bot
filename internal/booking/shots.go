package booking

import (
	"time"

	"github.com/yimjianbing/rebok-booking-bot/internal/catalog"
	"github.com/yimjianbing/rebok-booking-bot/internal/reboks"
)

// shot is one precomputed (date, group) search: everything the hot path needs
// except the live CSRF token, which is injected when the search URL is built at
// fire time.
type shot struct {
	Date                       time.Time
	DateFormattedForRebokInput string
	Group                      bookingGroup
	Wanted                     map[int]bool
	FallbackParams             string
	ReboksIDs                  catalog.ReboksIDs
}

func CreateMapOfShots(groupsByWeekday map[time.Weekday][]bookingGroup, window []time.Time, mapOfReboksIDs map[catalog.CatalogKey]catalog.ReboksIDs) (mapOfShots map[string][]shot, skipped []string) {

	mapOfShots = make(map[string][]shot, len(window)) //use date string as key to sort sohts by specific dates

	for _, date := range window {
		dateStr := date.Format("2006-01-02")

		currBookingGroups := groupsByWeekday[date.Weekday()]
		// all weekdays are keyed into groupsByWeekday, so no need to check for ok here as the second variable output

		for _, group := range currBookingGroups {
			currShot := shot{
				Date:  date,
				Group: group,
			}

			reboksIDs, ok := catalog.LookupReboksIDs(mapOfReboksIDs, group.Venue, group.SubVenue, group.Activity)

			if !ok {
				skipped = append(skipped, dateStr+" "+group.Venue+" "+group.SubVenue+" "+group.Activity)
				continue
			}
			currShot.ReboksIDs = reboksIDs

			wanted := make(map[int]bool, len(group.Hours))

			for hour := range group.Hours {
				wanted[hour] = true
			}
			currShot.Wanted = wanted

			currShot.DateFormattedForRebokInput = reboks.FormatDateForRebokInput(date)

			currShot.FallbackParams = reboks.BuildParamsForRebokRequest(reboksIDs, dateStr)

			mapOfShots[dateStr] = append(mapOfShots[dateStr], currShot)
		}

	}

	return mapOfShots, skipped

}
