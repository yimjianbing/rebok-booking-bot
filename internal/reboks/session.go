package reboks

import (
	"context"
	"fmt"
	"net/url"
	"time"
)

const (
	profileSupplementaryPath  = "/profile/supplementary"
	groupExclusiveBookingPath = "/facilities/group_exclusive_booking"
)

// GET  /profile/supplementary
// POST /profile/supplementary
// form fields: sid, csrf_test_name
// SelectGroup picks the booking group via sid field for this session
func (c *Client) SelectGroup(sid string) error {
	_, err := c.FetchHTMLPage(profileSupplementaryPath)
	if err != nil {
		return err
	}
	_, err = c.PostHTML(profileSupplementaryPath, url.Values{"sid": {sid}})
	if err != nil {
		return err
	}
	return nil
}

// GET /facilities/group_exclusive_booking
// OpenExclusiveSession opens the group exclusive booking page
func (c *Client) OpenExclusiveSession() error {
	_, err := c.FetchHTMLPage(groupExclusiveBookingPath)
	if err != nil {
		return err
	}
	return nil
}

// KeepAlive keeps the session alive by sending a GET request to the home page every specified duration
func (c *Client) KeepAlive(ctx context.Context, every time.Duration) {
	ticker := time.NewTicker(every)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			_, err := c.FetchHTMLPage("/home")
			fmt.Printf("KeepAlive: sent keepalive request to /home\n")
			if err != nil {
				// Log the error but continue the loop
				fmt.Printf("KeepAlive error: %v\n", err)
			}
		}
	}
}
