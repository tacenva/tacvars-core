package entity

import (
	"time"

	"github.com/oklog/ulid/v2"
	"gorm.io/gorm"
)

type EnvironmentAccess struct {
	ID                    string `json:"id" gorm:"type:varchar(26);primaryKey"`
	EnvironmentID         string `json:"environment_id,omitempty" gorm:"type:varchar(26);not null;uniqueIndex:idx_environment_permission"`
	AccessGroupID         string `json:"access_group_id,omitempty" gorm:"type:varchar(26);not null;uniqueIndex:idx_environment_permission"`
	WrappedEnvironmentKey string `json:"wrapped_environment_key,omitempty" gorm:"type:text;not null"`

	CreatedAt time.Time `json:"created_at,omitempty"`
	UpdatedAt time.Time `json:"updated_at,omitempty"`

	Environment Environment `json:"environment,omitempty" gorm:"foreignKey:EnvironmentID;references:ID;constraint:OnDelete:CASCADE,OnUpdate:CASCADE"`
}

func (p *EnvironmentAccess) BeforeCreate(tx *gorm.DB) error {
	if p.ID == "" {
		p.ID = ulid.Make().String()
	}

	return nil
}
