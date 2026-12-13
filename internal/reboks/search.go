package reboks

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/yimjianbing/rebok-booking-bot/internal/catalog"
)

const (
	searchPath = "/facilities/group_booking"
)

var (
	rowRegex    = regexp.MustCompile(`<tr>\s*<td>(\d+)</td>\s*<td>([^<]+)</td>\s*<td>([^<]+)</td>\s*<td>([^<]+)</td>\s*<td>([^<]+)</td>\s*<td>([^<]+)</td>\s*</tr>`)
	paramsRegex = regexp.MustCompile(`id="params"[^>]*value="([^"]*)"`)
)

var (
	ErrCaptcha        = errors.New("reboks: captcha page")
	ErrNotBookingPage = errors.New("reboks: not a booking page")
)

// Slot is one parsed live-search result row.
type Slot struct {
	RowNum   int
	Venue    string
	SubVenue string
	Date     string
	TimeFrom string
	TimeTo   string
}

func BuildSearchURL(rebokIDs catalog.ReboksIDs, csrf, groupFilterOneID, groupFilterTwoID, dateFrom, dateTo string) string {

	queryStruct := url.Values{
		"csrf_test_name":        {csrf},
		"group_filter_one":      {groupFilterOneID},
		"group_filter_two":      {groupFilterTwoID},
		"group_activity_filter": {rebokIDs.ActivityID},
		"group_venue_filter":    {rebokIDs.VenueID},
		"group_subvenue_filter": {rebokIDs.SubVenueID},
		"day_filter":            {""},
		"date_filter_from":      {dateFrom},
		"date_filter_to":        {dateTo},
		"time_filter_from":      {""},
		"time_filter_to":        {""},
		"search":                {"Search"},
	}

	return searchPath + "?" + queryStruct.Encode()
}

func ParseSearchResultsFromFetchAvailableSlots(html string) ([]Slot, string) {
	var slots []Slot
	for _, match := range rowRegex.FindAllStringSubmatch(html, -1) {
		rowNum, _ := strconv.Atoi(strings.TrimSpace(match[1]))
		slots = append(slots, Slot{
			RowNum:   rowNum,
			Venue:    strings.TrimSpace(match[2]),
			SubVenue: strings.TrimSpace(match[3]),
			Date:     strings.TrimSpace(match[4]),
			TimeFrom: strings.TrimSpace(match[5]),
			TimeTo:   strings.TrimSpace(match[6]),
		})
	}
	params := ""
	if paramsMatch := paramsRegex.FindStringSubmatch(html); paramsMatch != nil {
		params = paramsMatch[1]
	}
	return slots, params
}

func isGroupBookingPage(html string) bool {
	return strings.Contains(html, "group_activity_filter")
}

// GET /facilities/group_booking
// FetchAvailableSlots searches one court on one date, solving any captcha
// query params: csrf_test_name,
//
//		 group_filter_one,
//		 group_filter_two,
//		 group_activity_filter,
//	  group_venue_filter,
//		 group_subvenue_filter,
//		 day_filter,
//		 date_filter_from,
//	  date_filter_to,
//		 time_filter_from,
//		 time_filter_to,
//		 search
func (c *Client) FetchAvailableSlots(ctx context.Context, ids catalog.ReboksIDs, groupFilterOneID, groupFilterTwoID, date string, solver CaptchaSolver) ([]Slot, string, error) {
	searchURL := BuildSearchURL(ids, c.CSRFToken(), groupFilterOneID, groupFilterTwoID, date, date)

	resp, err := c.FetchHTMLPage(searchURL)
	if err != nil {
		return nil, "", fmt.Errorf("fetch available slots: %w", err)
	}

	// whole block below dedicated to solving captcha if it appears, with a maximum of 3 tries

	noOfTries := 0
	for isCaptchaPage(resp) && noOfTries < maxCaptchaSubmits {

		captchaCode, err := c.getCaptchaCode(ctx, solver, resp)
		if err != nil {
			return nil, "", fmt.Errorf("get captcha from html: %w", err)
		}

		resp, err = c.submitCaptchaCodeToRebok(searchURL, captchaCode)

		if err != nil {
			return nil, "", fmt.Errorf("solve captcha: %w", err)
		}

		c.deleteCaptchaCode(captchaCode) //so next try will get a new captcha code
		noOfTries++
	}

	if isCaptchaPage(resp) {
		return nil, "", ErrCaptcha
	}

	slots, paramsToken := ParseSearchResultsFromFetchAvailableSlots(resp)

	if len(slots) == 0 && !isGroupBookingPage(resp) {
		return nil, "", ErrNotBookingPage
	}
	return slots, paramsToken, nil
}
