package reboks

import (
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"sync"
	"time"

	"golang.org/x/sync/singleflight"
)

const csrfCookieName = "csrf_cookie_name"

type Client struct {
	httpClient    *http.Client
	baseURL       string
	parsedBaseURL *url.URL
	captchaFlight singleflight.Group
	captchaMutex  sync.Mutex
	captchaCode   string
	transport     *http.Transport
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

	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.MaxConnsPerHost = 64
	transport.MaxIdleConnsPerHost = 64

	httpClient := &http.Client{
		Jar:       jar,
		Timeout:   30 * time.Second,
		Transport: transport,
	}

	newClient := &Client{
		httpClient:    httpClient,
		baseURL:       baseURL,
		parsedBaseURL: urlStruct,
	}

	return newClient, nil
}

func (c *Client) CSRFToken() string {

	cookies := c.httpClient.Jar.Cookies(c.parsedBaseURL)

	for _, cookie := range cookies {
		if cookie.Name == csrfCookieName {
			return cookie.Value
		}
	}

	return ""
}

// GET <path>, errors on a non-2xx code
// FetchHTMLPage GETs baseURL+path and returns the stringified page body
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

	return string(body), nil
}

// GET <path>?<query>&csrf_test_name=..., errors on a non-2xx code
// FetchHTMLPageWithQuery GETs path with the query (plus csrf_test_name) and returns the body
// Abstracts on top of the existing FetchHTMLPage method, adding the query params and csrf_test_name
func (c *Client) FetchHTMLPageWithQuery(path string, query url.Values) (string, error) {
	query.Set("csrf_test_name", c.CSRFToken())
	resp, err := c.FetchHTMLPage(path + "?" + query.Encode())
	if err != nil {
		return "", fmt.Errorf("failed to fetch HTML page with query: %w", err)
	}

	return resp, nil
}

// POST <path>, form: <caller's fields> + csrf_test_name (logic is handled here)
// PostHTML posts a form to baseURL + path and returns the stringified response body
func (c *Client) PostHTML(path string, form url.Values) (string, error) {

	form.Set("csrf_test_name", c.CSRFToken())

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

	return string(body), nil
}
