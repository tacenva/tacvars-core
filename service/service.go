package service

import (
	tacenvaentity "github.com/tacenva/tacenva-core/entity"
	"github.com/tacenva/tacenva-core/snapshot"
	"github.com/tacenva/tacvars-core/environmentkey"
	"github.com/tacenva/tacvars-core/internal/serviceaccess"
	"gorm.io/gorm"
)

const syncEntityService = "service"
const envKeyFilename = "environment_key"

type Service struct {
	*baseService

	Sot     *SotService
	Replica *ReplicaService
}

func NewService(
	repository *repository,
	serviceaccessService *serviceaccess.Service,
	coordinator *snapshot.Coordinator,
	environmentkeyService *environmentkey.LocalService,
) *Service {
	baseService := newBaseService(
		repository,
		serviceaccessService,
		environmentkeyService,
		coordinator,
	)

	return &Service{
		baseService: baseService,
		Sot:         NewSotService(baseService),
		Replica:     NewReplicaService(baseService),
	}
}

func (s *Service) GetEnvironmentkeyService() *environmentkey.LocalService {
	return s.environmentkeyService
}

func (s *Service) GetSyncLatestChangeID(
	sotID string,
) (string, error) {
	return s.repository.GetSyncLatestChangeID(sotID)
}

func (s *Service) SetSyncStateToBeLatest(
	sotID string,
) error {
	s.coordinator.BeginWrite()
	defer s.coordinator.EndWrite()

	return s.repository.db.Transaction(func(tx *gorm.DB) error {
		return s.repository.SetSyncStateToBeLatest(tx, sotID)
	})
}

func (s *Service) AllAccessGroup(
	sotID string,
) ([]tacenvaentity.AccessGroup, error) {
	return s.serviceaccessService.AllAccessGroup(sotID)
}

func (s *Service) SyncGroups(
	sotID string,
	groups []tacenvaentity.AccessGroup,
	lastSyncChange *tacenvaentity.SyncChange,
) error {
	s.coordinator.BeginWrite()
	defer s.coordinator.EndWrite()

	return s.serviceaccessService.SyncGroups(
		sotID,
		groups,
		lastSyncChange,
	)
}

func (s *Service) ResetSync(
	sotID string,
) error {
	return s.repository.DeleteSyncByEntityPrefix(sotID)
}
