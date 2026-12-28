package environmentvalue

import (
	"errors"

	"github.com/tacenva/tacenva-core/contract"
	"github.com/tacenva/tacenva-core/snapshot"
	"github.com/tacenva/tacenva-core/sync"
	"github.com/tacenva/tacvars-core/entity"
	"github.com/tacenva/tacvars-core/internal/environmentrecord"
	"gorm.io/gorm"

	tacenvaentity "github.com/tacenva/tacenva-core/entity"
	tacvarscontract "github.com/tacenva/tacvars-core/contract"
)

var config = environmentrecord.Config{
	EntityName:        "environment_value",
	ErrServiceIDEmpty: errors.New("service ID is required"),
	ErrDataEmpty:      errors.New("environment value data is empty"),
	ErrForbidden:      errors.New("forbidden"),
}

type LocalService struct {
	*environmentrecord.Local[*entity.EnvironmentValue]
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

	local, err := environmentrecord.NewLocalService[*entity.EnvironmentValue](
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

func (s *LocalService) GetChangesAfter(
	sotID,
	serviceDir,
	serviceID,
	environmentID string,
	changeMetadata *contract.ChangeMetadata,
) (*tacvarscontract.EnvironmentRecordChange, error) {
	return s.Local.GetChangesAfter(
		sotID,
		serviceDir,
		serviceID,
		environmentID,
		changeMetadata,
		environmentID,
	)
}

func (s *LocalService) SyncOnSot(
	authorizer *tacenvaentity.User,
	serviceDir,
	serviceID,
	environmentID string,
	changeMetadata *contract.ChangeMetadata,
	replicaChanges *tacvarscontract.EnvironmentRecordChange,
) error {
	return s.Local.SyncOnSot(
		authorizer,
		serviceDir,
		serviceID,
		environmentID,
		changeMetadata,
		replicaChanges,
		environmentID,
	)
}

func (s *LocalService) SyncOnReplica(
	sotID,
	serviceDir,
	serviceID,
	environmentID string,
	changeBase,
	changeComp *tacvarscontract.EnvironmentRecordChange,
) error {
	return s.Local.SyncOnReplica(
		sotID,
		serviceDir,
		serviceID,
		environmentID,
		changeBase,
		changeComp,
		environmentID,
	)
}

func (s *LocalService) GetChangeCount(
	sotID,
	serviceID,
	environmentID,
	startID string,
) (int64, error) {
	return s.Local.GetChangeCount(
		sotID,
		serviceID,
		startID,
		environmentID,
	)
}

func (s *LocalService) GetSyncLatestChangeId(
	sotID,
	serviceID,
	environmentID string,
) (string, error) {
	return s.Local.GetSyncLatestChangeId(
		sotID,
		serviceID,
		environmentID,
	)
}

func (s *LocalService) SetSyncStateToBeLatest(
	sotID,
	serviceID,
	environmentID string,
) error {
	return s.Local.SetSyncStateToBeLatest(
		sotID,
		serviceID,
		environmentID,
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

func (s *RemoteService) GetChangesAfter(
	sotID,
	serviceDir,
	serviceID,
	environmentID string,
	changeMetadata *contract.ChangeMetadata,
) (*tacvarscontract.EnvironmentRecordChange, error) {
	return s.Remote.GetChangesAfter(
		sotID,
		serviceDir,
		serviceID,
		environmentID,
		changeMetadata,
		environmentID,
	)
}

func (s *RemoteService) SyncOnSot(
	authorizer *tacenvaentity.User,
	serviceDir,
	serviceID,
	environmentID string,
	changeMetadata *contract.ChangeMetadata,
	replicaChanges *tacvarscontract.EnvironmentRecordChange,
) error {
	return s.Remote.SyncOnSot(
		authorizer,
		serviceDir,
		serviceID,
		environmentID,
		environmentID,
		changeMetadata,
		replicaChanges,
		environmentID,
	)
}

func (s *RemoteService) GetChangeCount(
	sotID,
	serviceID,
	environmentID,
	startID string,
) (int64, error) {
	return s.Remote.GetChangeCount(
		sotID,
		serviceID,
		startID,
		environmentID,
	)
}

func (s *RemoteService) GetSyncLatestChangeId(
	sotID,
	serviceID,
	environmentID string,
) (string, error) {
	return s.Remote.GetSyncLatestChangeId(
		sotID,
		serviceID,
		environmentID,
	)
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
