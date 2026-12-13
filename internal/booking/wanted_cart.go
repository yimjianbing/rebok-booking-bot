package booking

import (
	"strconv"
	"strings"

	"github.com/yimjianbing/rebok-booking-bot/internal/reboks"
)

type cartKey struct {
	subVenue string
	date     string
	hour     int
}

// WantedCartKeys looks up every single slot, across every date in mapOfShots and returns a map of cartKeys that are wanted
func WantedCartKeys(mapOfShots map[string][]Shot) map[cartKey]bool {
	mapOfWantedCartKeys := map[cartKey]bool{}
	for date, shots := range mapOfShots {
		for _, shot := range shots {
			for hour := range shot.WantedStartHours {

				key := cartKey{
					subVenue: shot.ScheduleRow.SubVenue,
					date:     date,
					hour:     hour,
				}

				mapOfWantedCartKeys[key] = true
			}
		}
	}
	return mapOfWantedCartKeys
}

// IsWantedCartItem reports whether a cart item (TimeFrom like "16:00:00") is a slot we wanted
func IsWantedCartItem(mapOfWantedCartKeys map[cartKey]bool, item reboks.CartItem) bool {
	hour, err := strconv.Atoi(strings.Split(item.TimeFrom, ":")[0])
	if err != nil {
		return false
	}
	key := cartKey{
		subVenue: item.SubVenue,
		date:     item.Date,
		hour:     hour,
	}

	return mapOfWantedCartKeys[key]
}

// cartKeyFromItem parses a cart item into a cartkey
func cartKeyFromItem(item reboks.CartItem) (cartKey, bool) {
	hour, err := strconv.Atoi(strings.Split(item.TimeFrom, ":")[0])
	if err != nil {
		return cartKey{}, false
	}
	return cartKey{subVenue: item.SubVenue, date: item.Date, hour: hour}, true
}
