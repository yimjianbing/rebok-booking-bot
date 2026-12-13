package booking

import (
	"fmt"
	"log"
	"time"

	"github.com/yimjianbing/rebok-booking-bot/internal/reboks"
)

func FilterWantedSlots(slots []reboks.Slot, wanted map[int]bool) []reboks.Slot {
	var filteredSlots []reboks.Slot
	seenHours := map[int]bool{}

	for _, slot := range slots {
		startTime, err := parseTimeFromToInt(slot.TimeFrom)
		if err != nil {
			log.Printf("skip slot %q: %v", slot.TimeFrom, err)
			continue
		}
		if wanted[startTime] && !seenHours[startTime] {
			filteredSlots = append(filteredSlots, slot)
			seenHours[startTime] = true
		}
	}
	return filteredSlots
}

func parseTimeFromToInt(timeFrom string) (int, error) {
	timeObj, err := time.Parse("3:04 pm", timeFrom)
	if err != nil {
		return 0, err
	}

	if timeObj.Minute() != 0 {
		return 0, fmt.Errorf("unexpected minute value in timeFrom: %s, supposed to be x:00", timeFrom)
	}
	return timeObj.Hour(), nil
}
