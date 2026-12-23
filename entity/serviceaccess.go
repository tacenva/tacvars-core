package entity

import (
	"time"

	"github.com/oklog/ulid/v2"
	"gorm.io/gorm"
)

type ServiceAccess struct {
	ID                string `json:"id" gorm:"type:varchar(26);primaryKey"`
	ServiceID         string `json:"service_id,omitempty" gorm:"type:varchar(26);not null;uniqueIndex:idx_service_permission"`
	AccessGroupID     string `json:"access_group_id,omitempty" gorm:"type:varchar(26);not null;uniqueIndex:idx_service_permission"`
	WrappedServiceKey string `json:"wrapped_service_key,omitempty" gorm:"type:text;not null"`

	CreatedAt time.Time `json:"created_at,omitempty"`
	UpdatedAt time.Time `json:"updated_at,omitempty"`

	Service Service `json:"service,omitempty" gorm:"foreignKey:ServiceID;references:ID;constraint:OnDelete:CASCADE,OnUpdate:CASCADE"`
}

func (p *ServiceAccess) BeforeCreate(tx *gorm.DB) error {
	if p.ID == "" {
		p.ID = ulid.Make().String()
	}

	return nil
}
