package config

import (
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
	DatabaseURL          	 string
	ReboksUser           	 string
	ReboksPass           	 string
	TelegramBotToken     	 string
	TelegramChatID       	 string
	TelegramLinkedChatID 	 string
	OCREnabled           	 bool
	OCRAPIKey            	 string
	OCREngine            	 string // "svtrv2" (default) | "ocrspace"
	OCRSidecarAddr       	 string // host:port of the SVTRv2 sidecar
}

func LoadEnv() (Env, error) {
	_ = godotenv.Load() // optional in the case of ecs/cloud infra; ignore "no such file"

	var err error
	e := Env{
		BookingWindowDays:        parseInt(os.Getenv("BOOKING_WINDOW_DAYS")),
		FireTime:                 os.Getenv("FIRE_TIME"),
		CatchupDays:              parseInt(os.Getenv("CATCHUP_DAYS")),
		KeepaliveIntervalSeconds: parseInt(os.Getenv("KEEPALIVE_INTERVAL_SECONDS")),
	
		BookingGroupSID:          os.Getenv("BookingGroupSID"),
		Filter1ID:                os.Getenv("FILTER_1_ID"),
		Filter2ID:                os.Getenv("FILTER_2_ID"),
		// DatabaseURL:              buildDatabaseURL(),
		ReboksUser:               os.Getenv("REBOOKS_USER"),
		ReboksPass:               os.Getenv("REBOOKS_PASS"),
		TelegramBotToken:         os.Getenv("TELEGRAM_BOT_TOKEN"),
		TelegramChatID:           os.Getenv("TELEGRAM_CHAT_ID"),
		TelegramLinkedChatID:     os.Getenv("TELEGRAM_LINKED_CHAT_ID"),

		// OCREnabled:                parseBool(os.Getenv("OCR_ENABLED")),
		// OCRAPIKey:                 os.Getenv("OCR_API_KEY"),
		// OCREngine:                 orDefault(os.Getenv("OCR_ENGINE"), "svtrv2"),
		// OCRSidecarAddr:            os.Getenv("OCR_SIDECAR_ADDR"),

	}

	dsn, err := buildDatabaseURL()
	if err != nil {
		return e, err
	}
	e.DatabaseURL = dsn

	return e, nil
}


func parseInt(s string) int {
	i, err := strconv.Atoi(s)
	if err != nil {
		return 0
	}
	return i
}
