package environmentaccess

import (
	"github.com/tacenva/tacvars-core/entity"
	"github.com/tacenva/tacvars-core/internal/groupaccess"
	"gorm.io/gorm"
)

type Service = groupaccess.Service[
	entity.EnvironmentAccess,
	entity.Environment,
]

func NewService(
	db *gorm.DB,
	callbacks groupaccess.GroupCallbacks,
) *Service {
	return groupaccess.NewService(
		db,
		groupaccess.Config[
			entity.EnvironmentAccess,
			entity.Environment,
		]{
			AccessModel:      entity.EnvironmentAccess{},
			ResourceModel:    entity.Environment{},
			OwnerField:       "EnvironmentID",
			OwnerColumn:      "environment_id",
			OwnerLabel:       "environment",
			GroupField:       "AccessGroupID",
			GroupColumn:      "access_group_id",
			ResourceIDField:  "ID",
			ResourceIDColumn: "id",
		},
		callbacks,
	)
}
