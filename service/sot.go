package service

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
}

func NewSotService(
	baseService *baseService,
) *SotService {
	return &SotService{
		baseService: baseService,
	}
}

func (s *SotService) SetConfig(serviceDir string) {
	s.serviceDir = &serviceDir
}

func (s *SotService) AllAccessGroup(
	sotID string,
) ([]tacenvaentity.AccessGroup, error) {
	return s.serviceaccessService.AllAccessGroup(sotID)
}

func (s *SotService) create(
	tx *gorm.DB,
	service *entity.Service,
	serviceAccessList []entity.ServiceAccess,
) error {
	groupIDs := make([]string, 0, len(serviceAccessList))
	for _, serviceAccess := range serviceAccessList {
		groupIDs = append(groupIDs, serviceAccess.AccessGroupID)
	}
	service.GroupIDs = groupIDs

	if err := s.repository.Create(tx, service); err != nil {
		return err
	}

	return s.serviceaccessService.Sync(
		tx,
		service.ID,
		serviceAccessList,
	)
}

func (s *SotService) Create(
	authorizedUser *tacenvaentity.User,
	service *entity.Service,
	lastChangeID *string,
) error {
	s.coordinator.BeginWrite()
	defer s.coordinator.EndWrite()

	if err := s.verifyWriterAccess(authorizedUser); err != nil {
		return err
	}

	if service == nil {
		return genericerror.ErrRequired("service")
	}

	if s.serviceDir == nil {
		return genericerror.ErrRequired("service dir")
	}

	publicKeyOfGroups, err := s.serviceaccessService.PublicKeyOfGroups(
		authorizedUser,
		service.GroupIDs,
	)
	if err != nil {
		return err
	}

	unwrappedServiceKey, err := credential.Generate(32)
	if err != nil {
		return err
	}

	serviceAccessList, err := s.serviceaccessService.Generate(
		publicKeyOfGroups,
		[]byte(unwrappedServiceKey),
	)
	if err != nil {
		return err
	}

	return s.repository.db.Transaction(func(tx *gorm.DB) error {
		if err := s.create(tx, service, serviceAccessList); err != nil {
			return err
		}

		environmentDir := filepath.Join(
			*s.serviceDir,
			service.ID,
		)

		if err := s.environmentkeyService.Init(
			environmentDir,
			envKeyFilename,
			unwrappedServiceKey,
		); err != nil {
			return err
		}

		return s.repository.RecordChange(
			tx,
			lastChangeID,
			service.ID,
			tacenvaentity.OperationCreate,
			authorizedUser.AccessUnit.SotID,
			authorizedUser.IdentityKey(),
		)
	})
}

func (s *SotService) update(
	tx *gorm.DB,
	service *entity.Service,
	serviceAccessList []entity.ServiceAccess,
) error {
	if service.ID == "" {
		return genericerror.ErrRequired("service id")
	}

	if service.Name == "" {
		return genericerror.ErrRequired("service name")
	}

	groupIDs := make([]string, 0, len(serviceAccessList))
	for _, serviceAccess := range serviceAccessList {
		groupIDs = append(groupIDs, serviceAccess.AccessGroupID)
	}
	service.GroupIDs = groupIDs

	result := s.repository.Update(tx, service)
	if result.Error != nil {
		return result.Error
	}

	return s.serviceaccessService.Sync(
		tx,
		service.ID,
		serviceAccessList,
	)
}

func (s *SotService) Update(
	authorizedUser *tacenvaentity.User,
	service *entity.Service,
	unwrappedServiceKey []byte,
	lastChangeID *string,
) error {
	s.coordinator.BeginWrite()
	defer s.coordinator.EndWrite()

	if service == nil {
		return genericerror.ErrRequired("service")
	}

	service.ID = strings.TrimSpace(service.ID)
	service.Name = strings.TrimSpace(service.Name)

	if err := s.verifyServiceAccess(authorizedUser, service.ID); err != nil {
		return err
	}

	publicKeyOfGroups, err := s.serviceaccessService.PublicKeyOfGroups(
		authorizedUser,
		service.GroupIDs,
	)
	if err != nil {
		return err
	}

	serviceAccessList, err := s.serviceaccessService.Generate(
		publicKeyOfGroups,
		unwrappedServiceKey,
	)
	if err != nil {
		return err
	}

	return s.repository.db.Transaction(func(tx *gorm.DB) error {
		if err := s.update(tx, service, serviceAccessList); err != nil {
			return err
		}

		return s.repository.RecordChange(
			tx,
			lastChangeID,
			service.ID,
			tacenvaentity.OperationUpdate,
			authorizedUser.AccessUnit.SotID,
			authorizedUser.IdentityKey(),
		)
	})
}

