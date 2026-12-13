package database

import (
	"context"
	"fmt"
)

const selectFacilityIDsQuery = `SELECT id, venue, sub_venue FROM facilities WHERE type = 'reboks'`

// FacilityKey maps to a facility by venue and sub-venue
type FacilityKey struct {
	Venue    string
	SubVenue string
}

// SELECT id, venue, sub_venue FROM facilities WHERE type = 'reboks'
// FacilityIDs returns the id of every reboks facility
func (s *Store) FacilityIDs(ctx context.Context) (map[FacilityKey]int, error) {
	rows, err := s.pool.Query(ctx, selectFacilityIDsQuery)
	if err != nil {
		return nil, fmt.Errorf("query facilities: %w", err)
	}
	defer rows.Close()

	facilityIDs := map[FacilityKey]int{}
	for rows.Next() {
		var id int
		var key FacilityKey
		err := rows.Scan(&id, &key.Venue, &key.SubVenue)
		if err != nil {
			return nil, fmt.Errorf("scan facility: %w", err)
		}
		facilityIDs[key] = id
	}
	return facilityIDs, rows.Err()
}
