package environment

import (
	"github.com/tacenva/tacvars-core/environmentvalue"
)

const localEnvironmentValueFilename = environmentvalue.LocalEnvironmentValueFilename

type LocalService struct {
	environmentvalueService *environmentvalue.LocalService
	serviceDir              **string
}

func NewLocalService(
	environmentvalueService *environmentvalue.LocalService,
	serviceDir **string,
) *LocalService {
	return &LocalService{
		environmentvalueService: environmentvalueService,
		serviceDir:              serviceDir,
	}
}

func (l *LocalService) Create(
	serviceDir,
	serviceID string,
	masterKey string,
) error {
	return l.environmentvalueService.Init(
		serviceDir,
		serviceID,
		localEnvironmentValueFilename,
		masterKey,
	)
}

func (l *LocalService) Delete(
	serviceDir,
	serviceID string,
) error {
	return l.environmentvalueService.Destroy(
		serviceDir,
		serviceID,
		localEnvironmentValueFilename,
	)
}
