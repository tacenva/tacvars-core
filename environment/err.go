package environment

import (
	"errors"
	"strings"

	tacenvaentity "github.com/tacenva/tacenva-core/entity"
	"github.com/tacenva/tacenva-core/genericerror"
)

var (
	errWriterOnly        = errors.New("only users with write access are allowed to perform this action")
	errInvalidAuthorizer = genericerror.ErrRequired("auth")
)

func (s *SotService) verifyWriterAccess(
	authorizedUser *tacenvaentity.User,
) error {
	if authorizedUser == nil {
		return errInvalidAuthorizer
	}

	if err := authorizedUser.ValidateAccess(); err != nil {
		return err
	}

	if !authorizedUser.HasWriteAccess() {
		return errWriterOnly
	}

	return nil
}

func (s *SotService) verifyEnvironmentAccess(
	authorizedUser *tacenvaentity.User,
	environmentID string,
) error {
	if err := s.verifyWriterAccess(authorizedUser); err != nil {
		return err
	}

	environmentID = strings.TrimSpace(environmentID)
	if environmentID == "" {
		return genericerror.ErrRequired("environment id")
	}

	exists, err := s.environmentaccessService.Exists(
		environmentID,
		authorizedUser.AccessUnit.GroupID,
	)
	if err != nil {
		return err
	}

	if !exists {
		return genericerror.ErrPermissionDenied
	}

	return nil
}
