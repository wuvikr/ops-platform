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

// Host 表示一台纳管服务器。IP 和 OS 显式声明了 db tag，否则列名推断会把它们
// 变成 i_p 和 o_s。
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
