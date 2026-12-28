package environmentrecord

import (
	"github.com/oklog/ulid/v2"
	"github.com/tacenva/tacenva-core/entity"
	"github.com/tacenva/tacenva-core/genericerror"
	"github.com/tacenva/tacvars-core/contract"
	"github.com/tacenva/tacvars-core/environmentkey"
	"github.com/tacenva/tacvars-core/environmentvalue"
)

type RemoteService struct {
	environmentvalueService *environmentvalue.RemoteService
	environmentkeyService   *environmentkey.RemoteService
}

func NewRemoteService(
	environmentvalueService *environmentvalue.RemoteService,
	environmentkeyService *environmentkey.RemoteService,
) *RemoteService {
	return &RemoteService{
		environmentvalueService: environmentvalueService,
		environmentkeyService:   environmentkeyService,
	}
}

func (r *RemoteService) GetBlob(
	authorizer *entity.User,
	serviceDir string,
	serviceID string,
	filename string,
) ([]byte, error) {
	if filename == "environment_key" {
		return r.environmentkeyService.GetBlob(
			authorizer,
			serviceDir,
			serviceID,
			filename,
			authorizer.AccessUnit.SotID,
		)
	}

	if _, err := ulid.Parse(filename); err == nil {
		return r.environmentvalueService.GetBlob(
			authorizer,
			serviceDir,
			serviceID,
			filename,
			authorizer.AccessUnit.SotID,
		)
	}

	return nil, genericerror.ErrRequired("filename")
}

func (r *RemoteService) StoreBlob(
	authorizer *entity.User,
	serviceDir string,
	serviceID string,
	filename string,
	encryptedData []byte,
) error {
	if filename == "environment_key" {
		return r.environmentkeyService.StoreBlob(
			authorizer,
			serviceDir,
			serviceID,
			filename,
			encryptedData,
		)
	}

	if _, err := ulid.Parse(filename); err == nil {
		return r.environmentvalueService.StoreBlob(
			authorizer,
			serviceDir,
			serviceID,
			filename,
			encryptedData,
		)
	}

	return genericerror.ErrRequired("filename")
}

func (r *RemoteService) PopulateChangeCount(
	authorizer *entity.User,
	serviceID string,
	recordMetadata *contract.EnvironmentRecordChangeMetadata,
) error {
	// debug.LogJSON("recordMetadata before", recordMetadata)
	keyCount, err := r.environmentkeyService.GetChangeCount(
		authorizer.AccessUnit.SotID,
		serviceID,
		recordMetadata.Key.ChangeID,
	)
	if err != nil {
		return err
	}

	recordMetadata.Key.Count = keyCount

	for environmentId, valueMetadata := range recordMetadata.Values {
		if environmentId == environmentvalue.LocalEnvironmentValueFilename {
			continue
		}

		valueCount, err := r.environmentvalueService.GetChangeCount(
			authorizer.AccessUnit.SotID,
			serviceID,
			environmentId,
			valueMetadata.ChangeID,
		)
		if err != nil {
			return err
		}

		// debug.LogJSON("valueCount", valueCount)

		valueMetadata.Count = valueCount
		recordMetadata.Values[environmentId] = valueMetadata
	}

	// debug.LogJSON("recordMetadata after", recordMetadata)
	return nil
}

func (r *RemoteService) GetChangesAfter(
	authorizer *entity.User,
	serviceDir string,
	serviceID string,
	recordMetadata *contract.EnvironmentRecordChangeMetadata,
) (
	*contract.PendingEnvironmentRecordChange,
	error,
) {
	// debug.LogJSON("record metadata", recordMetadata)

	pending := &contract.PendingEnvironmentRecordChange{
		Values: make(
			map[contract.EnvironmentID]contract.EnvironmentRecordChange,
			len(recordMetadata.Values),
		),
		Metadata: recordMetadata,
	}

	keyChange, err := r.environmentkeyService.GetChangesAfter(
		authorizer.AccessUnit.SotID,
		serviceDir,
		serviceID,
		&recordMetadata.Key,
	)
	if err != nil {
		return nil, err
	}

	pending.Key = *keyChange

	for environmentId, valueMetadata := range recordMetadata.Values {
		if environmentId == environmentvalue.LocalEnvironmentValueFilename {
			continue
		}

		valueChange, err := r.environmentvalueService.GetChangesAfter(
			authorizer.AccessUnit.SotID,
			serviceDir,
			serviceID,
			environmentId,
			&valueMetadata,
		)
		if err != nil {
			return nil, err
		}

		pending.Values[environmentId] = *valueChange
	}

	return pending, nil
}

func (r *RemoteService) Sync(
	authorizer *entity.User,
	serviceDir string,
	serviceID string,
	recordChange *contract.PendingEnvironmentRecordChange,
) error {
	if err := r.environmentkeyService.SyncOnSot(
		authorizer,
		serviceDir,
		serviceID,
		&recordChange.Metadata.Key,
		&recordChange.Key,
	); err != nil {
		return err
	}

	for id, valueChange := range recordChange.Values {
		valueMetadata := recordChange.Metadata.Values[id]

		if err := r.environmentvalueService.SyncOnSot(
			authorizer,
			serviceDir,
			serviceID,
			id,
			&valueMetadata,
			&valueChange,
		); err != nil {
			return err
		}
	}

	return nil
}
