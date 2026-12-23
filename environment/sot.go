package environment

import (
	"errors"
	"path/filepath"
	"strings"

	"github.com/tacenva/tacenva-core/genericerror"
	"github.com/tacenva/tacenva-core/sync"
	"github.com/tacenva/tacenva-core/util/credential"
	"github.com/tacenva/tacvars-core/contract"
	"github.com/tacenva/tacvars-core/entity"
	"gorm.io/gorm"

	tacenvacontract "github.com/tacenva/tacenva-core/contract"
	tacenvaentity "github.com/tacenva/tacenva-core/entity"
)

type SotService struct {
	*baseService

	serviceDir *string
	Local      *LocalService
}

func NewSotService(
	baseService *baseService,
) *SotService {
	s := &SotService{
		baseService: baseService,
	}

	s.Local = NewLocalService(
		s.environmentvalueService,
		&s.serviceDir,
	)

	return s
}

func (s *SotService) SetConfig(serviceDir string) {
	s.serviceDir = &serviceDir
}

func (s *SotService) create(
	tx *gorm.DB,
	environment *entity.Environment,
	environmentAccessList []entity.EnvironmentAccess,
) error {
	groupIDs := make([]string, 0, len(environmentAccessList))
	for _, access := range environmentAccessList {
		groupIDs = append(groupIDs, access.AccessGroupID)
	}
	environment.GroupIDs = groupIDs

	if err := s.repository.Create(tx, environment); err != nil {
		return err
	}

	return s.environmentaccessService.Sync(
		tx,
		environment.ID,
		environmentAccessList,
	)
}

func (s *SotService) Create(
	authorizedUser *tacenvaentity.User,
	environment *entity.Environment,
	lastChangeID *string,
) error {
	s.coordinator.BeginWrite()
	defer s.coordinator.EndWrite()

	if err := genericerror.ValidateRequired(map[string]any{
		"environment": environment,
		"service id":  environment.ServiceID,
		"service dir": s.serviceDir,
	}); err != nil {
		return err
	}

	if err := s.verifyWriterAccess(authorizedUser); err != nil {
		return err
	}

	publicKeyOfGroups, err := s.environmentaccessService.PublicKeyOfGroups(
		authorizedUser,
		environment.GroupIDs,
	)
	if err != nil {
		return err
	}

	unwrappedEnvironmentKey, err := credential.Generate(32)
	if err != nil {
		return err
	}

	environmentAccessList, err := s.environmentaccessService.Generate(
		publicKeyOfGroups,
		[]byte(unwrappedEnvironmentKey),
	)
	if err != nil {
		return err
	}

	return s.repository.db.Transaction(func(tx *gorm.DB) error {
		if err := s.create(tx, environment, environmentAccessList); err != nil {
			return err
		}

		environmetDir := filepath.Join(
			*s.serviceDir,
			environment.ServiceID,
		)

		if err := s.environmentvalueService.Init(
			environmetDir,
			environment.ID,
			unwrappedEnvironmentKey,
		); err != nil {
			return err
		}

		return s.repository.RecordChange(
			tx,
			lastChangeID,
			environment.ID,
			tacenvaentity.OperationCreate,
			authorizedUser.AccessUnit.SotID,
			authorizedUser.IdentityKey(),
		)
	})
}

func (s *SotService) update(
	tx *gorm.DB,
	environment *entity.Environment,
	environmentAccessList []entity.EnvironmentAccess,
) error {
	if err := genericerror.ValidateRequired(map[string]any{
		"environment":    environment,
		"environment id": environment.ID,
		"service id":     environment.ServiceID,
		"service dir":    s.serviceDir,
	}); err != nil {
		return err
	}

	groupIDs := make([]string, 0, len(environmentAccessList))
	for _, access := range environmentAccessList {
		groupIDs = append(groupIDs, access.AccessGroupID)
	}
	environment.GroupIDs = groupIDs

	result := s.repository.Update(tx, environment)
	if result.Error != nil {
		return result.Error
	}

	return s.environmentaccessService.Sync(
		tx,
		environment.ID,
		environmentAccessList,
	)
}

