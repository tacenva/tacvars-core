package service

import (
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/oklog/ulid/v2"
	"github.com/tacenva/database"
	"github.com/tacenva/tacenva-core/genericerror"
	"github.com/tacenva/tacenva-core/sync"
	"github.com/tacenva/tacenva-core/transactionmanager"
	"github.com/tacenva/tacenva-core/util/credential"
	"github.com/tacenva/tacenva-core/util/keyring"
	"github.com/tacenva/tacvars-core/contract"
	"github.com/tacenva/tacvars-core/entity"
	"gorm.io/gorm"

	tacenvacontract "github.com/tacenva/tacenva-core/contract"
	tacenvaentity "github.com/tacenva/tacenva-core/entity"
)

type ReplicaService struct {
	*baseService

	currentServiceDir *string
	tacenvaDB         *database.DB
	serviceFile       *database.DatabaseFile
	changeBy          string
}

func NewReplicaService(
	baseService *baseService,
) *ReplicaService {
	return &ReplicaService{
		baseService: baseService,
		changeBy:    "local",
	}
}

func (s *ReplicaService) SetConfig(
	serviceDir string,
	masterKey string,
) error {
	db := database.New(serviceDir)

	serviceFile, err := db.File(
		"service",
		masterKey,
		database.FileModeOpenOrCreate,
	)
	if err != nil {
		return err
	}

	s.currentServiceDir = &serviceDir
	s.tacenvaDB = db
	s.serviceFile = serviceFile

	return nil
}

func (s *ReplicaService) Create(
	service *entity.Service,
	sotID string,
	lastChangeID *string,
	keyPairOfAccessGroup *keyring.KeyPair,
) error {
	s.coordinator.BeginWrite()
	defer s.coordinator.EndWrite()

	if service == nil {
		return genericerror.ErrRequired("service")
	}

	if keyPairOfAccessGroup == nil {
		return genericerror.ErrRequired("key pair of access group")
	}

	if s.currentServiceDir == nil {
		return genericerror.ErrRequired("service dir")
	}

	service.Name = strings.TrimSpace(service.Name)
	if service.Name == "" {
		return genericerror.ErrRequired("service name")
	}

	serviceKey, err := credential.Generate(32)
	if err != nil {
		return err
	}

	if service.ID == "" {
		service.ID = ulid.Make().String()
	}

	wrappedServiceKey, err := keyPairOfAccessGroup.Seal([]byte(serviceKey))
	if err != nil {
		return err
	}
	service.WrappedKey = wrappedServiceKey

	err = transactionmanager.Transaction(
		s.repository.db,
		s.serviceFile,
		func(gormTx *gorm.DB, fileTx *database.DatabaseFile) error {
			if err := fileTx.Insert(service).Error; err != nil {
				return err
			}

			return s.repository.RecordChange(
				gormTx,
				lastChangeID,
				service.ID,
				tacenvaentity.OperationCreate,
				sotID,
				s.changeBy,
			)
		},
	)
	if err != nil {
		return err
	}

	environmentDir := filepath.Join(
		*s.currentServiceDir,
		service.ID,
	)

	return s.environmentkeyService.Init(
		environmentDir,
		envKeyFilename,
		serviceKey,
	)
}

func (s *ReplicaService) Update(
	service *entity.Service,
	sotID string,
	lastChangeID *string,
) error {
	s.coordinator.BeginWrite()
	defer s.coordinator.EndWrite()

	if service == nil {
		return genericerror.ErrRequired("service")
	}

	service.ID = strings.TrimSpace(service.ID)
	service.Name = strings.TrimSpace(service.Name)

	if service.ID == "" {
		return genericerror.ErrRequired("service id")
	}

	if service.Name == "" {
		return genericerror.ErrRequired("service name")
	}

	return transactionmanager.Transaction(
		s.repository.db,
		s.serviceFile,
		func(gormTx *gorm.DB, fileTx *database.DatabaseFile) error {
			result := fileTx.Update(service)
			if result.Error != nil {
				return result.Error
			}

			return s.repository.RecordChange(
				gormTx,
				lastChangeID,
				service.ID,
				tacenvaentity.OperationUpdate,
				sotID,
				s.changeBy,
			)
		},
	)
}

