package booking

import (
	"fmt"
	"time"

	"github.com/yimjianbing/rebok-booking-bot/internal/database"
	"github.com/yimjianbing/rebok-booking-bot/internal/reboks"
)

// CartItemsToSingleSchedules converts a list of booked cart items into database single schedule rows
func CartItemsToSingleSchedules(mapOfShots map[string][]Shot, facilityIDs map[database.FacilityKey]int, items []reboks.CartItem) []database.SingleSchedule {
	var rows []database.SingleSchedule

	for _, item := range items {
		key, ok := cartKeyFromItem(item)
		if !ok {
			fmt.Printf("skip cart item %s %s %s: bad start time\n", item.SubVenue, item.Date, item.TimeFrom)
			continue
		}
		date, err := time.Parse("2006-01-02", item.Date)
		if err != nil {
			fmt.Printf("skip cart item %s %s: bad date\n", item.SubVenue, item.Date)
			continue
		}

		venue := ""
		for _, shot := range mapOfShots[item.Date] {
			if shot.ScheduleRow.SubVenue == item.SubVenue {
				venue = shot.ScheduleRow.Venue
				break
			}
		}

		facilityID, ok := facilityIDs[database.FacilityKey{Venue: venue, SubVenue: item.SubVenue}]
		if !ok {
			fmt.Printf("skip cart item %s %s: no facility id for venue %q\n", item.SubVenue, item.Date, venue)
			continue
		}

		rows = append(rows, database.SingleSchedule{FacilityID: facilityID, Date: date, Hour: key.hour})
	}
	return rows
}
