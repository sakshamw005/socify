package model

type Event struct {
	EventID   string `json:"event_id"`
	EventTime string `json:"event_time"`
	Raw       string `json:"raw"`
}
