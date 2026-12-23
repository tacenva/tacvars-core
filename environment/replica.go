package environment

import (
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/oklog/ulid/v2"
	"github.com/tacenva/database"
	tacenvacontract "github.com/tacenva/tacenva-core/contract"
	tacenvaentity "github.com/tacenva/tacenva-core/entity"
	"github.com/tacenva/tacenva-core/genericerror"
	"github.com/tacenva/tacenva-core/sync"
	"github.com/tacenva/tacenva-core/transactionmanager"
	"github.com/tacenva/tacenva-core/util/credential"
	"github.com/tacenva/tacenva-core/util/keyring"
	"github.com/tacenva/tacvars-core/contract"
	"github.com/tacenva/tacvars-core/entity"
	"gorm.io/gorm"
)

type ReplicaService struct {
	*baseService
	serviceDir      *string
	tacenvaDB       *database.DB
	environmentFile *database.DatabaseFile
	changeBy        string

	Local *LocalService
}

func NewReplicaService(
	baseService *baseService,
) *ReplicaService {
	s := &ReplicaService{
		baseService: baseService,
		changeBy:    "local",
	}

	s.Local = NewLocalService(
		s.environmentvalueService,
		&s.serviceDir,
	)

	return s
}

func (s *ReplicaService) SetConfig(
	serviceDir string,
	masterKey string,
) error {
	db := database.New(serviceDir)

	environmentFile, err := db.File(
		"environment",
		masterKey,
		database.FileModeOpenOrCreate,
	)
	if err != nil {
		return err
	}

	s.serviceDir = &serviceDir
	s.tacenvaDB = db
	s.environmentFile = environmentFile

	return nil
}

func (s *ReplicaService) Create(
	environment *entity.Environment,
	sotID string,
	lastChangeID *string,
	keyPairOfAccessGroup *keyring.KeyPair,
) error {
	s.coordinator.BeginWrite()
	defer s.coordinator.EndWrite()

	if environment == nil {
		return genericerror.ErrRequired("environment")
	}

	if keyPairOfAccessGroup == nil {
		return genericerror.ErrRequired("access group key pair")
	}

	environment.Name = strings.TrimSpace(environment.Name)
	if environment.Name == "" {
		return genericerror.ErrRequired("environment name")
	}

	environmentKey, err := credential.Generate(32)
	if err != nil {
		return err
	}

	if environment.ID == "" {
		environment.ID = ulid.Make().String()
	}

	wrappedEnvironmentKey, err := keyPairOfAccessGroup.Seal([]byte(environmentKey))
	if err != nil {
		return err
	}
	environment.WrappedKey = wrappedEnvironmentKey

	err = transactionmanager.Transaction(
		s.repository.db,
		s.environmentFile,
		func(gormTx *gorm.DB, fileTx *database.DatabaseFile) error {
			if err := fileTx.Insert(environment).Error; err != nil {
				return err
			}

			return s.repository.RecordChange(
				gormTx,
				lastChangeID,
				environment.ID,
				tacenvaentity.OperationCreate,
				sotID,
				s.changeBy,
			)
		},
	)
	if err != nil {
		return err
	}

	if s.serviceDir == nil {
		return genericerror.ErrRequired("service dir")
	}

	environmentDir := filepath.Join(
		*s.serviceDir,
		environment.ServiceID,
	)

	return s.environmentvalueService.Init(
		environmentDir,
		environment.ID,
		environmentKey,
	)
}

