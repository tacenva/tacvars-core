package service

import (
	"github.com/tacenva/tacenva-core/snapshot"
	"github.com/tacenva/tacvars-core/environmentkey"
	"github.com/tacenva/tacvars-core/internal/serviceaccess"
)

type baseService struct {
	repository            *repository
	serviceaccessService  *serviceaccess.Service
	environmentkeyService *environmentkey.LocalService
	coordinator           *snapshot.Coordinator
}

func newBaseService(
	repository *repository,
	serviceaccessService *serviceaccess.Service,
	environmentkeyService *environmentkey.LocalService,
	coordinator *snapshot.Coordinator,
) *baseService {
	return &baseService{
		repository:            repository,
		serviceaccessService:  serviceaccessService,
		environmentkeyService: environmentkeyService,
		coordinator:           coordinator,
	}
}
