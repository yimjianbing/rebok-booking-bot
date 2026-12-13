package reboks

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"regexp"
	"strconv"
	"time"
)

const (
	maxCaptchaSubmits = 3
)

var (
	captchaRegex    = regexp.MustCompile(`(?i)Solving Captcha|captcha_setup|captcha_response`)
	captchaImgRegex = regexp.MustCompile(`src="([^"]*captcha_setup[^"]*)"`)
)

type CaptchaSolver interface {
	Solve(ctx context.Context, img []byte) (string, error)
}

func isCaptchaPage(html string) bool {
	return captchaRegex.MatchString(html)
}

func findCaptchaImageURL(html string) (string, error) {
	matches := captchaImgRegex.FindStringSubmatch(html)
	if len(matches) < 2 {
		return "", fmt.Errorf("captcha image URL not found in HTML")
	}
	return matches[1], nil
}

// GET <captcha_setup URL from the html page>
// query params: _r (current timestamp in nanoseconds)
// downloadCaptchaImage downloads the captcha picture shown on a search page.
func (c *Client) downloadCaptchaImage(html string) ([]byte, error) {
	imgURL, err := findCaptchaImageURL(html)
	if err != nil {
		return nil, fmt.Errorf("fetch captcha image: %w", err)
	}

	resp, err := c.httpClient.Get(imgURL + "&_r=" + strconv.FormatInt(time.Now().UnixNano(), 10)) //the &_r= is to prevent the same captcha iamge form being sent in a second request
	if err != nil {
		return nil, fmt.Errorf("fetch captcha image: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("fetch captcha image: unexpected status code %d", resp.StatusCode)
	}

	imgBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("fetch captcha image: %w", err)
	}

	return imgBytes, nil
}

func (c *Client) getCaptchaCode(ctx context.Context, solver CaptchaSolver, html string) (string, error) {
	c.captchaMutex.Lock()

	code := c.captchaCode
	c.captchaMutex.Unlock()

	if code != "" { //means that the captcha code has already been solved and stored in the client, so we can just return it
		return code, nil
	}

	captcha_code_raw, err, _ := c.captchaFlight.Do("captcha", func() (any, error) {
		imgBytes, err := c.downloadCaptchaImage(html)
		if err != nil {
			return nil, fmt.Errorf("download captcha image: %w", err)
		}

		code, err := solver.Solve(ctx, imgBytes)
		if err != nil {
			return nil, fmt.Errorf("solve captcha: %w", err)
		}

		c.captchaMutex.Lock()
		c.captchaCode = code
		c.captchaMutex.Unlock()

		return code, nil

	})
	if err != nil {
		return "", fmt.Errorf("get captcha code: %w", err)
	}

	return captcha_code_raw.(string), nil

}

// POST /facilities/group_booking?<search query>
// form field: captcha_response, csrf_test_name
// submitCaptchaCodeToRebok sends the solved code back to the search page
func (c *Client) submitCaptchaCodeToRebok(searchURL, code string) (string, error) {
	form := url.Values{}
	form.Set("captcha_response", code)

	resp, err := c.PostHTML(searchURL, form)
	if err != nil {
		return "", fmt.Errorf("submit captcha: %w", err)
	}

	return resp, nil
}

func (c *Client) deleteCaptchaCode(code string) {
	c.captchaMutex.Lock()
	defer c.captchaMutex.Unlock()
	if c.captchaCode == code {
		c.captchaCode = ""
	}

}
