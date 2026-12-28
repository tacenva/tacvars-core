package environmentrecord

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/tacenva/database"
	"github.com/tacenva/tacenva-core/snapshot"
	"github.com/tacenva/tacenva-core/transactionmanager"
	"github.com/tacenva/tacvars-core/contract"
	"gorm.io/gorm"

	tacenvacontract "github.com/tacenva/tacenva-core/contract"
	tacenvaentity "github.com/tacenva/tacenva-core/entity"
)

var ErrOperationNil = errors.New("record operation is nil")

type Local[T Record] struct {
	config      Config
	repository  *Repository
	coordinator *snapshot.Coordinator
}

func NewLocalService[T Record](
	repository *Repository,
	coordinator *snapshot.Coordinator,
	config Config,
) (*Local[T], error) {
	if err := config.Validate(); err != nil {
		return nil, err
	}

	return &Local[T]{
		config:      config,
		repository:  repository,
		coordinator: coordinator,
	}, nil
}

func (s *Local[T]) Init(
	serviceDir,
	serviceID string,
	recordFilename string,
	unwrappedRecordKey string,
) error {
	recordFilename = strings.TrimSpace(recordFilename)
	if recordFilename == "" {
		return database.ErrNullID
	}

	environmentDir := filepath.Join(
		serviceDir,
		serviceID,
	)

	if err := os.MkdirAll(environmentDir, 0700); err != nil {
		return err
	}

	db := database.New(environmentDir)

	_, err := db.File(
		recordFilename,
		unwrappedRecordKey,
		database.FileModeOpenOrCreate,
	)

	return err
}

func (s *Local[T]) GetChangesAfter(
	sotID,
	serviceDir,
	serviceID string,
	recordFilename string,
	changeMetadata *tacenvacontract.ChangeMetadata,
	entityParts ...string,
) (*contract.EnvironmentRecordChange, error) {
	environmentDir := filepath.Join(
		serviceDir,
		serviceID,
	)
	return s.repository.GetChangesAfter(
		environmentDir,
		serviceID,
		recordFilename,
		sotID,
		changeMetadata,
		entityParts...,
	)
}

func (s *Local[T]) SyncOnSot(
	authorizer *tacenvaentity.User,
	serviceDir string,
	serviceID string,
	recordFilename string,
	changeMetadata *tacenvacontract.ChangeMetadata,
	replicaChanges *contract.EnvironmentRecordChange,
	entityParts ...string,
) error {
	s.coordinator.BeginWrite()
	defer s.coordinator.EndWrite()

	environmentDir := filepath.Join(
		serviceDir,
		serviceID,
	)

	return s.repository.SyncOnSot(
		authorizer,
		environmentDir,
		authorizer.AccessUnit.SotID,
		serviceID,
		recordFilename,
		changeMetadata,
		replicaChanges,
		entityParts...,
	)
}

func (s *Local[T]) SyncOnReplica(
	sotID,
	serviceDir,
	serviceID string,
	recordFilename string,
	changeBase *contract.EnvironmentRecordChange,
	changeComp *contract.EnvironmentRecordChange,
	entityParts ...string,
) error {
	s.coordinator.BeginWrite()
	defer s.coordinator.EndWrite()

	environmentDir := filepath.Join(
		serviceDir,
		serviceID,
	)

	return s.repository.SyncOnReplica(
		environmentDir,
		sotID,
		serviceID,
		recordFilename,
		changeBase,
		changeComp,
		entityParts...,
	)
}

func (s *Local[T]) GetChangeCount(
	sotID,
	serviceID string,
	startID string,
	entityParts ...string,
) (int64, error) {
	return s.repository.GetChangeCount(
		sotID,
		serviceID,
		startID,
		entityParts...,
	)
}

func (s *Local[T]) GetSyncLatestChangeId(
	sotID,
	serviceID string,
	entityParts ...string,
) (string, error) {
	return s.repository.GetSyncLatestChangeId(
		sotID,
		serviceID,
		entityParts...,
	)
}

func (s *Local[T]) SetSyncStateToBeLatest(
	sotID,
	serviceID string,
	entityParts ...string,
) error {
	s.coordinator.BeginWrite()
	defer s.coordinator.EndWrite()

	return s.repository.SetSyncStateToBeLatest(
		sotID,
		serviceID,
		entityParts...,
	)
}

