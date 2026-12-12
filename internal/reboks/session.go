package reboks

import "net/url"

const (
	profileSupplementaryPath = "/profile/supplementary"
	exclusiveBookingPath     = "/facilities/group_exclusive_booking"
)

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

func (c *Client) OpenExclusiveSession() error {
	_, err := c.FetchHTMLPage(exclusiveBookingPath)
	if err != nil {
		return err
	}
	return nil
}
