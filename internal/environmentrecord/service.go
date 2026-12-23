package environmentrecord

import (
	"github.com/tacenva/tacenva-core/snapshot"
	"github.com/tacenva/tacenva-core/sync"
)

type Service struct {
	repository  *Repository
	syncService *sync.Service
	coordinator *snapshot.Coordinator

	Local  *Local[Record]
	Remote *Remote
}

func NewService(
	repository *Repository,
	serviceAccessExists ServiceAccessExists,
	coordinator *snapshot.Coordinator,
	config Config,
) (*Service, error) {
	localService, err := NewLocalService[Record](
		repository,
		coordinator,
		config,
	)
	if err != nil {
		return nil, err
	}

	remoteService, err := NewRemoteService(
		repository,
		serviceAccessExists,
		coordinator,
		config,
	)
	if err != nil {
		return nil, err
	}

	return &Service{
		repository:  repository,
		syncService: repository.syncService,
		coordinator: coordinator,
		Local:       localService,
		Remote:      remoteService,
	}, nil
}