func (s *ReplicaService) Update(
	environment *entity.Environment,
	sotID string,
	lastChangeID *string,
) error {
	s.coordinator.BeginWrite()
	defer s.coordinator.EndWrite()

	if environment == nil {
		return genericerror.ErrRequired("environment")
	}

	environment.ID = strings.TrimSpace(environment.ID)
	environment.Name = strings.TrimSpace(environment.Name)

	if environment.ID == "" {
		return genericerror.ErrRequired("environment id")
	}

	if environment.Name == "" {
		return genericerror.ErrRequired("environment name")
	}

	return transactionmanager.Transaction(
		s.repository.db,
		s.environmentFile,
		func(gormTx *gorm.DB, fileTx *database.DatabaseFile) error {
			if err := fileTx.Update(environment).Error; err != nil {
				return err
			}

			return s.repository.RecordChange(
				gormTx,
				lastChangeID,
				environment.ID,
				tacenvaentity.OperationUpdate,
				sotID,
				s.changeBy,
			)
		},
	)
}

func (s *ReplicaService) Delete(
	environment *entity.Environment,
	sotID string,
	lastChangeID *string,
) error {
	s.coordinator.BeginWrite()
	defer s.coordinator.EndWrite()

	if err := genericerror.ValidateRequired(map[string]any{
		"environment":    environment,
		"environment id": environment.ID,
		"service id":     environment.ServiceID,
	}); err != nil {
		return err
	}

	err := transactionmanager.Transaction(
		s.repository.db,
		s.environmentFile,
		func(gormTx *gorm.DB, fileTx *database.DatabaseFile) error {
			if err := fileTx.Delete(environment.ID).Error; err != nil {
				return err
			}

			return s.repository.RecordChange(
				gormTx,
				lastChangeID,
				environment.ID,
				tacenvaentity.OperationDelete,
				sotID,
				s.changeBy,
			)
		},
	)
	if err != nil {
		return err
	}

	if s.serviceDir == nil {
		return genericerror.ErrRequired("service dir")
	}

	environmentDir := filepath.Join(
		*s.serviceDir,
		environment.ServiceID,
	)

	return s.environmentvalueService.Destroy(
		environmentDir,
		environment.ID,
	)
}

