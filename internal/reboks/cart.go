package reboks

import (
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

const (
	cartPath            = "/cart"
	deleteCartItemPath  = "/cart/ajax/deleteFacility"
	checkoutSuccessText = "Booking Submitted"
	maxCartDeletes      = 500
	add_cart            = "Add to shopping cart"
)

var cartItemRegex = regexp.MustCompile(`data-options='(\{[^']+\})'`)

var cartDeleteRegex = regexp.MustCompile(`class="deleteFacility"\s+data-id="(\d+)"\s+data-booking-id="(\d+)"`)

type CartItem struct {
	ActivityID string `json:"activityId"`
	SubVenue   string `json:"subvenueName"`
	Date       string `json:"bookingAt"`
	TimeFrom   string `json:"timeFrom"`
	TimeTo     string `json:"timeTo"`
}

// GET /facilities/group_booking
// query params: csrf_test_name, result, params, add_cart
// AddToCart adds the given search rows to the reboks cart
// returns an error if reboks does not answer with a 2xx resp code
func (c *Client) AddToCart(slots []Slot, params string) error {

	rowNums := make([]string, 0, len(slots))
	for _, slot := range slots {
		rowNums = append(rowNums, strconv.Itoa(slot.RowNum))
	}

	result := strings.Join(rowNums, "|")

	query := url.Values{
		"result":   {result},
		"params":   {params},
		"add_cart": {"Add to shopping cart"},
	}

	_, err := c.FetchHTMLPageWithQuery(searchPath, query)

	if err != nil {
		return fmt.Errorf("add to cart: %w", err)
	}

	return nil

}

// GET /cart, parses each data-options='{...}' json into a CartItem struct
// GetCart reads every item currently in the REBOKS cart
func (c *Client) GetCart() ([]CartItem, error) {
	html, err := c.FetchHTMLPage(cartPath)
	if err != nil {
		return nil, fmt.Errorf("get cart: %w", err)
	}

	var items []CartItem

	matches := cartItemRegex.FindAllStringSubmatch(html, -1)
	seen := map[string]bool{}
	for _, match := range matches {
		item := CartItem{}
		err := json.Unmarshal([]byte(match[1]), &item)
		if err != nil {
			return nil, fmt.Errorf("get cart: unmarshal cart item: %w", err)
		}
		key := item.SubVenue + "|" + item.Date + "|" + item.TimeFrom
		if seen[key] {
			continue
		}
		items = append(items, item)
		seen[key] = true
	}

	return items, nil
}

// GET  /cart (finds every deleteFacility link)
// POST /cart/ajax/deleteFacility
// form field: shopping_cart_item_id, booking_id, csrf_test_name (once per item)
// GET  /cart again, errors if anything is left
// ClearCart deletes every item in the cart and returns how many it deleted.
func (c *Client) ClearCart() (int, error) {

	html, err := c.FetchHTMLPage(cartPath)
	if err != nil {
		return 0, fmt.Errorf("clear cart: %w", err)
	}

	deletedCount := 0
	matches := cartDeleteRegex.FindAllStringSubmatch(html, -1)

	for _, match := range matches {
		if deletedCount >= maxCartDeletes {
			break
		}
		cartID := match[1]
		bookingID := match[2]

		form := url.Values{
			"shopping_cart_item_id": {cartID},
			"booking_id":            {bookingID},
		}

		_, err := c.PostHTML(deleteCartItemPath, form)
		if err != nil {
			return deletedCount, fmt.Errorf("clear cart: %w", err)
		}
		deletedCount++

	}

	//check if cart is empty
	html, err = c.FetchHTMLPage(cartPath)
	if err != nil {
		return deletedCount, fmt.Errorf("clear cart: %w", err)
	}

	newMatches := cartDeleteRegex.FindAllStringSubmatch(html, -1)
	if len(newMatches) > 0 {
		return deletedCount, fmt.Errorf("clear cart: cart not empty after deletion")
	}

	return deletedCount, nil
}

// Checkout submits the cart and reports whether REBOKS showed the "Booking Submitted" page.
// POST /cart  form: remark, pay="SUBMIT NOW", csrf_test_name
func (c *Client) Checkout(remark string) (bool, error) {
	form := url.Values{
		"remark": {remark},
		"pay":    {"SUBMIT NOW"},
	}

	body, err := c.PostHTML(cartPath, form)
	if err != nil {
		return false, fmt.Errorf("checkout: %w", err)
	}

	if strings.Contains(body, checkoutSuccessText) {
		return true, nil
	}

	return false, nil

}
