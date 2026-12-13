package notification

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	telegramAPI        = "https://api.telegram.org"
	timeOutDuration    = 30 * time.Second
	awaitReplyTimeout  = 2 * time.Minute
	pollTimeoutSeconds = 20
	methodGetUpdates   = "getUpdates"
	methodSendMessage  = "sendMessage"
	methodSendPhoto    = "sendPhoto"
)

type Telegram struct {
	token      string
	chatID     string
	httpClient *http.Client
	offset     int64 //purely for the polling of messages
}

type getUpdatesResponse struct {
	OK     bool             `json:"ok"`
	Result []telegramUpdate `json:"result"`
}

type telegramUpdate struct {
	UpdateID int64            `json:"update_id"`
	Message  *telegramMessage `json:"message"` // nil when the update isn't a message
}

type telegramMessage struct {
	Text string       `json:"text"`
	Chat telegramChat `json:"chat"`
}

type telegramChat struct {
	ID int64 `json:"id"`
}

func NewTelegram(token string, chatID string) *Telegram {
	return &Telegram{
		token:      token,
		chatID:     chatID,
		httpClient: &http.Client{Timeout: timeOutDuration},
	}
}

func (t *Telegram) constructApiURL(method string) string {
	return telegramAPI + "/bot" + t.token + "/" + method
}

// POST /sendMessage
// form fields: chat_id, text
// SendMessage sends a text message to the chat
func (t *Telegram) SendMessage(text string) error {

	sendMessageAPIURL := t.constructApiURL(methodSendMessage)
	payload := url.Values{
		"chat_id": {t.chatID},
		"text":    {text},
	}

	resp, err := t.httpClient.PostForm(sendMessageAPIURL, payload)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("telegram sendMessage: status %d: %s", resp.StatusCode, string(body))
	}

	return nil

}

// POST /sendPhoto
// multipart: chat_id, caption, photo (file captcha.jpg)
// SendPhoto sends a picture with a caption to the chat
func (t *Telegram) SendPhoto(img []byte, caption string) error {
	var buffer bytes.Buffer
	writer := multipart.NewWriter(&buffer)

	writer.WriteField("chat_id", t.chatID)
	writer.WriteField("caption", caption)

	part, err := writer.CreateFormFile("photo", "captcha.jpg")
	if err != nil {
		return fmt.Errorf("create form file: %w", err)
	}
	part.Write(img)
	writer.Close()

	sendPhotoAPIURL := t.constructApiURL(methodSendPhoto)
	resp, err := t.httpClient.Post(sendPhotoAPIURL, writer.FormDataContentType(), &buffer)
	if err != nil {
		return fmt.Errorf("send photo: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("telegram sendPhoto: status %d", resp.StatusCode)
	}

	return nil
}

// GET /getUpdates
// query params: timeout, offset
// skipOldUpdates moves the offset past messages sent before now
func (t *Telegram) skipOldUpdates() error {
	query := url.Values{}
	query.Set("timeout", "0")
	query.Set("offset", "-1")
	getUpdatesURL := t.constructApiURL(methodGetUpdates) + "?" + query.Encode()

	resp, err := t.httpClient.Get(getUpdatesURL)
	if err != nil {
		return fmt.Errorf("get updates: %w", err)
	}
	defer resp.Body.Close()

	var rawResponse getUpdatesResponse
	err = json.NewDecoder(resp.Body).Decode(&rawResponse)
	if err != nil {
		return fmt.Errorf("decode response: %w", err)
	}

	if !rawResponse.OK {
		return fmt.Errorf("telegram getUpdates: response not OK")
	}

	for _, update := range rawResponse.Result {
		t.offset = update.UpdateID + 1
	}

	return nil
}

// GET /getUpdates
// query params: timeout, offset
// AwaitReply long-polls for the next text reply from the chat
func (t *Telegram) AwaitReply(ctx context.Context) (string, error) {

	ctx, cancel := context.WithTimeout(ctx, awaitReplyTimeout)
	defer cancel()

	for {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}

		query := url.Values{}
		query.Set("timeout", strconv.Itoa(pollTimeoutSeconds))
		query.Set("offset", strconv.FormatInt(t.offset, 10))
		getUpdatesURL := t.constructApiURL(methodGetUpdates) + "?" + query.Encode()

		req, err := http.NewRequestWithContext(ctx, "GET", getUpdatesURL, nil)
		if err != nil {
			return "", fmt.Errorf("create request: %w", err)
		}

		resp, err := t.httpClient.Do(req)
		if err != nil {
			return "", fmt.Errorf("get updates: %w", err)
		}

		var rawResponse getUpdatesResponse
		err = json.NewDecoder(resp.Body).Decode(&rawResponse)
		resp.Body.Close()

		if err != nil {
			return "", fmt.Errorf("decode response: %w", err)
		}

		if !rawResponse.OK {
			return "", fmt.Errorf("telegram getUpdates: response not OK")
		}

		for _, update := range rawResponse.Result {
			t.offset = update.UpdateID + 1

			if update.Message == nil {
				continue
			}

			if update.Message.Text == "" {
				continue
			}

			if strconv.FormatInt(update.Message.Chat.ID, 10) != t.chatID {
				//person replying is not the same as the one we sent the message to, so ignore it
				continue
			}

			//else we have found the message fro m the right person
			return strings.TrimSpace(update.Message.Text), nil
		}

	}

}

// Solve sends the captcha photo and returns the code the user replies with
// calls skipOldUpdates, SendPhoto, AwaitReply, SendMessage
func (t *Telegram) Solve(ctx context.Context, img []byte) (string, error) {

	//refresh the offset
	err := t.skipOldUpdates()
	if err != nil {
		return "", fmt.Errorf("skip old updates: %w", err)
	}

	err = t.SendPhoto(img, "REBOKS captcha, reply with the code")

	if err != nil {
		return "", fmt.Errorf("send photo: %w", err)
	}

	reply, err := t.AwaitReply(ctx)
	if err != nil {
		return "", fmt.Errorf("await reply: %w", err)
	}

	err = t.SendMessage("got the following code: " + reply)
	if err != nil {
		return "", fmt.Errorf("send confirmation message: %w", err)
	}

	return reply, nil
}
