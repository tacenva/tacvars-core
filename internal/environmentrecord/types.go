package environmentrecord

import (
	"errors"

	tacenvaentity "github.com/tacenva/tacenva-core/entity"
	"github.com/tacenva/tacenva-core/genericerror"
)

var (
	ErrWriterOnly = errors.New(
		"only users with write access are allowed to perform this action",
	)
)

type Config struct {
	EntityName string

	ErrEnvironmentIDEmpty error
	ErrDataEmpty          error
	ErrForbidden          error
}

func (c Config) Validate() error {
	return genericerror.ValidateRequired(map[string]any{
		"entity name":     c.EntityName,
		"environment ID":  c.ErrEnvironmentIDEmpty,
		"data error":      c.ErrDataEmpty,
		"forbidden error": c.ErrForbidden,
	})
}

func (c Config) GetEntityName(serviceID string) string {
	return c.EntityName + ":" + serviceID
}

func VerifyWriterAccess(
	authorizedUser *tacenvaentity.User,
) error {
	if authorizedUser == nil {
		return errors.New("auth is required")
	}

	if err := authorizedUser.ValidateAccess(); err != nil {
		return err
	}

	if !authorizedUser.HasWriteAccess() {
		return ErrWriterOnly
	}

	return nil
}
