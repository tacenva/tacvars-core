package environment

import (
	"path/filepath"

	"github.com/tacenva/tacenva-core/genericerror"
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

func (l *LocalService) environmentDir(
	serviceID string,
) (string, error) {
	if err := genericerror.ValidateRequired(map[string]any{
		"service ID": serviceID,
	}); err != nil {
		return "", err
	}

	if l.serviceDir == nil || *l.serviceDir == nil {
		return "", genericerror.ErrRequired("service Dir")
	}

	if err := genericerror.ValidateRequired(map[string]any{
		"service Dir": **l.serviceDir,
	}); err != nil {
		return "", err
	}

	return filepath.Join(
		**l.serviceDir,
		serviceID,
	), nil
}

func (l *LocalService) Create(
	serviceID string,
	masterKey string,
) error {
	environmentDir, err := l.environmentDir(serviceID)
	if err != nil {
		return err
	}

	return l.environmentvalueService.Init(
		environmentDir,
		localEnvironmentValueFilename,
		masterKey,
	)
}

func (l *LocalService) Delete(
	serviceID string,
) error {
	environmentDir, err := l.environmentDir(serviceID)
	if err != nil {
		return err
	}

	return l.environmentvalueService.Destroy(
		environmentDir,
		localEnvironmentValueFilename,
	)
}
