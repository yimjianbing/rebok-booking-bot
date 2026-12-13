package reboks

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
)

const (
	cartPath            = "/cart"
	deleteCartItemPath  = "/cart/ajax/deleteFacility"
	checkoutSuccessText = "Booking Submitted"
	maxCartDeletes      = 500
	addCart             = "Add to shopping cart"
	maxParallelDeletes  = 6
)

var cartItemRegex = regexp.MustCompile(`data-options='(\{[^']+\})'`)

var cartDeleteRegex = regexp.MustCompile(`class="deleteFacility"\s+data-id="(\d+)"\s+data-booking-id="(\d+)"`)

var cartRowRegex = regexp.MustCompile(`class="deleteFacility"\s+data-id="(\d+)"\s+data-booking-id="(\d+)"\s+data-options='(\{[^']+\})'`)

type CartItem struct {
	ActivityID string `json:"activityId"`
	SubVenue   string `json:"subvenueName"`
	Date       string `json:"bookingAt"`
	TimeFrom   string `json:"timeFrom"`
	TimeTo     string `json:"timeTo"`
}

type cartEntry struct {
	cartID    string
	bookingID string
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
// PruneCart deletes every item in the cart and returns how many it deleted.
func (c *Client) PruneCart(keep func(CartItem) bool) (int, error) {

	html, err := c.FetchHTMLPage(cartPath)
	if err != nil {
		return 0, fmt.Errorf("clear cart: %w", err)
	}

	var toDelete []cartEntry
	seen := map[string]bool{}
	for _, match := range cartRowRegex.FindAllStringSubmatch(html, -1) {
		cartID, bookingID := match[1], match[2]
		if seen[cartID] {
			continue
		}
		seen[cartID] = true

		item := CartItem{}
		err := json.Unmarshal([]byte(match[3]), &item)

		if err != nil {
			return 0, fmt.Errorf("prune cart: unmarshal cart item: %w", err)
		}

		if keep(item) {
			continue
		}

		toDelete = append(toDelete, cartEntry{cartID: cartID, bookingID: bookingID})
	}

	errs := make([]error, len(toDelete))
	limit := make(chan struct{}, maxParallelDeletes)

	var wg sync.WaitGroup

	for i, entry := range toDelete {
		wg.Go(func() {
			limit <- struct{}{}
			defer func() { <-limit }()

			form := url.Values{
				"shopping_cart_item_id": {entry.cartID},
				"booking_id":            {entry.bookingID},
			}
			_, errs[i] = c.PostHTML(deleteCartItemPath, form)
		})
	}
	wg.Wait()

	deletedCount := 0
	for _, err := range errs {
		if err == nil {
			deletedCount++
		}
	}
	err = errors.Join(errs...)
	if err != nil {
		return deletedCount, fmt.Errorf("clear cart: %w", err)
	}
	return deletedCount, nil

}

// ClearCart deletes every item in the cart, checks the cart is empty afterwards, and returns how many it deleted
func (c *Client) ClearCart() (int, error) {
	deletedCount, err := c.PruneCart(func(CartItem) bool { return false })
	if err != nil {
		return deletedCount, fmt.Errorf("clear cart: %w", err)
	}

	// check afterwards if cart has been cleared properly and completely
	items, err := c.GetCart()
	if err != nil {
		return deletedCount, fmt.Errorf("clear cart: %w", err)
	}

	if len(items) > 0 {
		return deletedCount, fmt.Errorf("clear cart: %d item(s) left after deleting", len(items))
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
