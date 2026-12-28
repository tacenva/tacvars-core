package environmentrecord

import (
	"errors"
	"fmt"

	"github.com/tacenva/tacenva-core/genericerror"
	"github.com/tacenva/tacvars-core/environmentkey"
	"github.com/tacenva/tacvars-core/environmentvalue"

	tacenvaentity "github.com/tacenva/tacenva-core/entity"
	tacvarscontract "github.com/tacenva/tacvars-core/contract"
	tacvarsentity "github.com/tacenva/tacvars-core/entity"
)

type LocalService struct {
	environmentvalueService *environmentvalue.LocalService
	environmentkeyService   *environmentkey.LocalService
}

func NewLocalService(
	environmentvalueService *environmentvalue.LocalService,
	environmentkeyService *environmentkey.LocalService,
) *LocalService {
	return &LocalService{
		environmentvalueService: environmentvalueService,
		environmentkeyService:   environmentkeyService,
	}
}

func (l *LocalService) KeyList(
	serviceDir,
	serviceID string,
	unwrappedKeyAccess string,
) (map[string]*tacvarsentity.EnvironmentKey, error) {
	return l.environmentkeyService.List(
		serviceDir,
		serviceID,
		unwrappedKeyAccess,
	)
}

func (l *LocalService) ValueList(
	serviceDir,
	serviceID string,
	environmentID string,
	unwrappedValueAccess string,
) (map[string]*tacvarsentity.EnvironmentValue, error) {
	return l.environmentvalueService.List(
		serviceDir,
		serviceID,
		environmentID,
		unwrappedValueAccess,
	)
}

func (l *LocalService) SaveOnSot(
	authorizedUser *tacenvaentity.User,
	sotID,
	serviceDir,
	serviceID string,
	records *[]EnvironmentRecord,
	environmentAccess EnvironmentAccess,
	changeBy string,
) error {
	if !authorizedUser.HasWriteAccess() {
		return ErrForbidden
	}

	return l.save(
		sotID,
		serviceDir,
		serviceID,
		records,
		environmentAccess,
		changeBy,
	)
}

func (l *LocalService) SaveOnReplica(
	sotID,
	serviceDir,
	serviceID string,
	records *[]EnvironmentRecord,
	environmentAccess EnvironmentAccess,
) error {
	return l.save(
		sotID,
		serviceDir,
		serviceID,
		records,
		environmentAccess,
		"local",
	)
}

func (l *LocalService) save(
	sotID,
	serviceDir,
	serviceID string,
	records *[]EnvironmentRecord,
	environmentAccess EnvironmentAccess,
	changeBy string,
) error {
	if err := genericerror.ValidateRequired(map[string]any{
		"sot ID":                 sotID,
		"service dir":            serviceDir,
		"service ID":             serviceID,
		"records":                records,
		"unwrapped key access":   environmentAccess.AccessKey.Service,
		"unwrapped value access": environmentAccess.AccessKey.Environments,
		"change by":              changeBy,
	}); err != nil {
		return err
	}

	environmentkeyRecords := make(
		environmentkey.KeyItems,
		0,
		len(*records),
	)

	environmentvalueRecords := make(
		map[EnvironmentID]environmentvalue.ValueItems,
	)

	for _, record := range *records {
		environmentkeyRecords = append(
			environmentkeyRecords,
			record.KeyItem,
		)
	}

	err := l.environmentkeyService.Save(
		sotID,
		serviceDir,
		serviceID,
		environmentAccess.AccessKey.Service,
		&environmentkeyRecords,
		environmentAccess.LastKeyChangeID,
		changeBy,
	)
	if err != nil {
		return err
	}

	for _, record := range *records {
		if record.ValueItems == nil {
			continue
		}

		for environmentID, valueRecord := range *record.ValueItems {
			valueRecord.Object.ID = record.KeyItem.Object.ID

			environmentvalueRecords[environmentID] = append(
				environmentvalueRecords[environmentID],
				&valueRecord,
			)
		}
	}

	var errs []error

	for environmentID, valueRecord := range environmentvalueRecords {
		unwrappedValueAccess, exist := environmentAccess.AccessKey.Environments[environmentID]
		if !exist {
			errs = append(errs, errors.New("value access doesnt exist"))
		}

		if err := l.environmentvalueService.Save(
			sotID,
			serviceDir,
			serviceID,
			environmentID,
			unwrappedValueAccess,
			&valueRecord,
			environmentAccess.LastValueChangeID[environmentID],
			changeBy,
			environmentID,
		); err != nil {
			errs = append(
				errs,
				fmt.Errorf(
					"save environment value %s: %w",
					environmentID,
					err,
				),
			)
		}
	}

	return errors.Join(errs...)
}

