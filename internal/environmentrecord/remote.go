package environmentrecord

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/tacenva/database"
	"github.com/tacenva/tacenva-core/genericerror"
	"github.com/tacenva/tacenva-core/snapshot"
	"github.com/tacenva/tacvars-core/contract"

	tacenvacontract "github.com/tacenva/tacenva-core/contract"
	tacenvaentity "github.com/tacenva/tacenva-core/entity"
)

type ServiceAccessExists func(
	refID string,
	accessGroupID string,
) (bool, error)

type Remote struct {
	config              Config
	repository          *Repository
	coordinator         *snapshot.Coordinator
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
		serviceAccessExists: serviceAccessExists,
		coordinator:         coordinator,
	}, nil
}

func (s *Remote) verifyAccess(
	authorizedUser *tacenvaentity.User,
	refID string,
) error {
	if err := VerifyWriterAccess(authorizedUser); err != nil {
		return err
	}

	refID = strings.TrimSpace(refID)
	if refID == "" {
		return genericerror.ErrRequired("ref ID")
	}

	exists, err := s.serviceAccessExists(
		refID,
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
		return nil, s.config.ErrServiceIDEmpty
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
		return s.config.ErrServiceIDEmpty
	}

	environmentDir := filepath.Join(
		serviceDir,
		serviceID,
	)

	if err := os.MkdirAll(environmentDir, 0700); err != nil {
		return err
	}

	db := database.New(environmentDir)

	return db.Write(filename, data)
}

func (s *Remote) GetChangesAfter(
	sotID string,
	serviceDir string,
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

func (s *Remote) SyncOnSot(
	authorizer *tacenvaentity.User,
	serviceDir string,
	serviceID string,
	recordFilename string,
	refOwnerID string,
	changeMetadata *tacenvacontract.ChangeMetadata,
	replicaChanges *contract.EnvironmentRecordChange,
	entityParts ...string,
) error {
	s.coordinator.BeginWrite()
	defer s.coordinator.EndWrite()

	serviceID = strings.TrimSpace(serviceID)

	if serviceID == "" {
		return s.config.ErrServiceIDEmpty
	}

	if err := s.verifyAccess(
		authorizer,
		refOwnerID,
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
		recordFilename,
		changeMetadata,
		replicaChanges,
		entityParts...,
	)
}

func (s *Remote) GetChangeCount(
	sotID string,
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

func (s *Remote) GetSyncLatestChangeId(
	sotID string,
	serviceID string,
	entityParts ...string,
) (string, error) {
	return s.repository.GetSyncLatestChangeId(
		sotID,
		serviceID,
		entityParts...,
	)
}