func (s *ReplicaService) Delete(
	serviceID string,
	sotID string,
	lastChangeID *string,
) error {
	s.coordinator.BeginWrite()
	defer s.coordinator.EndWrite()

	serviceID = strings.TrimSpace(serviceID)

	if serviceID == "" {
		return genericerror.ErrRequired("service id")
	}

	if s.currentServiceDir == nil {
		return genericerror.ErrRequired("service dir")
	}

	err := transactionmanager.Transaction(
		s.repository.db,
		s.serviceFile,
		func(gormTx *gorm.DB, fileTx *database.DatabaseFile) error {
			if err := fileTx.Delete(serviceID).Error; err != nil {
				return err
			}

			return s.repository.RecordChange(
				gormTx,
				lastChangeID,
				serviceID,
				tacenvaentity.OperationDelete,
				sotID,
				s.changeBy,
			)
		},
	)
	if err != nil {
		return err
	}

	environmentDir := filepath.Join(
		*s.currentServiceDir,
		serviceID,
	)

	return s.environmentkeyService.Destroy(
		environmentDir,
		envKeyFilename,
	)
}

func (s *ReplicaService) List(
	groupID string,
) ([]entity.Service, error) {
	var serviceList []entity.Service

	err := s.serviceFile.FindWhere(
		&serviceList,
		func(data map[string]any) bool {
			groupIDs, ok := data["group_ids"].([]any)
			if !ok {
				return false
			}

			for _, value := range groupIDs {
				id, ok := value.(string)
				if ok && id == groupID {
					return true
				}
			}

			return false
		},
	).Order("ID ASC").Error
	if err != nil {
		return nil, err
	}

	return serviceList, nil
}

func (s *ReplicaService) GetChangesAfter(
	sotID string,
	changeMetadata *tacenvacontract.ChangeMetadata,
) (*contract.PendingServiceChange, error) {
	changes, err := s.repository.GetChangesAfter(
		sotID,
		changeMetadata,
	)
	if err != nil {
		return nil, err
	}

	serviceChangeDataList := make(
		map[contract.ServiceID]contract.ServiceChangeData,
	)

	for _, change := range changes {
		if change.Operation == tacenvaentity.OperationDelete {
			continue
		}

		var serviceFound entity.Service

		err := s.serviceFile.FindFirstWhere(
			&serviceFound,
			func(data map[string]any) bool {
				id, ok := data["id"]
				return ok && id == change.EntityID
			},
		)
		if err != nil {
			if errors.Is(err, database.ErrRecordNotFound) {
				continue
			}
			return nil, err
		}

		serviceID := contract.ServiceID(serviceFound.ID)

		if _, exists := serviceChangeDataList[serviceID]; exists {
			continue
		}

		serviceChangeDataList[serviceID] = contract.ServiceChangeData{
			Service: serviceFound,
		}
	}

	return &contract.PendingServiceChange{
		SyncChanges:           changes,
		ServiceChangeDataList: serviceChangeDataList,
	}, nil
}

func (s *ReplicaService) applyChanges(
	fileTx *database.DatabaseFile,
	replicaAccessGroupID string,
	appliedChanges *contract.PendingServiceChange,
) error {
	setService := func(
		serviceChangeData *contract.ServiceChangeData,
		accessGroupID string,
	) (*entity.Service, error) {
		if len(serviceChangeData.ServiceAccessList) == 0 {
			return nil, nil
		}

		service := serviceChangeData.Service

		for _, accessData := range serviceChangeData.ServiceAccessList {
			if accessData.AccessGroupID != accessGroupID {
				continue
			}

			if accessData.WrappedServiceKey == "" {
				return nil, fmt.Errorf(
					"wrapped service key is empty: serviceID=%s accessGroupID=%s",
					service.ID,
					accessGroupID,
				)
			}

			service.WrappedKey = accessData.WrappedServiceKey
			return &service, nil
		}

		return nil, fmt.Errorf(
			"wrapped service key not found: serviceID=%s accessGroupID=%s",
			service.ID,
			accessGroupID,
		)
	}

	for _, change := range appliedChanges.SyncChanges {
		serviceID := change.EntityID

		switch change.Operation {
		case tacenvaentity.OperationCreate, tacenvaentity.OperationUpdate:
			changeData, exists := appliedChanges.ServiceChangeDataList[contract.ServiceID(serviceID)]
			if !exists {
				continue
			}

			service, err := setService(
				&changeData,
				replicaAccessGroupID,
			)
			if err != nil {
				return err
			}
			if service == nil {
				continue
			}

			if change.Operation == tacenvaentity.OperationCreate {
				if err := fileTx.Insert(service).Error; err != nil {
					return err
				}
				continue
			}

			err = fileTx.Update(service).Error
			if errors.Is(err, database.ErrRecordNotFound) {
				err = fileTx.Insert(service).Error
			}
			if err != nil {
				return err
			}

		case tacenvaentity.OperationDelete:
			if err := fileTx.Delete(serviceID).Error; err != nil {
				if errors.Is(err, database.ErrRecordNotFound) {
					continue
				}
				return err
			}

			if s.currentServiceDir == nil {
				return genericerror.ErrRequired("service dir")
			}

			environmentDir := filepath.Join(
				*s.currentServiceDir,
				serviceID,
			)

			if err := s.environmentkeyService.Destroy(
				environmentDir,
				envKeyFilename,
			); err != nil {
				return err
			}
		}
	}

	return nil
}