func (s *SotService) Update(
	authorizedUser *tacenvaentity.User,
	environment *entity.Environment,
	unwrappedEnvironmentkey []byte,
	lastChangeID *string,
) error {
	s.coordinator.BeginWrite()
	defer s.coordinator.EndWrite()

	if environment == nil {
		return genericerror.ErrRequired("environment")
	}

	environment.ID = strings.TrimSpace(environment.ID)
	environment.Name = strings.TrimSpace(environment.Name)

	if err := s.verifyEnvironmentAccess(authorizedUser, environment.ID); err != nil {
		return err
	}

	publicKeyOfGroups, err := s.environmentaccessService.PublicKeyOfGroups(
		authorizedUser,
		environment.GroupIDs,
	)
	if err != nil {
		return err
	}

	environmentAccessList, err := s.environmentaccessService.Generate(
		publicKeyOfGroups,
		unwrappedEnvironmentkey,
	)
	if err != nil {
		return err
	}

	return s.repository.db.Transaction(func(tx *gorm.DB) error {
		if err := s.update(tx, environment, environmentAccessList); err != nil {
			return err
		}

		return s.repository.RecordChange(
			tx,
			lastChangeID,
			environment.ID,
			tacenvaentity.OperationUpdate,
			authorizedUser.AccessUnit.SotID,
			authorizedUser.IdentityKey(),
		)
	})
}

func (s *SotService) delete(
	tx *gorm.DB,
	serviceID string,
	environmentID string,
) error {
	if err := s.repository.Delete(tx, environmentID); err != nil {
		return err
	}

	if s.serviceDir == nil {
		return genericerror.ErrRequired("service dir")
	}

	environmentDir := filepath.Join(
		*s.serviceDir,
		serviceID,
	)

	return s.environmentvalueService.Destroy(
		environmentDir,
		environmentID,
	)
}

func (s *SotService) Delete(
	authorizedUser *tacenvaentity.User,
	environment *entity.Environment,
	sotID string,
	lastChangeID *string,
) error {
	s.coordinator.BeginWrite()
	defer s.coordinator.EndWrite()

	if err := s.verifyEnvironmentAccess(authorizedUser, environment.ID); err != nil {
		return err
	}

	environment, err := s.repository.FindByID(environment.ID)
	if err != nil {
		return err
	}

	if environment == nil {
		return genericerror.ErrRequired("environment")
	}

	return s.repository.db.Transaction(func(tx *gorm.DB) error {
		if err := s.delete(tx, environment.ServiceID, environment.ID); err != nil {
			return err
		}

		return s.repository.RecordChange(
			tx,
			lastChangeID,
			environment.ID,
			tacenvaentity.OperationDelete,
			sotID,
			authorizedUser.IdentityKey(),
		)
	})
}

func (s *SotService) List(
	authorizedUser *tacenvaentity.User,
) ([]entity.Environment, error) {
	return s.repository.FindAccessible(
		authorizedUser.AccessUnit.GroupID,
	)
}

func (s *SotService) applyChanges(
	tx *gorm.DB,
	appliedChanges *contract.PendingEnvironmentChange,
) error {
	for _, change := range appliedChanges.SyncChanges {
		environmentID := change.EntityID

		changeData, exists := appliedChanges.EnvironmentChangeDataList[contract.EnvironmentID(environmentID)]
		if !exists {
			continue
		}

		environment := changeData.Environment

		switch change.Operation {
		case tacenvaentity.OperationCreate:
			if err := s.create(
				tx,
				&environment,
				changeData.EnvironmentAccessList,
			); err != nil {
				return err
			}

		case tacenvaentity.OperationUpdate:
			if err := s.update(
				tx,
				&environment,
				changeData.EnvironmentAccessList,
			); err != nil {
				return err
			}

		case tacenvaentity.OperationDelete:
			if err := s.delete(tx, environment.ServiceID, environmentID); err != nil {
				return err
			}
		}
	}

	return nil
}

func containsGroupID(groupIDs []string, target string) bool {
	for _, groupID := range groupIDs {
		if groupID == target {
			return true
		}
	}

	return false
}

func (s *SotService) filterAllowedChangesOnly(
	authorizedGroupID string,
	replicaChanges *contract.PendingEnvironmentChange,
) (*contract.PendingEnvironmentChange, error) {
	if replicaChanges == nil {
		return nil, genericerror.ErrRequired("replica change")
	}

	allowedChanges := &contract.PendingEnvironmentChange{
		SyncChanges: make(
			[]tacenvaentity.SyncChange,
			0,
			len(replicaChanges.SyncChanges),
		),
		EnvironmentChangeDataList: make(
			map[contract.EnvironmentID]contract.EnvironmentChangeData,
		),
	}

	seen := make(map[contract.EnvironmentID]bool, len(replicaChanges.SyncChanges))

	for _, syncChange := range replicaChanges.SyncChanges {
		environmentID := contract.EnvironmentID(syncChange.EntityID)

		isAllowed, exists := seen[environmentID]
		if !exists {
			switch syncChange.Operation {
			case tacenvaentity.OperationCreate:
				changeData, ok := replicaChanges.EnvironmentChangeDataList[environmentID]
				if !ok {
					return nil, genericerror.ErrRequired("change data")
				}

				isAllowed = containsGroupID(
					changeData.Environment.GroupIDs,
					authorizedGroupID,
				)

			default:
				allowed, err := s.environmentaccessService.Exists(
					syncChange.EntityID,
					authorizedGroupID,
				)
				if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
					return nil, err
				}

				isAllowed = allowed
			}

			seen[environmentID] = isAllowed
		}

		if !isAllowed {
			continue
		}

		allowedChanges.SyncChanges = append(
			allowedChanges.SyncChanges,
			syncChange,
		)

		if changeData, exists := replicaChanges.EnvironmentChangeDataList[environmentID]; exists {
			allowedChanges.EnvironmentChangeDataList[environmentID] = changeData
		}
	}

	return allowedChanges, nil
}

