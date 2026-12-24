package environmentrecord

import (
	"errors"
	"strings"

	"github.com/tacenva/database"
	"github.com/tacenva/tacenva-core/snapshot"
	"github.com/tacenva/tacenva-core/sync"
	"github.com/tacenva/tacenva-core/transactionmanager"
	"github.com/tacenva/tacvars-core/contract"
	"gorm.io/gorm"

	tacenvacontract "github.com/tacenva/tacenva-core/contract"
	tacenvaentity "github.com/tacenva/tacenva-core/entity"
)

var ErrOperationNil = errors.New("record operation is nil")

type Local[T Record] struct {
	config      Config
	syncService *sync.Service
	repository  *Repository
	coordinator *snapshot.Coordinator

	currentEnvironmentDir string
	serviceID             string
	recordFilename        string
	recordRawFile         *database.DatabaseFile
	recordFile            *database.DatabaseFile
	entityName            string
	sotID                 string

	RecordFileExist bool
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
		config:          config,
		repository:      repository,
		syncService:     repository.syncService,
		coordinator:     coordinator,
		RecordFileExist: false,
	}, nil
}

func (s *Local[T]) OpenRecordDbFile(
	environmentDir string,
	recordFilename string,
	unwrappedRecordKey string,
) error {
	db := database.New(environmentDir)

	rawFile, err := db.NewRawFile(recordFilename)
	if err != nil {
		s.RecordFileExist = false
		return err
	}

	recordFile, err := db.File(
		recordFilename,
		unwrappedRecordKey,
		database.FileModeOpen,
	)
	if err != nil {
		s.RecordFileExist = false
		return err
	}

	s.recordRawFile = rawFile
	s.recordFile = recordFile
	s.recordFilename = recordFilename
	s.RecordFileExist = true

	return nil
}

func (s *Local[T]) SetConfig(
	environmentDir string,
	sotID string,
	serviceID string,
	recordFilename string,
	unwrappedRecordKey string,
) error {
	serviceID = strings.TrimSpace(serviceID)
	recordFilename = strings.TrimSpace(recordFilename)

	if serviceID == "" {
		return s.config.ErrEnvironmentIDEmpty
	}

	if recordFilename == "" {
		return database.ErrNullID
	}

	s.currentEnvironmentDir = environmentDir
	s.serviceID = serviceID
	s.entityName = s.config.GetEntityName(serviceID)
	s.sotID = sotID

	if err := s.OpenRecordDbFile(
		environmentDir,
		recordFilename,
		unwrappedRecordKey,
	); err != nil {
		return err
	}

	return nil
}

func (s *Local[T]) Init(
	environmentDir string,
	recordFilename string,
	unwrappedRecordKey string,
) error {
	recordFilename = strings.TrimSpace(recordFilename)
	if recordFilename == "" {
		return database.ErrNullID
	}

	db := database.New(environmentDir)

	_, err := db.File(
		recordFilename,
		unwrappedRecordKey,
		database.FileModeOpenOrCreate,
	)

	return err
}

func (s *Local[T]) DatabaseFile() *database.DatabaseFile {
	return s.recordFile
}

func (s *Local[T]) simulateEncryption(
	record T,
) (string, error) {
	return s.recordFile.SimulateEncryption(record)
}

func (s *Local[T]) GetChangesAfter(
	changeMetadata *tacenvacontract.ChangeMetadata,
) (*contract.EnvironmentRecordChange, error) {
	return s.repository.GetChangesAfter(
		s.currentEnvironmentDir,
		s.serviceID,
		s.sotID,
		changeMetadata,
	)
}

func (s *Local[T]) SyncOnSot(
	authorizer *tacenvaentity.User,
	changeMetadata *tacenvacontract.ChangeMetadata,
	replicaChanges *contract.EnvironmentRecordChange,
) error {
	s.coordinator.BeginWrite()
	defer s.coordinator.EndWrite()

	return s.repository.SyncOnSot(
		authorizer,
		s.currentEnvironmentDir,
		s.sotID,
		s.serviceID,
		changeMetadata,
		replicaChanges,
	)
}

func (s *Local[T]) SyncOnReplica(
	changeBase *contract.EnvironmentRecordChange,
	changeComp *contract.EnvironmentRecordChange,
) error {
	s.coordinator.BeginWrite()
	defer s.coordinator.EndWrite()

	return s.repository.SyncOnReplica(
		s.currentEnvironmentDir,
		s.sotID,
		s.serviceID,
		changeBase,
		changeComp,
	)
}

func (s *Local[T]) GetChangeCount(
	startID string,
) (int64, error) {
	return s.syncService.GetChangeCount(
		s.sotID,
		s.entityName,
		startID,
	)
}

func (s *Local[T]) GetSyncLatestChangeId() (string, error) {
	return s.repository.GetSyncLatestChangeId(
		s.sotID,
		s.serviceID,
	)
}

func (s *Local[T]) SetSyncStateToBeLatest() error {
	s.coordinator.BeginWrite()
	defer s.coordinator.EndWrite()

	return s.repository.SetSyncStateToBeLatest(
		s.sotID,
		s.serviceID,
	)
}

func (s *Local[T]) StoreBlob(data []byte) error {
	s.coordinator.BeginWrite()
	defer s.coordinator.EndWrite()

	db := database.New(s.currentEnvironmentDir)

	return db.Write(s.recordFilename, data)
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
	recordOperations *RecordOperations[T],
	lastChangeID *string,
	changeBy string,
) error {
	s.coordinator.BeginWrite()
	defer s.coordinator.EndWrite()

	for _, recordOperation := range *recordOperations {
		if recordOperation.Operation == nil || *recordOperation.Operation == tacenvaentity.OperationDelete {
			continue
		}

		encryptedBytes, err := s.simulateEncryption(recordOperation.Object)
		if err != nil {
			return err
		}

		recordOperation.encryptedBytes = []byte(encryptedBytes)
	}

	return transactionmanager.Transaction(
		s.repository.db,
		s.recordRawFile,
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

				if err := s.syncService.RecordChange(
					gormTx,
					lastChangeID,
					s.entityName,
					objectID,
					syncOperation,
					s.sotID,
					changeBy,
				); err != nil {
					return err
				}
			}

			return nil
		},
	)
}

func (s *Local[T]) List() (map[string]T, error) {
	var records []T

	err := s.recordFile.FindAll(&records).Order("ID ASC").Error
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
	environmentDir string,
	recordFilename string,
) error {
	return s.repository.Destroy(
		environmentDir,
		recordFilename,
	)
}
