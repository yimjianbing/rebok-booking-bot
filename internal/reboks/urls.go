package reboks

import (
	"strings"
	"time"

	"github.com/yimjianbing/rebok-booking-bot/internal/catalog"
)




const (
    paramsPrefix = "732" // constant copied from REBOKS's own params value
    paramsMode   = "5"   // constant, meaning unknown
)
/**
 slot:   1     2      3     4          5          6   7   8    9  10
       732 | 249 |  7  | 2026-12-18 | 2026-12-18 |   | 5 | 62 |   |
       ???  act   venue  date from    date to     ""  ???  sub  ""  ""

**/
func BuildParamsForRebokRequest(ids catalog.ReboksIDs, date string) string {
	// currently bot only books in a time range of 1 day, hence the datefrom and dateto are the same, but 
	// if there is a need to change the range, this implementation gives the ability to do so by changing the dateFrom and dateTo values
	dateFrom := date
	dateTo := date

    fields := []string{
        paramsPrefix,
        ids.ActivityID,
        ids.VenueID,
        dateFrom,
        dateTo,
        "",
        paramsMode,
        ids.SubVenueID,
        "",
        "",
    }
    return strings.Join(fields, "|")
}


func FormatDateForRebokInput(t time.Time) string {
	return t.Format("Mon, 02 Jan 2006")
}