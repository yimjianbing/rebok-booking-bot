package catalog

import (
	"encoding/json"
	"fmt"
	"os"
)

type Catalog struct {
	GeneratedAt   string         `json:"generatedAt"`
	FilterOneID   string         `json:"filterOneId"`
	FilterOneName string         `json:"filterOneName"`
	Venues        []CatalogVenue `json:"venues"`
}

type CatalogVenue struct {
	Venue     string            `json:"venue"`
	SubVenues []CatalogSubVenue `json:"subVenues"`
}

type CatalogSubVenue struct {
	SubVenue   string            `json:"subVenue"`
	Activities []CatalogActivity `json:"activities"`
}

type CatalogActivity struct {
	Activity   string `json:"activity"`
	ActivityID string `json:"activityId"`
	VenueID    string `json:"venueId"`
	SubVenueID string `json:"subVenueId"`
}

type ReboksIDs struct {
	ActivityID string
	VenueID    string
	SubVenueID string
}

func LoadFromFile(path string) (*Catalog, error) {

	file, err := os.ReadFile(path)

	if err != nil {
		return nil, fmt.Errorf("read catalog %q: %w", path, err)
	}

	var output Catalog

	if err := json.Unmarshal(file, &output); err != nil {
		return nil, fmt.Errorf("unmarshal catalog %q: %w", path, err)
	}

	return &output, nil
}

type CatalogKey struct {
	venue    string
	subvenue string
	activity string
}

// CatalogIndex maps (venue, subVenue, activity) to numeric REBOKS IDs.
// The key uses NUL separators because venue/sub-venue strings never contain NUL.
func CreateMapOfReboksIDs(catalog *Catalog) map[CatalogKey]ReboksIDs {

	output := make(map[CatalogKey]ReboksIDs)

	for _, venue := range catalog.Venues {
		for _, subVenue := range venue.SubVenues {
			for _, activity := range subVenue.Activities {
				key := CatalogKey{
					venue:    venue.Venue,
					subvenue: subVenue.SubVenue,
					activity: activity.Activity,
				}
				output[key] = ReboksIDs{
					ActivityID: activity.ActivityID,
					VenueID:    activity.VenueID,
					SubVenueID: activity.SubVenueID,
				}
			}
		}
	}

	return output
}

func LookupReboksIDs(catalogIndex map[CatalogKey]ReboksIDs, venue, subVenue, activity string) (ReboksIDs, bool) {
	key := CatalogKey{
		venue:    venue,
		subvenue: subVenue,
		activity: activity,
	}

	ids, ok := catalogIndex[key]
	return ids, ok
}
