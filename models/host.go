package models

import (
	"time"

	"go.laravel.com/model"
)

type HostStatus string

const (
	HostStatusOnline      HostStatus = "online"
	HostStatusOffline     HostStatus = "offline"
	HostStatusMaintenance HostStatus = "maintenance"
)

type HostEnvironment string

const (
	HostEnvironmentProd    HostEnvironment = "prod"
	HostEnvironmentStaging HostEnvironment = "staging"
	HostEnvironmentDev     HostEnvironment = "dev"
)

// Host is a managed server. IP and OS carry explicit db tags because column
// name inference would otherwise turn them into i_p and o_s.
type Host struct {
	model.Model

	ID           int64           `json:"id"`
	Hostname     string          `json:"hostname"`
	IP           string          `json:"ip" db:"ip"`
	Status       HostStatus      `json:"status"`
	Environment  HostEnvironment `json:"environment"`
	OS           *string         `json:"os" db:"os"`
	Owner        *string         `json:"owner"`
	BusinessLine *string         `json:"business_line"`
	Notes        *string         `json:"notes"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`
}
