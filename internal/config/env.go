package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Env struct {
	BookingWindowDays        int
	FireTime                 string
	CatchupDays              int
	KeepaliveIntervalSeconds int
	BookingGroupSID          string
	Filter1ID                string
	Filter2ID                string
	DatabaseURL              string
	ReboksUser               string
	ReboksPass               string
	TelegramBotToken         string
	TelegramChatID           string
	TelegramLinkedChatID     string
	// OCREnabled           	 bool
	// OCRAPIKey            	 string
	// OCREngine            	 string // "svtrv2" (default) | "ocrspace"
	// OCRSidecarAddr       	 string // host:port of the SVTRv2 sidecar
}

func LoadEnv() (Env, error) {
	_ = godotenv.Load() // optional in the case of ecs/cloud infra; ignore "no such file"

	e := Env{
		FireTime:        os.Getenv("FIRE_TIME"),
		BookingGroupSID: os.Getenv("BOOKING_GROUP_SID"),
		Filter1ID:       os.Getenv("FILTER_1_ID"),
		Filter2ID:       os.Getenv("FILTER_2_ID"),
		// DatabaseURL:              buildDatabaseURL(),
		ReboksUser:           os.Getenv("REBOKS_USER"),
		ReboksPass:           os.Getenv("REBOKS_PASS"),
		TelegramBotToken:     os.Getenv("TELEGRAM_BOT_TOKEN"),
		TelegramChatID:       os.Getenv("TELEGRAM_CHAT_ID"),
		TelegramLinkedChatID: os.Getenv("TELEGRAM_LINKED_CHAT_ID"),

		// OCREnabled:                parseBool(os.Getenv("OCR_ENABLED")),
		// OCRAPIKey:                 os.Getenv("OCR_API_KEY"),
		// OCREngine:                 orDefault(os.Getenv("OCR_ENGINE"), "svtrv2"),
		// OCRSidecarAddr:            os.Getenv("OCR_SIDECAR_ADDR"),

	}
	var err error

	e.DatabaseURL, err = buildDatabaseURL()
	if err != nil {
		return e, err
	}

	e.BookingWindowDays, err = parseInt(os.Getenv("BOOKING_WINDOW_DAYS"))
	if err != nil {
		return e, err
	}

	e.CatchupDays, err = parseInt(os.Getenv("CATCHUP_DAYS"))
	if err != nil {
		return e, err
	}

	e.KeepaliveIntervalSeconds, err = parseInt(os.Getenv("KEEPALIVE_INTERVAL_SECONDS"))
	if err != nil {
		return e, err
	}

	if e.ReboksUser == "" || e.ReboksPass == "" {
		return e, fmt.Errorf("NUS_USERNAME and NUS_PASSWORD are required")
	}

	if e.FireTime == "" {
		return e, fmt.Errorf("FIRE_TIME is required")
	}

	return e, nil
}

func parseInt(name string) (int, error) {
	s := os.Getenv(name)
	i, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", name, err)
	}
	return i, nil
}


