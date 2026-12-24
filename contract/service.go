package contract

import (
	tacenvacontract "github.com/tacenva/tacenva-core/contract"
	tacenvaentity "github.com/tacenva/tacenva-core/entity"
	"github.com/tacenva/tacvars-core/entity"
)

type ServiceChangeData struct {
	Service           entity.Service         `json:"service,omitempty"`
	ServiceAccessList []entity.ServiceAccess `json:"service_accesses,omitempty"`
}

type PendingServiceChange struct {
	SyncChanges           []tacenvaentity.SyncChange      `json:"sync_changes"`
	ServiceChangeDataList map[ServiceID]ServiceChangeData `json:"service_change_data_list,omitempty"`

	Metadata tacenvacontract.ChangeMetadata `json:"metadata,omitempty"`
}
