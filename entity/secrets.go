package entity

import (
	"time"
)

type EnvironmentKey struct {
	ID        string    `json:"id,omitempty"`
	ServiceID string    `json:"service_id,omitempty"`
	Name      string    `json:"name,omitempty"`
	Order     int       `json:"order"`
	CreatedAt time.Time `json:"created_at,omitempty"`
	UpdatedAt time.Time `json:"updated_at,omitempty"`
}

func (e *EnvironmentKey) GetID() string {
	return e.ID
}

func (e *EnvironmentKey) SetID(id string) {
	e.ID = id
}

type EnvironmentValue struct {
	ID            string        `json:"id,omitempty"` // EnvironmentKeyID
	Value         string        `json:"value,omitempty"`
	RenewalPeriod time.Duration `json:"renewal_period,omitempty"`
	LastRenewedAt time.Time     `json:"last_renewed_at,omitempty"`
	CreatedAt     time.Time     `json:"created_at,omitempty"`
	UpdatedAt     time.Time     `json:"updated_at,omitempty"`
}

func (e *EnvironmentValue) GetID() string {
	return e.ID
}

func (e *EnvironmentValue) SetID(id string) {
	e.ID = id
}
