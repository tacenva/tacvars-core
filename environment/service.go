package environment

import (
	tacenvaentity "github.com/tacenva/tacenva-core/entity"
	"github.com/tacenva/tacenva-core/snapshot"
	"github.com/tacenva/tacvars-core/environmentvalue"
	"github.com/tacenva/tacvars-core/internal/environmentaccess"
	"gorm.io/gorm"
)

type Service struct {
	*baseService

	Sot     *SotService
	Replica *ReplicaService
}

func NewService(
	repository *repository,
	environmentaccessService *environmentaccess.Service,
	coordinator *snapshot.Coordinator,
	environmentvalueService *environmentvalue.LocalService,
) *Service {
	baseService := newBaseService(
		repository,
		environmentaccessService,
		environmentvalueService,
		coordinator,
	)

	return &Service{
		baseService: baseService,
		Sot:         NewSotService(baseService),
		Replica:     NewReplicaService(baseService),
	}
}

func (s *Service) GetenvironmentvalueService() *environmentvalue.LocalService {
	return s.environmentvalueService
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
	return s.environmentaccessService.AllAccessGroup(sotID)
}

func (s *Service) SyncGroups(
	sotID string,
	groups []tacenvaentity.AccessGroup,
	lastSyncChange *tacenvaentity.SyncChange,
) error {
	s.coordinator.BeginWrite()
	defer s.coordinator.EndWrite()

	return s.environmentaccessService.SyncGroups(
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