func (s *SotService) delete(
	tx *gorm.DB,
	serviceID string,
) error {
	if err := s.repository.Delete(tx, serviceID); err != nil {
		return err
	}

	environmentDir := filepath.Join(
		*s.serviceDir,
		serviceID,
	)

	return s.environmentkeyService.Destroy(
		environmentDir,
		envKeyFilename,
	)
}

func (s *SotService) Delete(
	authorizedUser *tacenvaentity.User,
	serviceID string,
	sotID string,
	lastChangeID *string,
) error {
	s.coordinator.BeginWrite()
	defer s.coordinator.EndWrite()

	serviceID = strings.TrimSpace(serviceID)

	if err := s.verifyServiceAccess(authorizedUser, serviceID); err != nil {
		return err
	}

	service, err := s.repository.FindByID(serviceID)
	if err != nil {
		return err
	}

	if service == nil {
		return genericerror.ErrRequired("service")
	}

	return s.repository.db.Transaction(func(tx *gorm.DB) error {
		if err := s.delete(tx, service.ID); err != nil {
			return err
		}

		return s.repository.RecordChange(
			tx,
			lastChangeID,
			service.ID,
			tacenvaentity.OperationDelete,
			sotID,
			authorizedUser.IdentityKey(),
		)
	})
}

func (s *SotService) List(
	authorizedUser *tacenvaentity.User,
) ([]entity.Service, error) {
	if authorizedUser == nil {
		return nil, genericerror.ErrRequired("authorized user")
	}

	return s.repository.FindAccessible(
		authorizedUser.AccessUnit.GroupID,
	)
}

func (s *SotService) applyChanges(
	tx *gorm.DB,
	appliedChanges *contract.PendingServiceChange,
) error {
	for _, change := range appliedChanges.SyncChanges {
		serviceID := change.EntityID

		switch change.Operation {
		case tacenvaentity.OperationCreate:
			changeData, exists := appliedChanges.ServiceChangeDataList[contract.ServiceID(serviceID)]
			if !exists {
				continue
			}

			if err := s.create(
				tx,
				&changeData.Service,
				changeData.ServiceAccessList,
			); err != nil {
				return err
			}

		case tacenvaentity.OperationUpdate:
			changeData, exists := appliedChanges.ServiceChangeDataList[contract.ServiceID(serviceID)]
			if !exists {
				continue
			}

			if err := s.update(
				tx,
				&changeData.Service,
				changeData.ServiceAccessList,
			); err != nil {
				return err
			}

		case tacenvaentity.OperationDelete:
			if err := s.delete(tx, serviceID); err != nil {
				return err
			}
		}
	}

	return nil
}

func containsGroupID(
	groupIDs []string,
	target string,
) bool {
	for _, groupID := range groupIDs {
		if groupID == target {
			return true
		}
	}

	return false
}

