package reboks

import (
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"regexp"
	"sync"
	"time"

	"golang.org/x/sync/singleflight"
)

var csrfRegex = regexp.MustCompile(`name="csrf_test_name"\s+value="([^"]+)"`)

type Client struct {
	httpClient    *http.Client
	baseURL       string
	csrf          string
	captchaFlight singleflight.Group
	captchaMutex  sync.Mutex
	captchaCode   string
}

func NewClient(baseURL string, mapOfCookies map[string]string) (*Client, error) {

	jar, err := cookiejar.New(nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create cookie jar: %w", err)
	}

	urlStruct, err := url.Parse(baseURL)
	if err != nil {
		return nil, fmt.Errorf("failed to parse base URL: %w", err)
	}

	cookies := []*http.Cookie{}

	for key, value := range mapOfCookies {
		cookies = append(cookies, &http.Cookie{
			Name:  key,
			Value: value,
			Path:  "/",
		})
	}

	jar.SetCookies(urlStruct, cookies)

	httpClient := &http.Client{
		Jar:     jar,
		Timeout: 30 * time.Second,
	}

	newClient := &Client{
		httpClient: httpClient,
		baseURL:    baseURL,
	}

	return newClient, nil
}

func (c *Client) extractAndSetCSRFToken(html string) {
	matches := csrfRegex.FindStringSubmatch(html)
	if len(matches) >= 2 {
		c.csrf = matches[1]
	}
}

func (c *Client) CSRFToken() string {

	return c.csrf
}

func (c *Client) FetchHTMLPage(path string) (string, error) {
	resp, err := c.httpClient.Get(c.baseURL + path)
	if err != nil {
		return "", fmt.Errorf("failed to fetch HTML page: %w", err)
	}
	defer resp.Body.Close()

	respCode := resp.StatusCode
	if respCode < 200 || respCode >= 300 {
		return "", fmt.Errorf("unexpected response code: %d", respCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read HTML page: %w", err)
	}

	c.extractAndSetCSRFToken(string(body))

	return string(body), nil
}

func (c *Client) PostHTML(path string, form url.Values) (string, error) {

	form.Set("csrf_test_name", c.csrf)

	resp, err := c.httpClient.PostForm(c.baseURL+path, form)
	if err != nil {
		return "", fmt.Errorf("failed to post HTML form: %w", err)
	}
	defer resp.Body.Close()

	respCode := resp.StatusCode
	if respCode < 200 || respCode >= 300 {
		return "", fmt.Errorf("unexpected response code: %d", respCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response body: %w", err)
	}

	c.extractAndSetCSRFToken(string(body))

	return string(body), nil
}