func (l *LocalService) GetSyncLatestChangeId(
	sotID,
	serviceID string,
	environmentIDs []string,
) (
	lastKeyChangeID string,
	lastValueChangeID map[EnvironmentID]string,
	err error,
) {
	var errs []error

	keyChangeID, err := l.environmentkeyService.GetSyncLatestChangeId(
		sotID,
		serviceID,
	)
	if err != nil {
		errs = append(errs, fmt.Errorf(
			"get environment key change ID: %w",
			err,
		))
	}

	valueChangeIDs := make(
		map[EnvironmentID]string,
		len(environmentIDs),
	)

	for _, environmentID := range environmentIDs {
		valueChangeID, err := l.environmentvalueService.GetSyncLatestChangeId(
			sotID,
			serviceID,
			string(environmentID),
		)
		if err != nil {
			errs = append(errs, fmt.Errorf(
				"get environment value change ID for %s: %w",
				environmentID,
				err,
			))
			continue
		}

		changeID := valueChangeID
		valueChangeIDs[environmentID] = changeID
	}

	if err := errors.Join(errs...); err != nil {
		return "", nil, err
	}

	// debug.LogJSON("key change id", keyChangeID)
	// debug.LogJSON("value change ids", valueChangeIDs)

	return keyChangeID, valueChangeIDs, nil
}

func (l *LocalService) GetChangeCount(
	sotID,
	serviceID string,
	environmentIDs []string,
	startKeyChangeID string,
	startValueChangeID map[EnvironmentID]string,
) (
	keyCount int64,
	valueCounts map[EnvironmentID]int64,
	err error,
) {
	keyCount, err = l.environmentkeyService.GetChangeCount(
		sotID,
		serviceID,
		startKeyChangeID,
	)
	if err != nil {
		return 0, nil, fmt.Errorf(
			"get environment key change count: %w",
			err,
		)
	}

	valueCounts = make(map[EnvironmentID]int64, len(environmentIDs))

	for _, environmentID := range environmentIDs {
		startChangeID, exist := startValueChangeID[environmentID]
		if !exist {
			return 0, nil, fmt.Errorf(
				"get environment value change count for %s: start change ID is missing",
				environmentID,
			)
		}

		count, err := l.environmentvalueService.GetChangeCount(
			sotID,
			serviceID,
			environmentID,
			startChangeID,
		)
		if err != nil {
			return 0, nil, fmt.Errorf(
				"get environment value change count for %s: %w",
				environmentID,
				err,
			)
		}

		valueCounts[environmentID] = count
	}

	// debug.LogJSON("key count id", keyCount)
	// debug.LogJSON("value count ids", valueCounts)

	return keyCount, valueCounts, nil
}

