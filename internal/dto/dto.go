package dto

import "github.com/lib/pq"

type Event struct {
	Title     string `json:"title"`
	StartTime string `json:"start_time"`
	URL       string `json:"url"`
	Link      string `json:"message_link"`
}

type EventWithUsersDTO struct {
	Event   Event         `json:"event"`
	UserIDs pq.Int64Array `json:"user_ids"`
}
