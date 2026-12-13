package ocr

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

const (
	sidecarTimeout = 2 * time.Second
	recognizePath  = "/recognize"
)

type Sidecar struct {
	addr       string
	httpClient *http.Client
}

type sidecarResponse struct {
	Text  string  `json:"text"`
	Score float64 `json:"score"`
}

func NewSidecar(addr string) *Sidecar {
	return &Sidecar{
		addr: addr,
		httpClient: &http.Client{
			Timeout: sidecarTimeout,
		},
	}
}

func (s *Sidecar) Solve(ctx context.Context, img []byte) (string, error) {

	recogniseURL := "http://" + s.addr + recognizePath
	req, err := http.NewRequestWithContext(ctx, "POST", recogniseURL, bytes.NewReader(img))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/octet-stream")
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var result sidecarResponse
	err = json.NewDecoder(resp.Body).Decode(&result)
	if err != nil {
		return "", fmt.Errorf("failed to decode response: %w", err)
	}

	return result.Text, nil
}
