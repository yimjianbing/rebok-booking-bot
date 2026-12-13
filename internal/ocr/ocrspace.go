package ocr

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"strings"
	"time"
)

const (
	ocrSpaceTimeout = 10 * time.Second
	ocrSpaceURL     = "https://api.ocr.space/parse/image"
)

type OCRSpace struct {
	apiKey     string
	httpClient *http.Client
}

type ocrSpaceResponse struct {
	ParsedResults         []ocrSpaceParsedResult `json:"ParsedResults"`
	OCRExitCode           int                    `json:"OCRExitCode"`
	IsErroredOnProcessing bool                   `json:"IsErroredOnProcessing"`
}

type ocrSpaceParsedResult struct {
	ParsedText string `json:"ParsedText"`
}

func NewOCRSpace(apiKey string) *OCRSpace {
	return &OCRSpace{
		apiKey: apiKey,
		httpClient: &http.Client{
			Timeout: ocrSpaceTimeout,
		},
	}
}

func (o *OCRSpace) Solve(ctx context.Context, img []byte) (string, error) {
	var buffer bytes.Buffer

	writer := multipart.NewWriter(&buffer)

	part, err := writer.CreateFormFile("file", "captcha.png")
	if err != nil {
		return "", fmt.Errorf("create form file: %w", err)
	}
	part.Write(img)
	writer.Close()

	postOCRSpaceURL := ocrSpaceURL + "?apikey=" + o.apiKey + "&OCREngine=3&language=eng&scale=true"

	req, err := http.NewRequestWithContext(ctx, "POST", postOCRSpaceURL, &buffer)
	if err != nil {
		return "", fmt.Errorf("create multi part form for ocrspace failed: %w", err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := o.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("send photo to ocrspace failed: %w", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("ocrspace: unexpected status code %d", resp.StatusCode)
	}

	var result ocrSpaceResponse
	err = json.NewDecoder(resp.Body).Decode(&result)
	if err != nil {
		return "", fmt.Errorf("ocrspace: failed to decode response: %w", err)
	}

	if result.IsErroredOnProcessing || len(result.ParsedResults) == 0 || result.OCRExitCode != 1 {
		return "", fmt.Errorf("ocrspace: error in processing or no parsed results")
	}

	return strings.Join(strings.Fields(result.ParsedResults[0].ParsedText), ""), nil

}
