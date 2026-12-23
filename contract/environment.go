package contract

import (
	tacenvacontract "github.com/tacenva/tacenva-core/contract"
	tacenvaentity "github.com/tacenva/tacenva-core/entity"
	"github.com/tacenva/tacvars-core/entity"
)

// type EnvironmentID = string

type EnvironmentChangeData struct {
	Environment           entity.Environment         `json:"environment,omitempty"`
	EnvironmentAccessList []entity.EnvironmentAccess `json:"environment_accesses,omitempty"`

	Metadata tacenvacontract.ChangeMetadata `json:"var,omitempty"`
}

type PendingEnvironmentChange struct {
	SyncChanges               []tacenvaentity.SyncChange              `json:"sync_changes"`
	EnvironmentChangeDataList map[EnvironmentID]EnvironmentChangeData `json:"environment_change_data_list,omitempty"`

	Metadata tacenvacontract.ChangeMetadata `json:"var,omitempty"`
}
