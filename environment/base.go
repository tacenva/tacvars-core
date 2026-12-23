package environment

import (
	"github.com/tacenva/tacenva-core/snapshot"
	"github.com/tacenva/tacvars-core/environmentvalue"
	"github.com/tacenva/tacvars-core/internal/environmentaccess"
)

type baseService struct {
	repository               *repository
	environmentaccessService *environmentaccess.Service
	environmentvalueService  *environmentvalue.LocalService
	coordinator              *snapshot.Coordinator
}

func newBaseService(
	repository *repository,
	environmentaccessService *environmentaccess.Service,
	environmentvalueService *environmentvalue.LocalService,
	coordinator *snapshot.Coordinator,
) *baseService {
	return &baseService{
		repository:               repository,
		environmentaccessService: environmentaccessService,
		environmentvalueService:  environmentvalueService,
		coordinator:              coordinator,
	}
}
