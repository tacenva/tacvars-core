package app

import (
	"os"

	"gorm.io/gorm"

	tacenvaapp "github.com/tacenva/tacenva-core/app"

	"github.com/tacenva/tacvars-core/environment"
	"github.com/tacenva/tacvars-core/environmentkey"
	"github.com/tacenva/tacvars-core/environmentvalue"
	"github.com/tacenva/tacvars-core/internal/environmentaccess"
	"github.com/tacenva/tacvars-core/internal/environmentrecord"
	"github.com/tacenva/tacvars-core/internal/groupaccess"
	"github.com/tacenva/tacvars-core/internal/serviceaccess"
	"github.com/tacenva/tacvars-core/service"
)

type RemoteServices struct {
	Service          *service.SotService
	Environment      *environment.SotService
	EnvironmentKey   *environmentkey.RemoteService
	EnvironmentValue *environmentvalue.RemoteService
}

func NewRemoteServices(
	appDB *gorm.DB,
	tacenvaService *tacenvaapp.Services,
	serviceAccessExists environmentrecord.ServiceAccessExists,
) *RemoteServices {
	environmentkeyService, err := environmentkey.NewService(
		appDB,
		tacenvaService.SyncService,
		tacenvaService.Coordinator,
		serviceAccessExists,
	)
	if err != nil {
		os.Exit(1)
	}

	environmentvalueService, err := environmentvalue.NewService(
		appDB,
		tacenvaService.SyncService,
		tacenvaService.Coordinator,
		serviceAccessExists,
	)
	if err != nil {
		os.Exit(1)
	}

	groupCallbacks := groupaccess.GroupCallbacks{
		PublicKeyOfGroups: tacenvaService.AccessControl.PublicKeyOfGroups,
		AllAccessGroup:    tacenvaService.AccessControl.List,
		SyncGroups:        tacenvaService.AccessControl.SyncGroups,
	}

	serviceAccessService := serviceaccess.NewService(
		appDB,
		groupCallbacks,
	)

	serviceRepository := service.NewRepository(
		appDB,
		tacenvaService.SyncService,
	)

	serviceServices := service.NewService(
		serviceRepository,
		serviceAccessService,
		tacenvaService.Coordinator,
		environmentkeyService.Local,
	)

	environmentAccessService := environmentaccess.NewService(
		appDB,
		groupCallbacks,
	)

	environmentRepository := environment.NewRepository(
		appDB,
		tacenvaService.SyncService,
	)

	environmentServices := environment.NewService(
		environmentRepository,
		environmentAccessService,
		tacenvaService.Coordinator,
		environmentvalueService.Local,
	)

	return &RemoteServices{
		Service:          serviceServices.Sot,
		Environment:      environmentServices.Sot,
		EnvironmentKey:   environmentkeyService.Remote,
		EnvironmentValue: environmentvalueService.Remote,
	}
}
