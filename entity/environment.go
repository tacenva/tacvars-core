package entity

import (
	"time"

	"github.com/oklog/ulid/v2"
	"gorm.io/gorm"
)

type Environment struct {
	ID        string    `json:"id,omitempty" gorm:"type:varchar(26);primaryKey"`
	ServiceID string    `json:"service_id,omitempty" gorm:"type:varchar(26);not null;index"`
	Name      string    `json:"name,omitempty" gorm:"type:varchar(255);not null"`
	UpdatedAt time.Time `json:"updated_at,omitempty"`

	WrappedKey string   `json:"wrapped_key,omitempty" gorm:"-"`
	GroupIDs   []string `json:"group_ids" gorm:"serializer:json;type:text;not null"`

	Service Service `json:"service,omitempty" gorm:"foreignKey:ServiceID;references:ID;constraint:OnDelete:CASCADE,OnUpdate:CASCADE"`
}

func (p *Environment) BeforeCreate(tx *gorm.DB) error {
	if p.ID == "" {
		p.ID = ulid.Make().String()
	}

	return nil
}
