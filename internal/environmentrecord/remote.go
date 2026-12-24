package environmentrecord

import (
	"path/filepath"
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

	// serviceDir string
	// sotID      string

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

// func (s *Remote) SetConfig(
// 	serviceDir string,
// 	sotID string,
// ) {
// 	// s.serviceDir = serviceDir
// 	// s.sotID = sotID
// }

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
	serviceDir string,
	serviceID string,
	filename string,
	sotID string,
) ([]byte, error) {
	if authorizer == nil || !authorizer.IsApproved() {
		return nil, s.config.ErrForbidden
	}

	filename = strings.TrimSpace(filename)
	if filename == "" {
		return nil, s.config.ErrEnvironmentIDEmpty
	}

	environmentDir := filepath.Join(
		serviceDir,
		serviceID,
	)

	db := database.New(environmentDir)

	return db.ReadMetadataOnly(filename)
}

func (s *Remote) StoreBlob(
	authorizer *tacenvaentity.User,
	serviceDir string,
	serviceID string,
	filename string,
	data []byte,
) error {
	s.coordinator.BeginWrite()
	defer s.coordinator.EndWrite()

	if err := VerifyWriterAccess(authorizer); err != nil {
		return err
	}

	filename = strings.TrimSpace(filename)
	if filename == "" {
		return s.config.ErrEnvironmentIDEmpty
	}

	environmentDir := filepath.Join(
		serviceDir,
		serviceID,
	)

	db := database.New(environmentDir)

	return db.Write(filename, data)
}

func (s *Remote) GetChangesAfter(
	sotID string,
	serviceDir string,
	serviceID string,
	changeMetadata *tacenvacontract.ChangeMetadata,
) (*contract.EnvironmentRecordChange, error) {
	environmentDir := filepath.Join(
		serviceDir,
		serviceID,
	)

	return s.repository.GetChangesAfter(
		environmentDir,
		serviceID,
		sotID,
		changeMetadata,
	)
}

func (s *Remote) SyncOnSot(
	authorizer *tacenvaentity.User,
	serviceDir string,
	serviceID string,
	changeMetadata *tacenvacontract.ChangeMetadata,
	replicaChanges *contract.EnvironmentRecordChange,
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

	environmentDir := filepath.Join(
		serviceDir,
		serviceID,
	)

	return s.repository.SyncOnSot(
		authorizer,
		environmentDir,
		authorizer.AccessUnit.SotID,
		serviceID,
		changeMetadata,
		replicaChanges,
	)
}

func (s *Remote) GetChangeCount(
	sotID string,
	serviceID string,
	startID string,
) (int64, error) {
	return s.syncService.GetChangeCount(
		sotID,
		s.repository.GetEntityName(serviceID),
		startID,
	)
}

func (s *Remote) GetSyncLatestChangeId(
	sotID string,
	serviceID string,
) (string, error) {
	return s.repository.GetSyncLatestChangeId(
		sotID,
		serviceID,
	)
}
