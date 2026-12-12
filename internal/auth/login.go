package auth

import (
	"context"
	"os"
	"time"

	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/chromedp"
)

const (
	defaultTimeout = 3 * time.Minute
	nusStudentLink = `//a[contains(text(),"Sign in as NUS Student")]`
)

func Login(ctx context.Context, baseURL, username, password string) (map[string]string, error) {

	ctx, cancel := context.WithTimeout(ctx, defaultTimeout)
	defer cancel()

	listOfAllocatorOptions := chromedp.DefaultExecAllocatorOptions[:] //initialise flags for chromedp(incldues headless set to true). and cast into slice to allow appending

	listOfAllocatorOptions = append(listOfAllocatorOptions, chromedp.NoSandbox)

	chromiumPath := os.Getenv("CHROMIUM_PATH") // get the path to the chromium binary from the environment variable CHROMIUM_PATH

	if chromiumPath != "" {
		listOfAllocatorOptions = append(listOfAllocatorOptions, chromedp.ExecPath(chromiumPath)) 
	}

	allocatorContext, cancel := chromedp.NewExecAllocator(ctx, listOfAllocatorOptions...) // create a new allocator context as child of withtimeout context, representing the chrome process
	defer cancel()
	
	browserContext, cancel := chromedp.NewContext(allocatorContext) // create a new chrome context from the allocator context as a child of the allocator context representing the tab
	defer cancel()

	mapOfCookies := make(map[string]string)

	err := chromedp.Do(browserContext,
		chromedp.Navigate(baseURL),
		chromedp.WaitVisible(nusStudentLink), //wait for page to load
		chromedp.Click(nusStudentLink), //click on login
		chromedp.WaitVisible(chromedp.CSS(`input[name="UserName"]`)), //redirected to vaf.nus.edy.sg
		chromedp.SendKeys(chromedp.CSS(`input[name="UserName"]`), username),
		chromedp.SendKeys(chromedp.CSS(`input[name="Password"]`), password),
		chromedp.Click(chromedp.ID("submitButton")), 
		chromedp.WaitReady(chromedp.CSS("#signout")), //means we have reached /home of reboks
	)
	if err != nil {
		return nil, err
	}

	result, err := chromedp.Call(browserContext, network.GetCookies, network.GetCookiesParams{})
	if err != nil {
		return nil, err
	}
	for _, cookie := range result.Cookies {
		mapOfCookies[cookie.Name] = cookie.Value
	}

	return mapOfCookies, nil
}
