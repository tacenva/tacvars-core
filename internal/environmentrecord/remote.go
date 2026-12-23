package environmentrecord

import (
	"strings"

	"github.com/tacenva/database"
	"github.com/tacenva/tacenva-core/genericerror"
	"github.com/tacenva/tacenva-core/snapshot"
	"github.com/tacenva/tacenva-core/sync"
	"github.com/tacenva/tacvars-core/contract"

	tacenvacontract "github.com/tacenva/tacenva-core/contract"
	tacenvaentity "github.com/tacenva/tacenva-core/entity"
)

type ServiceAccessExists func(
	serviceID string,
	accessGroupID string,
) (bool, error)

type Remote struct {
	config      Config
	syncService *sync.Service
	repository  *Repository
	coordinator *snapshot.Coordinator

	environmentDir string
	sotID          string

	serviceAccessExists ServiceAccessExists
}

func NewRemoteService(
	repository *Repository,
	serviceAccessExists ServiceAccessExists,
	coordinator *snapshot.Coordinator,
	config Config,
) (*Remote, error) {
	if err := config.Validate(); err != nil {
		return nil, err
	}

	return &Remote{
		config:              config,
		repository:          repository,
		syncService:         repository.syncService,
		serviceAccessExists: serviceAccessExists,
		coordinator:         coordinator,
	}, nil
}

func (s *Remote) SetConfig(
	environmentDir string,
	sotID string,
) {
	s.environmentDir = environmentDir
	s.sotID = sotID
}

func (s *Remote) VerifyServiceAccess(
	authorizedUser *tacenvaentity.User,
	serviceID string,
) error {
	if err := VerifyWriterAccess(authorizedUser); err != nil {
		return err
	}

	serviceID = strings.TrimSpace(serviceID)
	if serviceID == "" {
		return s.config.ErrEnvironmentIDEmpty
	}

	exists, err := s.serviceAccessExists(
		serviceID,
		authorizedUser.AccessUnit.GroupID,
	)
	if err != nil {
		return err
	}

	if !exists {
		return genericerror.ErrPermissionDenied
	}

	return nil
}

func (s *Remote) GetBlob(
	authorizer *tacenvaentity.User,
	serviceID string,
	sotID string,
) ([]byte, error) {
	if authorizer == nil || !authorizer.IsApproved() {
		return nil, s.config.ErrForbidden
	}

	serviceID = strings.TrimSpace(serviceID)
	if serviceID == "" {
		return nil, s.config.ErrEnvironmentIDEmpty
	}

	db := database.New(s.environmentDir)

	return db.ReadMetadataOnly(serviceID)
}

func (s *Remote) StoreBlob(
	authorizer *tacenvaentity.User,
	serviceID string,
	data []byte,
) error {
	s.coordinator.BeginWrite()
	defer s.coordinator.EndWrite()

	if err := VerifyWriterAccess(authorizer); err != nil {
		return err
	}

	serviceID = strings.TrimSpace(serviceID)
	if serviceID == "" {
		return s.config.ErrEnvironmentIDEmpty
	}

	db := database.New(s.environmentDir)

	return db.Write(serviceID, data)
}

func (s *Remote) GetChangesAfter(
	serviceID string,
	changeMetadata *tacenvacontract.ChangeMetadata,
) (*contract.ServiceRecordChange, error) {
	return s.repository.GetChangesAfter(
		s.environmentDir,
		serviceID,
		s.sotID,
		changeMetadata,
	)
}

func (s *Remote) SyncOnSot(
	authorizer *tacenvaentity.User,
	serviceID string,
	changeMetadata *tacenvacontract.ChangeMetadata,
	replicaChanges *contract.ServiceRecordChange,
) error {
	s.coordinator.BeginWrite()
	defer s.coordinator.EndWrite()

	serviceID = strings.TrimSpace(serviceID)

	if serviceID == "" {
		return s.config.ErrEnvironmentIDEmpty
	}

	if err := s.VerifyServiceAccess(
		authorizer,
		serviceID,
	); err != nil {
		return err
	}

	return s.repository.SyncOnSot(
		authorizer,
		s.environmentDir,
		s.sotID,
		serviceID,
		changeMetadata,
		replicaChanges,
	)
}

func (s *Remote) GetChangeCount(
	serviceID string,
	startID string,
) (int64, error) {
	return s.syncService.GetChangeCount(
		s.sotID,
		s.repository.GetEntityName(serviceID),
		startID,
	)
}

func (s *Remote) GetSyncLatestChangeId(
	serviceID string,
) (string, error) {
	return s.repository.GetSyncLatestChangeId(
		s.sotID,
		serviceID,
	)
}