func (s *ReplicaService) List(
	groupID string,
) ([]entity.Environment, error) {
	var environmentList []entity.Environment

	err := s.environmentFile.FindWhere(
		&environmentList,
		func(m map[string]any) bool {
			groupIDs, ok := m["group_ids"].([]any)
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

	return environmentList, nil
}

func (s *ReplicaService) GetChangesAfter(
	sotID string,
	changeMetadata *tacenvacontract.ChangeMetadata,
) (*contract.PendingEnvironmentChange, error) {
	changes, err := s.repository.GetChangesAfter(
		sotID,
		changeMetadata,
	)
	if err != nil {
		return nil, err
	}

	environmentChangeDataList := make(
		map[contract.EnvironmentID]contract.EnvironmentChangeData,
	)

	for _, change := range changes {
		if change.Operation == tacenvaentity.OperationDelete {
			continue
		}

		var environmentFound entity.Environment

		err := s.environmentFile.FindFirstWhere(
			&environmentFound,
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

		environmentID := contract.EnvironmentID(environmentFound.ID)
		if _, exists := environmentChangeDataList[environmentID]; exists {
			continue
		}

		environmentChangeDataList[environmentID] = contract.EnvironmentChangeData{
			Environment: environmentFound,
		}
	}

	return &contract.PendingEnvironmentChange{
		SyncChanges:               changes,
		EnvironmentChangeDataList: environmentChangeDataList,
	}, nil
}

func (s *ReplicaService) applyChanges(
	fileTx *database.DatabaseFile,
	replicaAccessGroupID string,
	appliedChanges *contract.PendingEnvironmentChange,
) error {
	if s.serviceDir == nil {
		return genericerror.ErrRequired("service dir")
	}

	for _, change := range appliedChanges.SyncChanges {
		environmentID := change.EntityID

		changeData, exists := appliedChanges.EnvironmentChangeDataList[contract.EnvironmentID(environmentID)]
		if !exists {
			continue
		}

		if len(changeData.EnvironmentAccessList) == 0 {
			continue
		}

		environment := changeData.Environment
		switch change.Operation {
		case tacenvaentity.OperationCreate, tacenvaentity.OperationUpdate:
			found := false
			for _, access := range changeData.EnvironmentAccessList {
				if access.AccessGroupID != replicaAccessGroupID {
					continue
				}

				if access.WrappedEnvironmentKey == "" {
					return fmt.Errorf(
						"wrapped environment key is empty: environmentID=%s accessGroupID=%s",
						environment.ID,
						replicaAccessGroupID,
					)
				}

				environment.WrappedKey = access.WrappedEnvironmentKey
				found = true
				break
			}

			if !found {
				return fmt.Errorf(
					"wrapped environment key not found: environmentID=%s accessGroupID=%s",
					environment.ID,
					replicaAccessGroupID,
				)
			}

			if change.Operation == tacenvaentity.OperationCreate {
				if err := fileTx.Insert(&environment).Error; err != nil {
					return err
				}
				continue
			}

			err := fileTx.Update(&environment).Error
			if errors.Is(err, database.ErrRecordNotFound) {
				err = fileTx.Insert(&environment).Error
			}
			if err != nil {
				return err
			}

		case tacenvaentity.OperationDelete:
			if err := fileTx.Delete(environmentID).Error; err != nil {
				if errors.Is(err, database.ErrRecordNotFound) {
					continue
				}
				return err
			}

			environmentDir := filepath.Join(
				*s.serviceDir,
				environment.ServiceID,
			)

			if err := s.environmentvalueService.Destroy(
				environmentDir,
				environmentID,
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
	replicaChanges *contract.PendingEnvironmentChange,
	sotChanges *contract.PendingEnvironmentChange,
) error {
	s.coordinator.BeginWrite()
	defer s.coordinator.EndWrite()

	var sotSyncChanges []tacenvaentity.SyncChange
	var sotChangeData map[contract.EnvironmentID]contract.EnvironmentChangeData

	if sotChanges != nil {
		sotSyncChanges = sotChanges.SyncChanges
		sotChangeData = sotChanges.EnvironmentChangeDataList
	}

	var replicaSyncChanges []tacenvaentity.SyncChange
	var replicaChangeData map[contract.EnvironmentID]contract.EnvironmentChangeData

	if replicaChanges != nil {
		replicaSyncChanges = replicaChanges.SyncChanges
		replicaChangeData = replicaChanges.EnvironmentChangeDataList
	}

	appliedChanges, appliedData := sync.MergePendingChanges(
		sotSyncChanges,
		replicaSyncChanges,
		sotChangeData,
		replicaChangeData,
		func(
			mergedData contract.EnvironmentChangeData,
			compData contract.EnvironmentChangeData,
		) bool {
			if slices.Contains(compData.Environment.GroupIDs, replicaAccessGroupID) {
				return slices.Contains(
					mergedData.Environment.GroupIDs,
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
		s.environmentFile,
		func(gormTx *gorm.DB, fileTx *database.DatabaseFile) error {
			if err := s.applyChanges(
				fileTx,
				replicaAccessGroupID,
				&contract.PendingEnvironmentChange{
					SyncChanges:               appliedChanges,
					EnvironmentChangeDataList: appliedData,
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
	environmentID string,
) (string, error) {
	var environmentFound entity.Environment

	err := s.environmentFile.FindFirstWhere(
		&environmentFound,
		func(data map[string]any) bool {
			id, ok := data["id"]
			return ok && id == environmentID
		},
	)
	if err != nil {
		return "", err
	}

	return environmentFound.WrappedKey, nil
}

func (s *ReplicaService) GetRecordBlob(
	environmentID string,
) ([]byte, error) {
	return s.tacenvaDB.ReadMetadataOnly(environmentID)
}

func (s *ReplicaService) GetChangeCount(
	sotID string,
	syncLastChangeID string,
) (*tacenvacontract.ChangeMetadata, error) {
	count, err := s.repository.GetChangeCount(
		sotID,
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
