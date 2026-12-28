package environmentkey

import (
	"errors"

	"github.com/tacenva/tacenva-core/snapshot"
	"github.com/tacenva/tacenva-core/sync"
	"github.com/tacenva/tacvars-core/contract"
	"github.com/tacenva/tacvars-core/entity"
	"github.com/tacenva/tacvars-core/internal/environmentrecord"
	"gorm.io/gorm"

	tacenvacontract "github.com/tacenva/tacenva-core/contract"
	tacenvaentity "github.com/tacenva/tacenva-core/entity"
)

var config = environmentrecord.Config{
	EntityName:        "environment_key",
	ErrServiceIDEmpty: errors.New("service ID is required"),
	ErrDataEmpty:      errors.New("environment key data is empty"),
	ErrForbidden:      errors.New("forbidden"),
}

type LocalService struct {
	*environmentrecord.Local[*entity.EnvironmentKey]
}

func NewLocalService(
	db *gorm.DB,
	syncService *sync.Service,
	coordinator *snapshot.Coordinator,
) (*LocalService, error) {
	repository, err := environmentrecord.NewRepository(
		db,
		syncService,
		config,
	)
	if err != nil {
		return nil, err
	}

	local, err := environmentrecord.NewLocalService[*entity.EnvironmentKey](
		repository,
		coordinator,
		config,
	)
	if err != nil {
		return nil, err
	}

	return &LocalService{
		Local: local,
	}, nil
}

func (l *LocalService) List(
	serviceDir,
	serviceID string,
	unwrappedRecordKey string,
) (map[string]*entity.EnvironmentKey, error) {
	return l.Local.List(
		serviceDir,
		serviceID,
		config.EntityName,
		unwrappedRecordKey,
	)
}

func (l *LocalService) Save(
	sotID,
	serviceDir,
	serviceID string,
	unwrappedRecordKey string,
	recordOperations *environmentrecord.RecordOperations[*entity.EnvironmentKey],
	lastChangeID *string,
	changeBy string,
) error {
	return l.Local.Save(
		sotID,
		serviceDir,
		serviceID,
		config.EntityName,
		unwrappedRecordKey,
		recordOperations,
		lastChangeID,
		changeBy,
	)
}

func (l *LocalService) GetChangesAfter(
	sotID,
	serviceDir,
	serviceID string,
	changeMetadata *tacenvacontract.ChangeMetadata,
) (*contract.EnvironmentRecordChange, error) {
	return l.Local.GetChangesAfter(
		sotID,
		serviceDir,
		serviceID,
		config.EntityName,
		changeMetadata,
	)
}

func (l *LocalService) SyncOnSot(
	authorizer *tacenvaentity.User,
	serviceDir,
	serviceID string,
	changeMetadata *tacenvacontract.ChangeMetadata,
	replicaChanges *contract.EnvironmentRecordChange,
) error {
	return l.Local.SyncOnSot(
		authorizer,
		serviceDir,
		serviceID,
		config.EntityName,
		changeMetadata,
		replicaChanges,
	)
}

func (l *LocalService) SyncOnReplica(
	sotID,
	serviceDir,
	serviceID string,
	changeBase *contract.EnvironmentRecordChange,
	changeComp *contract.EnvironmentRecordChange,
) error {
	return l.Local.SyncOnReplica(
		sotID,
		serviceDir,
		serviceID,
		config.EntityName,
		changeBase,
		changeComp,
	)
}

func (l *LocalService) GetChangeCount(
	sotID,
	serviceID,
	startID string,
) (int64, error) {
	return l.Local.GetChangeCount(
		sotID,
		serviceID,
		startID,
	)
}

func (l *LocalService) GetSyncLatestChangeId(
	sotID,
	serviceID string,
) (string, error) {
	return l.Local.GetSyncLatestChangeId(
		sotID,
		serviceID,
	)
}

func (l *LocalService) StoreBlob(
	serviceDir,
	serviceID string,
	recordsBlob []byte,
) error {
	return l.Local.StoreBlob(
		serviceDir,
		serviceID,
		config.EntityName,
		recordsBlob,
	)
}

func (l *LocalService) SetSyncStateToBeLatest(
	sotID,
	serviceID string,
) error {
	return l.Local.SetSyncStateToBeLatest(
		sotID,
		serviceID,
	)
}

type RemoteService struct {
	*environmentrecord.Remote
}

func NewRemoteService(
	db *gorm.DB,
	syncService *sync.Service,
	coordinator *snapshot.Coordinator,
	serviceAccessExists environmentrecord.ServiceAccessExists,
) (*RemoteService, error) {
	repository, err := environmentrecord.NewRepository(
		db,
		syncService,
		config,
	)
	if err != nil {
		return nil, err
	}

	remote, err := environmentrecord.NewRemoteService(
		repository,
		serviceAccessExists,
		coordinator,
		config,
	)
	if err != nil {
		return nil, err
	}

	return &RemoteService{
		Remote: remote,
	}, nil
}

type Service struct {
	Local  *LocalService
	Remote *RemoteService
}

func NewService(
	db *gorm.DB,
	syncService *sync.Service,
	coordinator *snapshot.Coordinator,
	serviceAccessExists environmentrecord.ServiceAccessExists,
) (*Service, error) {
	local, err := NewLocalService(db, syncService, coordinator)
	if err != nil {
		return nil, err
	}

	remote, err := NewRemoteService(
		db,
		syncService,
		coordinator,
		serviceAccessExists,
	)
	if err != nil {
		return nil, err
	}

	return &Service{
		Local:  local,
		Remote: remote,
	}, nil
}

func (s *RemoteService) GetChangesAfter(
	sotID,
	serviceDir,
	serviceID string,
	changeMetadata *tacenvacontract.ChangeMetadata,
) (*contract.EnvironmentRecordChange, error) {
	return s.Remote.GetChangesAfter(
		sotID,
		serviceDir,
		serviceID,
		config.EntityName,
		changeMetadata,
	)
}

func (s *RemoteService) SyncOnSot(
	authorizer *tacenvaentity.User,
	serviceDir,
	serviceID string,
	changeMetadata *tacenvacontract.ChangeMetadata,
	replicaChanges *contract.EnvironmentRecordChange,
) error {
	return s.Remote.SyncOnSot(
		authorizer,
		serviceDir,
		serviceID,
		config.EntityName,
		serviceID,
		changeMetadata,
		replicaChanges,
	)
}

func (s *RemoteService) GetChangeCount(
	sotID,
	serviceID,
	startID string,
) (int64, error) {
	return s.Remote.GetChangeCount(
		sotID,
		serviceID,
		startID,
	)
}

func (s *RemoteService) GetSyncLatestChangeId(
	sotID,
	serviceID string,
) (string, error) {
	return s.Remote.GetSyncLatestChangeId(
		sotID,
		serviceID,
	)
}
