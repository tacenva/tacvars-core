package app

import (
	"os"

	"gorm.io/gorm"

	tacenvaapp "github.com/tacenva/tacenva-core/app"

	"github.com/tacenva/tacvars-core/environment"
	"github.com/tacenva/tacvars-core/environmentkey"
	"github.com/tacenva/tacvars-core/environmentrecord"
	"github.com/tacenva/tacvars-core/environmentvalue"
	"github.com/tacenva/tacvars-core/internal/environmentaccess"
	"github.com/tacenva/tacvars-core/internal/groupaccess"
	"github.com/tacenva/tacvars-core/internal/serviceaccess"
	"github.com/tacenva/tacvars-core/service"
)

type Services struct {
	Service     *service.Service
	Environment *environment.Service
	// EnvironmentKey   *environmentkey.LocalService
	// EnvironmentValue *environmentvalue.LocalService
	EnvironmentRecord *environmentrecord.LocalService
}

func NewServices(
	appDB *gorm.DB,
	tacenvaService *tacenvaapp.Services,
) *Services {
	environmentkeyService, err := environmentkey.NewLocalService(
		appDB,
		tacenvaService.SyncService,
		tacenvaService.Coordinator,
	)
	if err != nil {
		os.Exit(1)
	}

	environmentvalueService, err := environmentvalue.NewLocalService(
		appDB,
		tacenvaService.SyncService,
		tacenvaService.Coordinator,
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

	serviceService := service.NewService(
		serviceRepository,
		serviceAccessService,
		tacenvaService.Coordinator,
		environmentkeyService,
	)

	environmentAccessService := environmentaccess.NewService(
		appDB,
		groupCallbacks,
	)

	environmentRepository := environment.NewRepository(
		appDB,
		tacenvaService.SyncService,
	)

	environmentService := environment.NewService(
		environmentRepository,
		environmentAccessService,
		tacenvaService.Coordinator,
		environmentvalueService,
	)

	environmentRecordService := environmentrecord.NewLocalService(
		environmentvalueService,
		environmentkeyService,
	)

	return &Services{
		Service:     serviceService,
		Environment: environmentService,
		// EnvironmentKey:   environmentkeyService,
		// EnvironmentValue: environmentvalueService,
		EnvironmentRecord: environmentRecordService,
	}
}
