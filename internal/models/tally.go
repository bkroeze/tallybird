package models

import "time"

type Tally struct {
	ID         int64     `json:"id"`
	CreateDate time.Time `json:"createdate"`
	EventDate  time.Time `json:"eventdate"`
	Change     int       `json:"change"`
	JSONData   *string   `json:"jsondata,omitempty"`
	Topic      string    `json:"topic"`
}

type AddRequest struct {
	Topic     string  `json:"topic"`
	Value     int     `json:"value"`
	EventDate *string `json:"eventdate,omitempty"`
	JSON      *string `json:"json,omitempty"`
}

type ListRequest struct {
	Topic     *string `json:"topic,omitempty"`
	StartDate *string `json:"startdate,omitempty"`
	EndDate   *string `json:"enddate,omitempty"`
	LastDays  *int    `json:"lastdays,omitempty"`
	LastHours *int    `json:"lasthours,omitempty"`
}

type ShowRequest struct {
	IDs []int64 `json:"ids"`
}

type ViewRequest struct {
	Topic     string  `json:"topic"`
	StartDate *string `json:"startdate,omitempty"`
	EndDate   *string `json:"enddate,omitempty"`
	LastDays  *int    `json:"lastdays,omitempty"`
	LastHours *int    `json:"lasthours,omitempty"`
}

type ViewResponse struct {
	Topic string `json:"topic"`
	Total int    `json:"total"`
}
