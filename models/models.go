package models

import (
	"log"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
)

type ServerCfg struct {
	Timeout     time.Duration `yaml:"timeout" env:"TIMEOUT" env-default:"10s"`
	Host        string        `yaml:"host" env:"Host" env-default:":8080"`
	DatabaseURL string        `yaml:"database_url" env:"DATABASE_URL"`
}

func MustLoad(path string) *ServerCfg {
	conf := &ServerCfg{}
	if err := cleanenv.ReadConfig(path, conf); err != nil {
		log.Fatal("Can't read the common config")
		return nil
	}
	return conf
}

// Event represents a calendar event
type Event struct {
	ID     int       `json:"id"`
	UserID int       `json:"user_id"`
	Date   time.Time `json:"date"`
	Text   string    `json:"text"`
	Title  string    `json:"title"`
}

// CreateEventRequest represents the request body for creating a new event
type CreateEventRequest struct {
	UserID int    `json:"user_id" form:"user_id"`
	Date   string `json:"date" form:"date"` // YYYY-MM-DD format
	Text   string `json:"text" form:"text"`
	Title  string `json:"title" form:"title"`
}

// UpdateEventRequest represents the request body for updating an existing event
type UpdateEventRequest struct {
	UserID int    `json:"user_id" form:"user_id"`
	Date   string `json:"date" form:"date"` // YYYY-MM-DD format
	Text   string `json:"text" form:"text"`
	Title  string `json:"title" form:"title"`
}

// DeleteEventRequest represents the request body for deleting an event
type DeleteEventRequest struct {
	ID     int    `json:"id" form:"id"`
	UserID int    `json:"user_id" form:"user_id"`
	Date   string `json:"date" form:"date"` // YYYY-MM-DD format (optional if ID provided)
}

// EventsForPeriodRequest represents the request parameters for getting events for a specific period
type EventsForPeriodRequest struct {
	UserID    int    `json:"user_id" form:"user_id"`
	StartDate string `json:"start_date" form:"start_date"`
	EndDate   string `json:"end_date" form:"end_date"`
}

// Response represents a standard API response
type Response struct {
	Result interface{} `json:"result,omitempty"`
	Error  string      `json:"error,omitempty"`
}

// EventResponse represents a response containing one or more events
type EventResponse struct {
	Events []Event `json:"events"`
}

type Notification struct {
	UserID int       `json:"user_id" form:"user_id"`
	Date   time.Time `json:"date" form:"date"`
	Text   string    `json:"text" form:"text"`
	Title  string    `json:"title" form:"title"`
}