func (s *SotService) filterAllowedChangesOnly(
	authorizedGroupID string,
	replicaChanges *contract.PendingServiceChange,
) (*contract.PendingServiceChange, error) {
	if replicaChanges == nil {
		return nil, genericerror.ErrRequired("replica change")
	}

	allowedChanges := &contract.PendingServiceChange{
		SyncChanges: make(
			[]tacenvaentity.SyncChange,
			0,
			len(replicaChanges.SyncChanges),
		),
		ServiceChangeDataList: make(
			map[contract.ServiceID]contract.ServiceChangeData,
		),
	}

	seen := make(map[contract.ServiceID]bool, len(replicaChanges.SyncChanges))

	for _, syncChange := range replicaChanges.SyncChanges {
		serviceID := contract.ServiceID(syncChange.EntityID)

		isAllowed, exists := seen[serviceID]
		if !exists {
			switch syncChange.Operation {
			case tacenvaentity.OperationCreate:
				changeData, ok := replicaChanges.ServiceChangeDataList[serviceID]
				if !ok {
					return nil, genericerror.ErrRequired("change data")
				}

				isAllowed = containsGroupID(
					changeData.Service.GroupIDs,
					authorizedGroupID,
				)

			default:
				allowed, err := s.serviceaccessService.Exists(
					syncChange.EntityID,
					authorizedGroupID,
				)
				if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
					return nil, err
				}

				isAllowed = allowed
			}

			seen[serviceID] = isAllowed
		}

		if !isAllowed {
			continue
		}

		allowedChanges.SyncChanges = append(
			allowedChanges.SyncChanges,
			syncChange,
		)

		if changeData, exists := replicaChanges.ServiceChangeDataList[serviceID]; exists {
			allowedChanges.ServiceChangeDataList[serviceID] = changeData
		}
	}

	return allowedChanges, nil
}

func (s *SotService) Sync(
	authorizedUser *tacenvaentity.User,
	replicaChanges *contract.PendingServiceChange,
) (*contract.PendingServiceChange, error) {
	s.coordinator.BeginWrite()
	defer s.coordinator.EndWrite()

	if err := s.verifyWriterAccess(authorizedUser); err != nil {
		return nil, err
	}

	if replicaChanges == nil {
		return nil, genericerror.ErrRequired("replica change")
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
		allowedChanges.ServiceChangeDataList,
		sotChanges.ServiceChangeDataList,
		nil,
	)

	err = s.repository.db.Transaction(func(tx *gorm.DB) error {
		if err := s.applyChanges(
			tx,
			&contract.PendingServiceChange{
				SyncChanges:           appliedChanges,
				ServiceChangeDataList: appliedData,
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
	serviceID string,
) (string, error) {
	if authorizedUser == nil {
		return "", genericerror.ErrRequired("authorized user")
	}

	serviceAccess, err := s.serviceaccessService.Get(
		serviceID,
		authorizedUser.AccessUnit.GroupID,
	)
	if err != nil {
		return "", err
	}

	return serviceAccess.WrappedServiceKey, nil
}

func (s *SotService) GetChangesAfter(
	authorizedUser *tacenvaentity.User,
	changeMetadata *tacenvacontract.ChangeMetadata,
) (*contract.PendingServiceChange, error) {
	if authorizedUser == nil {
		return nil, genericerror.ErrRequired("authorized user")
	}

	changes, err := s.repository.GetChangesAfter(
		authorizedUser.AccessUnit.SotID,
		changeMetadata,
	)
	if err != nil {
		return nil, err
	}

	serviceIDs := make([]string, 0, len(changes))
	seen := make(map[string]struct{}, len(changes))

	for i := range changes {
		id := changes[i].EntityID
		if _, exists := seen[id]; exists {
			continue
		}

		seen[id] = struct{}{}
		serviceIDs = append(serviceIDs, id)
	}

	changeData, err := s.serviceaccessService.FindChangeData(
		serviceIDs,
		authorizedUser.AccessUnit.GroupID,
	)
	if err != nil {
		return nil, err
	}

	serviceChangeDataList := make(
		map[contract.ServiceID]contract.ServiceChangeData,
		len(changeData),
	)

	for serviceID, item := range changeData {
		serviceChangeDataList[serviceID] = contract.ServiceChangeData{
			Service:           item.Resource,
			ServiceAccessList: item.AccessList,
		}
	}

	return &contract.PendingServiceChange{
		SyncChanges:           changes,
		ServiceChangeDataList: serviceChangeDataList,
	}, nil
}

func (s *SotService) GetChangeCount(
	authorizedUser *tacenvaentity.User,
	syncLastChangeID string,
) (*tacenvacontract.ChangeMetadata, error) {
	if authorizedUser == nil {
		return nil, genericerror.ErrRequired("authorized user")
	}

	totalServiceChanges, err := s.repository.GetChangeCount(
		authorizedUser.AccessUnit.SotID,
		syncLastChangeID,
	)
	if err != nil {
		return nil, err
	}

	return &tacenvacontract.ChangeMetadata{
		Count: totalServiceChanges,
	}, nil
}
