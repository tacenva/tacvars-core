package environmentvalue

import (
	"errors"

	"github.com/tacenva/tacenva-core/snapshot"
	"github.com/tacenva/tacenva-core/sync"
	"github.com/tacenva/tacvars-core/entity"
	"github.com/tacenva/tacvars-core/internal/environmentrecord"
	"gorm.io/gorm"
)

var config = environmentrecord.Config{
	EntityName:            "environment-value",
	ErrEnvironmentIDEmpty: errors.New("environment ID is required"),
	ErrDataEmpty:          errors.New("environment value data is empty"),
	ErrForbidden:          errors.New("forbidden"),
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
