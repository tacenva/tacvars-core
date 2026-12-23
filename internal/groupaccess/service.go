package groupaccess

import (
	"errors"
	"fmt"
	"strings"

	tacenvaentity "github.com/tacenva/tacenva-core/entity"
	"github.com/tacenva/tacenva-core/genericerror"
	"github.com/tacenva/tacenva-core/util/keyring"
	"gorm.io/gorm"
)

type Service[A any, R any] struct {
	repository *Repository[A, R]

	PublicKeyOfGroups func(
		authorizer *tacenvaentity.User,
		groupIDs []string,
	) (map[string]string, error)

	AllAccessGroup func(
		sotID string,
	) ([]tacenvaentity.AccessGroup, error)

	SyncGroups func(
		sotID string,
		groups []tacenvaentity.AccessGroup,
		lastSyncChange *tacenvaentity.SyncChange,
	) error
}

func NewService[A any, R any](
	db *gorm.DB,
	config Config[A, R],
	callbacks GroupCallbacks,
) *Service[A, R] {
	return &Service[A, R]{
		repository: NewRepository(db, config),

		PublicKeyOfGroups: callbacks.PublicKeyOfGroups,
		AllAccessGroup:    callbacks.AllAccessGroup,
		SyncGroups:        callbacks.SyncGroups,
	}
}

func (s *Service[A, R]) Sync(
	tx *gorm.DB,
	ownerID string,
	items []A,
) error {
	if tx == nil {
		return errors.New("transaction is required")
	}

	ownerID = strings.TrimSpace(ownerID)

	if ownerID == "" {
		return fmt.Errorf(
			"%s ID cannot be empty",
			s.repository.config.OwnerLabel,
		)
	}

	for i := range items {
		if err := setStringField(
			&items[i],
			s.repository.config.OwnerField,
			ownerID,
		); err != nil {
			return err
		}
	}

	existing, err := s.repository.FindByOwner(tx, ownerID)
	if err != nil {
		return err
	}

	incomingIDs := make(map[string]struct{}, len(items))
	existingIDs := make(map[string]struct{}, len(existing))

	for _, item := range existing {
		groupID, err := getStringField(
			item,
			s.repository.config.GroupField,
		)
		if err != nil {
			return err
		}

		existingIDs[groupID] = struct{}{}
	}

	for _, item := range items {
		groupID, err := getStringField(
			item,
			s.repository.config.GroupField,
		)
		if err != nil {
			return err
		}

		groupID = strings.TrimSpace(groupID)

		if groupID == "" {
			return errors.New("access group ID cannot be empty")
		}

		if _, exists := incomingIDs[groupID]; exists {
			return fmt.Errorf("duplicate access group ID: %s", groupID)
		}

		incomingIDs[groupID] = struct{}{}
	}

	var toDelete []string

	for groupID := range existingIDs {
		if _, exists := incomingIDs[groupID]; !exists {
			toDelete = append(toDelete, groupID)
		}
	}

	if err := s.repository.DeleteBulk(tx, ownerID, toDelete); err != nil {
		return err
	}

	var toCreate []A

	for _, item := range items {
		groupID, err := getStringField(
			item,
			s.repository.config.GroupField,
		)
		if err != nil {
			return err
		}

		if _, exists := existingIDs[groupID]; exists {
			continue
		}

		toCreate = append(toCreate, item)
	}

	return s.repository.CreateBulk(tx, toCreate)
}

func (s *Service[A, R]) Get(
	ownerID string,
	groupID string,
) (*A, error) {
	return s.repository.FindByOwnerAndGroup(ownerID, groupID)
}

func (s *Service[A, R]) Generate(
	publicKeyList map[string]string,
	unwrappedKey []byte,
) ([]A, error) {
	result := make([]A, 0, len(publicKeyList))

	for groupID, publicKey := range publicKeyList {
		keyPair := keyring.FromPublicKey(publicKey)

		wrappedKey, err := keyPair.Seal(unwrappedKey)
		if err != nil {
			return nil, err
		}

		var item A

		if err := setStringField(
			&item,
			s.repository.config.GroupField,
			groupID,
		); err != nil {
			return nil, err
		}

		if err := setWrappedKey(&item, wrappedKey); err != nil {
			return nil, err
		}

		result = append(result, item)
	}

	return result, nil
}

func (s *Service[A, R]) Exists(
	ownerID string,
	groupID string,
) (bool, error) {
	ownerID = strings.TrimSpace(ownerID)
	groupID = strings.TrimSpace(groupID)

	if ownerID == "" {
		return false, genericerror.ErrRequired(
			s.repository.config.OwnerLabel + " id",
		)
	}

	if groupID == "" {
		return false, genericerror.ErrRequired("access group id")
	}

	return s.repository.Exists(ownerID, groupID)
}

func (s *Service[A, R]) CountAccessible(
	ownerIDs []string,
	groupID string,
) (int64, error) {
	groupID = strings.TrimSpace(groupID)

	if groupID == "" {
		return 0, genericerror.ErrRequired("access group id")
	}

	normalizedIDs, err := normalizeIDs(
		ownerIDs,
		s.repository.config.OwnerLabel+" id",
	)
	if err != nil {
		return 0, err
	}

	return s.repository.CountAccessible(normalizedIDs, groupID)
}

func (s *Service[A, R]) FindChangeData(
	ownerIDs []string,
	groupID string,
) (map[string]ChangeData[R, A], error) {
	groupID = strings.TrimSpace(groupID)

	if groupID == "" {
		return nil, genericerror.ErrRequired("access group id")
	}

	normalizedIDs, err := normalizeIDs(
		ownerIDs,
		s.repository.config.OwnerLabel+" id",
	)
	if err != nil {
		return nil, err
	}

	return s.repository.FindChangeData(normalizedIDs, groupID)
}
