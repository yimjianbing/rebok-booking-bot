package reboks

import (
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/yimjianbing/rebok-booking-bot/internal/catalog"
)

// groupOneID is the locked constant for "NUS Halls & Residential Colleges".
const (
	searchPath = "/facilities/group_booking"
)

var (
	rowRegex        = regexp.MustCompile(`<tr>\s*<td>(\d+)</td>\s*<td>([^<]+)</td>\s*<td>([^<]+)</td>\s*<td>([^<]+)</td>\s*<td>([^<]+)</td>\s*<td>([^<]+)</td>\s*</tr>`)
	paramsRegex     = regexp.MustCompile(`id="params"[^>]*value="([^"]*)"`)
	captchaRegex    = regexp.MustCompile(`(?i)Solving Captcha|captcha_setup|captcha_response`)
	captchaImgRegex = regexp.MustCompile(`src="([^"]*captcha_setup[^"]*)"`)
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
	for _, m := range rowRegex.FindAllStringSubmatch(html, -1) {
		n, _ := strconv.Atoi(strings.TrimSpace(m[1]))
		slots = append(slots, Slot{
			RowNum:   n,
			Venue:    strings.TrimSpace(m[2]),
			SubVenue: strings.TrimSpace(m[3]),
			Date:     strings.TrimSpace(m[4]),
			TimeFrom: strings.TrimSpace(m[5]),
			TimeTo:   strings.TrimSpace(m[6]),
		})
	}
	params := ""
	if pm := paramsRegex.FindStringSubmatch(html); pm != nil {
		params = pm[1]
	}
	return slots, params
}

func isCaptchaPage(html string) bool {
	return captchaRegex.MatchString(html)
}

func isGroupBookingPage(html string) bool {
	return strings.Contains(html, "group_activity_filter")
}

func (c *Client) FetchAvailableSlots(ids catalog.ReboksIDs, groupFilterOneID, groupFilterTwoID, date string) ([]Slot, string, error) {
	searchURL := BuildSearchURL(ids, c.csrf, groupFilterOneID, groupFilterTwoID, date, date)

	resp, err := c.FetchHTMLPage(searchURL)
	if err != nil {
		return nil, "", fmt.Errorf("fetch available slots: %w", err)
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