func (l *LocalService) GetChangesAfter(
	sotID,
	serviceDir,
	serviceID string,
	changeMetadata *tacvarscontract.EnvironmentRecordChangeMetadata,
) (*tacvarscontract.PendingEnvironmentRecordChange, error) {
	keyChanges, err := l.environmentkeyService.GetChangesAfter(
		sotID,
		serviceDir,
		serviceID,
		&changeMetadata.Key,
	)
	if err != nil {
		return nil, err
	}

	recordChange := tacvarscontract.PendingEnvironmentRecordChange{
		Key:      *keyChanges,
		Values:   make(map[tacvarscontract.EnvironmentID]tacvarscontract.EnvironmentRecordChange),
		Metadata: changeMetadata,
	}

	for environmentID, environmentChangeMetadata := range changeMetadata.Values {
		valueItem, err := l.environmentvalueService.GetChangesAfter(
			sotID,
			serviceDir,
			serviceID,
			environmentID,
			&environmentChangeMetadata,
		)
		if err != nil {
			return nil, err
		}

		recordChange.Values[environmentID] = *valueItem
	}

	return &recordChange, nil
}

func (l *LocalService) SyncRecordOnReplica(
	sotID,
	serviceDir,
	serviceID string,
	changeBase *tacvarscontract.PendingEnvironmentRecordChange,
	changeComp *tacvarscontract.PendingEnvironmentRecordChange,
) error {
	if err := l.environmentkeyService.SyncOnReplica(
		sotID,
		serviceDir,
		serviceID,
		&changeBase.Key,
		&changeComp.Key,
	); err != nil {
		return err
	}

	for environmentID, changeBaseValue := range changeBase.Values {
		changeCompValue := changeComp.Values[environmentID]
		if err := l.environmentvalueService.SyncOnReplica(
			sotID,
			serviceDir,
			serviceID,
			environmentID,
			&changeBaseValue,
			&changeCompValue,
		); err != nil {
			return err
		}
	}

	return nil
}

func (l *LocalService) SyncRecordOnSot(
	authorizedUser *tacenvaentity.User,
	sotID,
	serviceDir,
	serviceID string,
	replicaChanges *tacvarscontract.PendingEnvironmentRecordChange,
) error {
	if err := l.environmentkeyService.SyncOnSot(
		authorizedUser,
		serviceDir,
		serviceID,
		&replicaChanges.Metadata.Key,
		&replicaChanges.Key,
	); err != nil {
		return err
	}

	for environmentID, replicaChangeValue := range replicaChanges.Values {
		valueChangeMetadata := replicaChanges.Metadata.Values[environmentID]
		if err := l.environmentvalueService.SyncOnSot(
			authorizedUser,
			serviceDir,
			serviceID,
			environmentID,
			&valueChangeMetadata,
			&replicaChangeValue,
		); err != nil {
			return err
		}
	}

	return nil
}

func (l *LocalService) SetSyncStateToBeLatest(
	sotID,
	serviceID string,
	environmentIDs []string,
) error {
	if err := l.environmentkeyService.SetSyncStateToBeLatest(
		sotID,
		serviceID,
	); err != nil {
		return err
	}

	for _, environmentID := range environmentIDs {
		if err := l.environmentvalueService.SetSyncStateToBeLatest(
			sotID,
			serviceID,
			environmentID,
		); err != nil {
			return err
		}
	}

	return nil
}

func (l *LocalService) StoreKeyBlob(
	serviceDir,
	serviceID string,
	recordsBlob []byte,
) error {
	return l.environmentkeyService.StoreBlob(
		serviceDir,
		serviceID,
		recordsBlob,
	)
}

func (l *LocalService) StoreValueBlob(
	serviceDir,
	serviceID string,
	environmentID string,
	recordsBlob []byte,
) error {
	return l.environmentvalueService.StoreBlob(
		serviceDir,
		serviceID,
		environmentID,
		recordsBlob,
	)
}

func (l *LocalService) InitLocalEnvironment(
	serviceDir,
	serviceID string,
	masterKey string,
) error {
	return l.environmentvalueService.Init(
		serviceDir,
		serviceID,
		environmentvalue.LocalEnvironmentValueFilename,
		masterKey,
	)
}