func (s *Local[T]) StoreBlob(
	serviceDir,
	serviceID string,
	recordFilename string,
	data []byte,
) error {
	s.coordinator.BeginWrite()
	defer s.coordinator.EndWrite()

	environmentDir := filepath.Join(
		serviceDir,
		serviceID,
	)

	db := database.New(environmentDir)

	return db.Write(recordFilename, data)
}

type Record interface {
	GetID() string
	SetID(string)
}

type RecordOperation[T Record] struct {
	Operation      *tacenvaentity.SyncOperation
	Object         T
	encryptedBytes []byte
}

type RecordOperations[T Record] []*RecordOperation[T]

func (s *Local[T]) Save(
	sotID,
	serviceDir,
	serviceID string,
	recordFilename string,
	unwrappedRecordKey string,
	recordOperations *RecordOperations[T],
	lastChangeID *string,
	changeBy string,
	entityParts ...string,
) error {
	s.coordinator.BeginWrite()
	defer s.coordinator.EndWrite()

	environmentDir := filepath.Join(
		serviceDir,
		serviceID,
	)

	db := database.New(environmentDir)

	recordFile, err := db.File(
		recordFilename,
		unwrappedRecordKey,
		database.FileModeOpen,
	)

	if err != nil {
		return err
	}

	for _, recordOperation := range *recordOperations {
		if recordOperation.Operation == nil || *recordOperation.Operation == tacenvaentity.OperationDelete {
			continue
		}

		encryptedBytes, err := recordFile.SimulateEncryption(recordOperation.Object)
		if err != nil {
			return err
		}

		recordOperation.encryptedBytes = []byte(encryptedBytes)
	}

	recordRawFile, err := db.NewRawFile(recordFilename)
	if err != nil {
		return err
	}

	return transactionmanager.Transaction(
		s.repository.db,
		recordRawFile,
		func(gormTx *gorm.DB, fileTx *database.DatabaseFile) error {
			for _, recordOperation := range *recordOperations {
				if recordOperation.Operation == nil {
					continue
				}

				objectID := recordOperation.Object.GetID()
				var syncOperation tacenvaentity.SyncOperation

				switch *recordOperation.Operation {
				case tacenvaentity.OperationCreate:
					if err := fileTx.InsertRaw(&objectID, recordOperation.encryptedBytes); err != nil {
						return err
					}

					syncOperation = tacenvaentity.OperationCreate
					recordOperation.Object.SetID(objectID)

				case tacenvaentity.OperationUpdate:
					if err := fileTx.UpdateRaw(
						objectID,
						recordOperation.encryptedBytes,
					); err != nil {
						return err
					}

					syncOperation = tacenvaentity.OperationUpdate

				case tacenvaentity.OperationDelete:
					if err := fileTx.DeleteRaw(objectID); err != nil {
						return err
					}

					syncOperation = tacenvaentity.OperationDelete

				default:
					continue
				}

				if err := s.repository.RecordChange(
					gormTx,
					lastChangeID,
					s.config.GetEntityName(serviceID, entityParts...),
					objectID,
					syncOperation,
					sotID,
					changeBy,
				); err != nil {
					return err
				}
			}

			return nil
		},
	)
}

func (s *Local[T]) List(
	serviceDir,
	serviceID string,
	recordFilename string,
	unwrappedRecordKey string,
) (map[string]T, error) {
	environmentDir := filepath.Join(
		serviceDir,
		serviceID,
	)

	// debug.LogJSON("environment dir", environmentDir)
	// debug.LogJSON("record filename", recordFilename)

	db := database.New(environmentDir)

	recordFile, err := db.File(
		recordFilename,
		unwrappedRecordKey,
		database.FileModeOpen,
	)
	if err != nil {
		return nil, err
	}

	var records []T
	err = recordFile.FindAll(&records).Order("ID ASC").Error
	if err != nil {
		return nil, err
	}

	result := make(map[string]T, len(records))

	for _, record := range records {
		result[record.GetID()] = record
	}

	return result, nil
}

func (s *Local[T]) Destroy(
	serviceDir,
	serviceID string,
	recordFilename string,
) error {
	environmentDir := filepath.Join(
		serviceDir,
		serviceID,
	)

	return s.repository.Destroy(
		environmentDir,
		recordFilename,
	)
}
