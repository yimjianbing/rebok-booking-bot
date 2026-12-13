package database

import (
	"context"
	"fmt"
	"time"
)

const insertSingleScheduleQuery = `
		INSERT INTO facility_single_schedules (facility_id, date, hour)
		VALUES ($1, $2, $3)
		ON CONFLICT (facility_id, date, hour) DO NOTHING`
		
// SingleSchedule is a struct at the granularity of 1 booked hour of 1 facility on 1 date
type SingleSchedule struct {
	FacilityID int
	Date       time.Time
	Hour       int
}

// InsertSingleSchedule saves one booked hour. Saving the same hour twice does nothing.
func (s *Store) InsertSingleSchedule(ctx context.Context, row SingleSchedule) error {
	_, err := s.pool.Exec(ctx, insertSingleScheduleQuery, row.FacilityID, row.Date, row.Hour)
	if err != nil {
		return fmt.Errorf("insert facility %d %s hour %d: %w", row.FacilityID, row.Date.Format("2006-01-02"), row.Hour, err)
	}
	return nil
}