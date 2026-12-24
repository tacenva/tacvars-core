package contract

import (
	tacenvacontract "github.com/tacenva/tacenva-core/contract"
	tacenvaentity "github.com/tacenva/tacenva-core/entity"
)

type EnvironmentRecordChange struct {
	SyncChanges      []tacenvaentity.SyncChange `json:"sync_changes"`
	EncryptedRecords map[string][]byte          `json:"encrypted_records,omitempty"`
}

type EnvironmentRecordChangeMetadata struct {
	Key    tacenvacontract.ChangeMetadata                   `json:"key,omitempty"`
	Values map[EnvironmentID]tacenvacontract.ChangeMetadata `json:"values,omitempty"`
}

type PendingEnvironmentRecordChange struct {
	Key    EnvironmentRecordChange                   `json:"key,omitempty"`
	Values map[EnvironmentID]EnvironmentRecordChange `json:"values,omitempty"`

	Metadata *EnvironmentRecordChangeMetadata `json:"metadata,omitempty"`
}
