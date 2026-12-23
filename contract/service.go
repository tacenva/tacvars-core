package contract

import (
	tacenvacontract "github.com/tacenva/tacenva-core/contract"
	tacenvaentity "github.com/tacenva/tacenva-core/entity"
	"github.com/tacenva/tacvars-core/entity"
)

type ServiceID = string
type EnvironmentID = string

type ServiceChangeData struct {
	Service           entity.Service         `json:"service,omitempty"`
	ServiceAccessList []entity.ServiceAccess `json:"service_accesses,omitempty"`
}

type PendingServiceChange struct {
	SyncChanges           []tacenvaentity.SyncChange      `json:"sync_changes"`
	ServiceChangeDataList map[ServiceID]ServiceChangeData `json:"service_change_data_list,omitempty"`

	Metadata tacenvacontract.ChangeMetadata `json:"var,omitempty"`
}

type ServiceRecordChange struct {
	SyncChanges      []tacenvaentity.SyncChange `json:"sync_changes"`
	EncryptedRecords map[string][]byte          `json:"encrypted_records,omitempty"`
}

type EnvironmentServiceChangeMetadata struct {
	Var    tacenvacontract.ChangeMetadata                   `json:"var,omitempty"`
	Secret map[EnvironmentID]tacenvacontract.ChangeMetadata `json:"secret,omitempty"`
}

type PendingEnvironmentServiceChange struct {
	Var    ServiceRecordChange                   `json:"var,omitempty"`
	Secret map[EnvironmentID]ServiceRecordChange `json:"secret,omitempty"`

	Metadata *EnvironmentServiceChangeMetadata `json:"metadata,omitempty"`
}