func (s *ReplicaService) Sync(
	sotID string,
	replicaAccessGroupID string,
	replicaChanges *contract.PendingServiceChange,
	sotChanges *contract.PendingServiceChange,
) error {
	s.coordinator.BeginWrite()
	defer s.coordinator.EndWrite()

	var sotSyncChanges []tacenvaentity.SyncChange
	var sotChangeData map[contract.ServiceID]contract.ServiceChangeData

	if sotChanges != nil {
		sotSyncChanges = sotChanges.SyncChanges
		sotChangeData = sotChanges.ServiceChangeDataList
	}

	var replicaSyncChanges []tacenvaentity.SyncChange
	var replicaChangeData map[contract.ServiceID]contract.ServiceChangeData

	if replicaChanges != nil {
		replicaSyncChanges = replicaChanges.SyncChanges
		replicaChangeData = replicaChanges.ServiceChangeDataList
	}

	appliedChanges, appliedData := sync.MergePendingChanges(
		sotSyncChanges,
		replicaSyncChanges,
		sotChangeData,
		replicaChangeData,
		func(
			mergedData contract.ServiceChangeData,
			compData contract.ServiceChangeData,
		) bool {
			if slices.Contains(
				compData.Service.GroupIDs,
				replicaAccessGroupID,
			) {
				return slices.Contains(
					mergedData.Service.GroupIDs,
					replicaAccessGroupID,
				)
			}

			return true
		},
	)

	if appliedChanges == nil || appliedData == nil {
		return nil
	}

	return transactionmanager.Transaction(
		s.repository.db,
		s.serviceFile,
		func(gormTx *gorm.DB, fileTx *database.DatabaseFile) error {
			if err := s.applyChanges(
				fileTx,
				replicaAccessGroupID,
				&contract.PendingServiceChange{
					SyncChanges:           appliedChanges,
					ServiceChangeDataList: appliedData,
				},
			); err != nil {
				return err
			}

			return s.repository.InsertSyncChanges(
				gormTx,
				sotID,
				sotSyncChanges,
			)
		},
	)
}

func (s *ReplicaService) GetWrappedKey(
	serviceID string,
) (string, error) {
	var serviceFound entity.Service

	err := s.serviceFile.FindFirstWhere(
		&serviceFound,
		func(data map[string]any) bool {
			id, ok := data["id"]
			return ok && id == serviceID
		},
	)
	if err != nil {
		return "", err
	}

	return serviceFound.WrappedKey, nil
}

func (s *ReplicaService) GetRecordBlob(
	serviceID string,
) ([]byte, error) {
	return s.tacenvaDB.ReadMetadataOnly(serviceID)
}

func (s *ReplicaService) GetChangeCount(
	sotID string,
	syncLastChangeID string,
) (*tacenvacontract.ChangeMetadata, error) {
	totalServiceChanges, err := s.repository.GetChangeCount(
		sotID,
		syncLastChangeID,
	)
	if err != nil {
		return nil, err
	}

	return &tacenvacontract.ChangeMetadata{
		Count:    totalServiceChanges,
		ChangeID: syncLastChangeID,
	}, nil
}