func (s *SotService) Sync(
	authorizedUser *tacenvaentity.User,
	replicaChanges *contract.PendingEnvironmentChange,
) (*contract.PendingEnvironmentChange, error) {
	s.coordinator.BeginWrite()
	defer s.coordinator.EndWrite()

	if err := s.verifyWriterAccess(authorizedUser); err != nil {
		return nil, err
	}

	allowedChanges, err := s.filterAllowedChangesOnly(
		authorizedUser.AccessUnit.GroupID,
		replicaChanges,
	)
	if err != nil {
		return nil, err
	}

	sotChanges, err := s.GetChangesAfter(
		authorizedUser,
		&replicaChanges.Metadata,
	)
	if err != nil {
		return nil, err
	}

	appliedChanges, appliedData := sync.MergePendingChanges(
		allowedChanges.SyncChanges,
		sotChanges.SyncChanges,
		allowedChanges.EnvironmentChangeDataList,
		sotChanges.EnvironmentChangeDataList,
		nil,
	)

	err = s.repository.db.Transaction(func(tx *gorm.DB) error {
		if err := s.applyChanges(
			tx,
			&contract.PendingEnvironmentChange{
				SyncChanges:               appliedChanges,
				EnvironmentChangeDataList: appliedData,
			},
		); err != nil {
			return err
		}

		return s.repository.InsertSyncChanges(
			tx,
			authorizedUser.AccessUnit.SotID,
			allowedChanges.SyncChanges,
		)
	})
	if err != nil {
		return nil, err
	}

	return allowedChanges, nil
}

func (s *SotService) GetWrappedKey(
	authorizedUser *tacenvaentity.User,
	environmentID string,
) (string, error) {
	access, err := s.environmentaccessService.Get(
		environmentID,
		authorizedUser.AccessUnit.GroupID,
	)
	if err != nil {
		return "", err
	}

	return access.WrappedEnvironmentKey, nil
}

func (s *SotService) GetChangesAfter(
	authorizedUser *tacenvaentity.User,
	changeMetadata *tacenvacontract.ChangeMetadata,
) (*contract.PendingEnvironmentChange, error) {
	changes, err := s.repository.GetChangesAfter(
		authorizedUser.AccessUnit.SotID,
		changeMetadata,
	)
	if err != nil {
		return nil, err
	}

	environmentIDs := make([]string, 0, len(changes))
	seen := make(map[string]struct{}, len(changes))

	for i := range changes {
		id := changes[i].EntityID
		if _, exists := seen[id]; exists {
			continue
		}

		seen[id] = struct{}{}
		environmentIDs = append(environmentIDs, id)
	}

	changeData, err := s.environmentaccessService.FindChangeData(
		environmentIDs,
		authorizedUser.AccessUnit.GroupID,
	)
	if err != nil {
		return nil, err
	}

	environmentChangeDataList := make(
		map[contract.EnvironmentID]contract.EnvironmentChangeData,
		len(changeData),
	)

	for environmentID, item := range changeData {
		environmentChangeDataList[environmentID] = contract.EnvironmentChangeData{
			Environment:           item.Resource,
			EnvironmentAccessList: item.AccessList,
		}
	}

	return &contract.PendingEnvironmentChange{
		SyncChanges:               changes,
		EnvironmentChangeDataList: environmentChangeDataList,
	}, nil
}

func (s *SotService) GetChangeCount(
	authorizedUser *tacenvaentity.User,
	syncLastChangeID string,
) (*tacenvacontract.ChangeMetadata, error) {
	count, err := s.repository.GetChangeCount(
		authorizedUser.AccessUnit.SotID,
		syncLastChangeID,
	)
	if err != nil {
		return nil, err
	}

	return &tacenvacontract.ChangeMetadata{
		Count:    count,
		ChangeID: syncLastChangeID,
	}, nil
}
