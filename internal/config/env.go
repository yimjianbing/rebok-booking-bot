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
	GroupFilter1ID           string
	GroupFilter2ID           string
	DatabaseURL              string
	ReboksUsername           string
	ReboksPassword           string
	TelegramBotToken         string
	TelegramChatID           string
	TelegramLinkedChatID     string
	ChromiumPath             string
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
		GroupFilter1ID:  os.Getenv("GROUP_FILTER_1_ID"),
		GroupFilter2ID:  os.Getenv("GROUP_FILTER_2_ID"),
		// DatabaseURL:              buildDatabaseURL(),
		ReboksUsername:       os.Getenv("REBOKS_USERNAME"),
		ReboksPassword:       os.Getenv("REBOKS_PASSWORD"),
		TelegramBotToken:     os.Getenv("TELEGRAM_BOT_TOKEN"),
		TelegramChatID:       os.Getenv("TELEGRAM_CHAT_ID"),
		TelegramLinkedChatID: os.Getenv("TELEGRAM_LINKED_CHAT_ID"),
		ChromiumPath:         os.Getenv("CHROMIUM_PATH"),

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

	e.BookingWindowDays, err = parseInt("BOOKING_WINDOW_DAYS")
	if err != nil {
		return e, err
	}

	e.CatchupDays, err = parseInt("CATCHUP_DAYS")
	if err != nil {
		return e, err
	}

	e.KeepaliveIntervalSeconds, err = parseInt("KEEPALIVE_INTERVAL_SECONDS")
	if err != nil {
		return e, err
	}

	if e.ReboksUsername == "" || e.ReboksPassword == "" {
		return e, fmt.Errorf("REBOKS_USERNAME and REBOKS_PASSWORD are required")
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
