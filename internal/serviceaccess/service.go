package serviceaccess

import (
	"github.com/tacenva/tacvars-core/entity"
	"github.com/tacenva/tacvars-core/internal/groupaccess"
	"gorm.io/gorm"
)

type Service struct {
	*groupaccess.Service[
		entity.ServiceAccess,
		entity.Service,
	]
}

func NewService(
	db *gorm.DB,
	callbacks groupaccess.GroupCallbacks,
) *Service {
	return &Service{
		Service: groupaccess.NewService(
			db,
			groupaccess.Config[
				entity.ServiceAccess,
				entity.Service,
			]{
				AccessModel:      entity.ServiceAccess{},
				ResourceModel:    entity.Service{},
				OwnerField:       "ServiceID",
				OwnerColumn:      "service_id",
				OwnerLabel:       "service",
				GroupField:       "AccessGroupID",
				GroupColumn:      "access_group_id",
				ResourceIDField:  "ID",
				ResourceIDColumn: "id",
			},
			callbacks,
		),
	}
}
