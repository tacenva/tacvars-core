package environment

import (
	"github.com/tacenva/tacenva-core/genericerror"
	"github.com/tacenva/tacvars-core/environmentvalue"
)

const localEnvironmentValueFilename = environmentvalue.LocalEnvironmentValueFilename

type LocalService struct {
	environmentvalueService *environmentvalue.LocalService
	environmentDir          **string
}

func NewLocalService(
	environmentvalueService *environmentvalue.LocalService,
	environmentDir **string,
) *LocalService {
	return &LocalService{
		environmentvalueService: environmentvalueService,
		environmentDir:          environmentDir,
	}
}

func (l *LocalService) Create(
	masterKey string,
) error {
	if l.environmentDir == nil || *l.environmentDir == nil {
		return genericerror.ErrRequired("environment dir")
	}

	return l.environmentvalueService.Init(
		**l.environmentDir,
		localEnvironmentValueFilename,
		masterKey,
	)
}

func (l *LocalService) Delete() error {
	if l.environmentDir == nil || *l.environmentDir == nil {
		return genericerror.ErrRequired("environment dir")
	}

	return l.environmentvalueService.Destroy(
		**l.environmentDir,
		localEnvironmentValueFilename,
	)
}
