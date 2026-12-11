package booking

import (
	"encoding/csv"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	// The CSV files are expected to have the following columns:
	// Priority,Venue,SubVenue,Activity,Hours
	// Example:
	// 0,Kent Ridge - Stadium,Stadium Field 1,Field No 1 (Halls/RCs) - After Hours (Start 9.30pm,21:00 22:00

	fieldsPerRecord = 5
	shouldTrimSpace = true
)

type bookingGroup struct {
	Priority       int
	Venue          string
	SubVenue       string
	Activity 	   string
	Hours          map[int]bool
}

var weekdayFiles = map[string]time.Weekday{
	"sunday.csv":    time.Sunday,
	"monday.csv":    time.Monday,
	"tuesday.csv":   time.Tuesday,
	"wednesday.csv": time.Wednesday,
	"thursday.csv":  time.Thursday,
	"friday.csv":    time.Friday,
	"saturday.csv":  time.Saturday,
}

func CreateScheduleDataStructure(dir string) (map[time.Weekday][]bookingGroup, error) {
	output := make(map[time.Weekday][]bookingGroup)

	for filename, weekday := range weekdayFiles {
		groups, err := parseBookingGroupsFromCSV(dir + "/" + filename)
		if err != nil {
			return nil, err
		}

		sort.SliceStable(groups, func(i, j int) bool {
			if groups[i].Priority != groups[j].Priority {
				return groups[i].Priority < groups[j].Priority // lower priority number means higher priority
			}
			if groups[i].SubVenue != groups[j].SubVenue {
				return groups[i].SubVenue < groups[j].SubVenue // if same priority, sort by subvenue lexicographically
			}
			return groups[i].Activity < groups[j].Activity // if same priority and subvenue, sort by activity lexicographically
		})

		output[weekday] = groups
	}
	return output, nil
}

func parseBookingGroupsFromCSV(filePath string) ([]bookingGroup, error) {
	file, err := os.Open(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("file not found: %s", filePath)
		}
		return nil, fmt.Errorf("open %s: %w", filePath, err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.FieldsPerRecord = fieldsPerRecord
	reader.TrimLeadingSpace = shouldTrimSpace

	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", filePath, err)
	}

	var groups []bookingGroup
	for i, record := range records {
		if i == 0 {
			continue // skip header
		}

		raw_priority := strings.TrimSpace(record[0])
		raw_venue := strings.TrimSpace(record[1])
		raw_subvenue := strings.TrimSpace(record[2])
		raw_activity := strings.TrimSpace(record[3])
		raw_hours := strings.TrimSpace(record[4])

		if raw_venue == "" || raw_subvenue == "" || raw_activity == "" {
			return nil, fmt.Errorf("%s row %d: empty venue/sub_venue/activity", filePath, i+1)
		}

		priority, err := strconv.Atoi(raw_priority)
		if err != nil {
			return nil, fmt.Errorf("%s row %d: bad priority %q: %w", filePath, i+1, raw_priority, err)
		}
		
		hours, err := parseScheduleHours(raw_hours)
		if err != nil {
			return nil, fmt.Errorf("%s row %d: %w", filePath, i+1, err)
		}
		
		groups = append(groups, bookingGroup{
			Venue:          raw_venue,
			SubVenue:       raw_subvenue,
			Activity: raw_activity,
			Priority:       priority,
			Hours:          hours,
		})
	}
	
	return groups, nil
}

func parseScheduleHours(raw string) (map[int]bool, error) {
	timeStrs := strings.Fields(raw)
	hours := make(map[int]bool)

	if len(timeStrs) == 0 {
		return nil, fmt.Errorf("empty hours")
	}

	for _, timeStr := range timeStrs {
		hour, err := strconv.Atoi(strings.Split(timeStr, ":")[0])
		if err != nil {
			return nil, fmt.Errorf("bad hour %q: %w", timeStr, err)
		}

		if hour < 0 || hour > 23 {
			return nil, fmt.Errorf("hour out of range: %d", hour)
		}
		
		hours[hour] = true
	}
	return hours, nil
}