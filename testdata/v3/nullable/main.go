package main

import (
	"net/http"
	"time"
)

//	@title		Swagger Example API
//	@version	1.0

type Status string

const (
	StatusOpen   Status = "open"
	StatusClosed Status = "closed"
)

type Owner struct {
	Name string `json:"name"`
}

type Profile struct {
	Plain     string     `json:"plain"`
	TimeZone  *string    `json:"timeZone" nullable:"true" example:"Europe/Paris"`
	HourCycle *string    `json:"hourCycle" nullable:"true" enums:"h12,h23"`
	DeletedAt *time.Time `json:"deletedAt" nullable:"true" format:"date-time"`
	Tags      []string   `json:"tags" nullable:"true"`
	Owner     *Owner     `json:"owner" nullable:"true"`
	// The previous owner, if any.
	Previous *Owner  `json:"previous" nullable:"true"`
	Status   *Status `json:"status" nullable:"true"`
	Legacy   int     `json:"legacy" deprecated:"true"`
	OldOwner *Owner  `json:"oldOwner" deprecated:"true"`
	Gone     *string `json:"gone" deprecated:"true" nullable:"true"`
}

// Handle returns a profile.
//
//	@Router		/profile [GET]
//	@Produce	json
//	@Success	200	{object}	Profile	"Success"
func Handle(w http.ResponseWriter, r *http.Request) {}
