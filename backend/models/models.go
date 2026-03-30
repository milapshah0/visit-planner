package models

import "time"

type Holiday struct {
	ID   int       `json:"id"`
	Date time.Time `json:"date"`
	Name string    `json:"name"`
	Type string    `json:"type"`
}

type ExecutiveVisit struct {
	ID          int       `json:"id"`
	StartDate   time.Time `json:"start_date"`
	EndDate     time.Time `json:"end_date"`
	Description string    `json:"description"`
}

type Trip struct {
	ID        int       `json:"id"`
	StartDate time.Time `json:"start_date"`
	EndDate   time.Time `json:"end_date"`
	Location  string    `json:"location"` // 'Nashik' or 'Bengaluru'
	Status    string    `json:"status"`
}

type ChatRequest struct {
	Message string `json:"message"`
}

type ChatResponse struct {
	Reply     string `json:"reply"`
	TripsMade []Trip `json:"trips_made,omitempty"`
}
