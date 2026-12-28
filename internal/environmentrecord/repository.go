package environmentrecord

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"syscall"

	"github.com/tacenva/database"
	"github.com/tacenva/tacenva-core/sync"
	"github.com/tacenva/tacenva-core/transactionmanager"
	"github.com/tacenva/tacvars-core/contract"
	"gorm.io/gorm"

	tacenvacontract "github.com/tacenva/tacenva-core/contract"
	tacenvaentity "github.com/tacenva/tacenva-core/entity"
)

type Repository struct {
	config      Config
	syncService *sync.Service
	db          *gorm.DB
}

func NewRepository(
	db *gorm.DB,
	syncService *sync.Service,
	config Config,
) (*Repository, error) {
	if err := config.Validate(); err != nil {
		return nil, err
	}

	return &Repository{
		config:      config,
		db:          db,
		syncService: syncService,
	}, nil
}

func (r *Repository) Transaction(
	fn func(tx *gorm.DB) error,
) error {
	return r.db.Transaction(fn)
}

// func (r *Repository) IsAllowedToChange(
// 	refID string,
// 	groupID string,
// ) (bool, error) {
// 	tableName := r.db.NamingStrategy.TableName(
// 		r.config.AggregateTableName,
// 	)

// 	var count int64

// 	query := fmt.Sprintf(`
// 		SELECT COUNT(*)
// 		FROM %s
// 		WHERE %s.id = ?
// 		AND EXISTS (
// 			SELECT 1
// 			FROM json_each(
// 				CASE
// 					WHEN json_valid(%s.group_ids)
// 					THEN %s.group_ids
// 					ELSE '[]'
// 				END
// 			)
// 			WHERE json_each.value = ?
// 		)
// 	`, tableName, tableName, tableName, tableName)

// 	err := r.db.Raw(
// 		query,
// 		refID,
// 		groupID,
// 	).Scan(&count).Error

// 	if err != nil {
// 		return false, err
// 	}

// 	return count > 0, nil
// }

func (r *Repository) GetEntityName(
	serviceID string,
) string {
	return r.config.GetEntityName(serviceID)
}

func (r *Repository) Destroy(
	environmentDir string,
	recordFilename string,
) error {
	recordFilename = strings.TrimSpace(recordFilename)

	if recordFilename == "" {
		return r.config.ErrServiceIDEmpty
	}

	db := database.New(environmentDir)

	if err := db.Destroy(recordFilename); err != nil &&
		!errors.Is(err, database.ErrFileNotFound) {
		return err
	}

	if err := os.Remove(environmentDir); err != nil &&
		!errors.Is(err, os.ErrNotExist) &&
		!errors.Is(err, syscall.ENOTEMPTY) {
		return fmt.Errorf(
			"remove empty environment directory: %w",
			err,
		)
	}

	return nil
}

func (r *Repository) GetChangesAfter(
	environmentDir string,
	serviceID string,
	recordFilename string,
	sotID string,
	changeMetadata *tacenvacontract.ChangeMetadata,
	entityParts ...string,
) (*contract.EnvironmentRecordChange, error) {
	if serviceID == "" {
		return nil, r.config.ErrServiceIDEmpty
	}

	changes, err := r.syncService.GetChangesAfter(
		sotID,
		r.config.GetEntityName(serviceID, entityParts...),
		changeMetadata,
	)
	if err != nil {
		return nil, err
	}

	db := database.New(environmentDir)

	fileDB, err := db.NewRawFile(recordFilename)
	if err != nil {
		return nil, err
	}

	encryptedRecords := make(
		map[string][]byte,
		len(changes),
	)

	for _, change := range changes {
		recordID := change.EntityID
		if recordID == "" {
			return nil, fmt.Errorf(
				"pending change %s has empty entity_id",
				change.ID,
			)
		}

		if _, exists := encryptedRecords[recordID]; exists {
			continue
		}

		record, err := fileDB.FindRaw(recordID)
		if err != nil {
			if errors.Is(err, database.ErrRecordNotFound) {
				continue
			}
			return nil, err
		}

		encryptedRecords[recordID] = record
	}

	// debug.LogJSON("sync changes", changes)
	// debug.LogJSON("encrypted records", encryptedRecords)

	return &contract.EnvironmentRecordChange{
		SyncChanges:      changes,
		EncryptedRecords: encryptedRecords,
	}, nil
}

func (r *Repository) applyChange(
	fileTx *database.DatabaseFile,
	recordChange *contract.EnvironmentRecordChange,
) error {
	if recordChange == nil {
		return nil
	}

	for _, change := range recordChange.SyncChanges {
		recordID := change.EntityID
		encryptedRecord := recordChange.EncryptedRecords[recordID]

		switch change.Operation {
		case tacenvaentity.OperationCreate:
			if err := fileTx.InsertRaw(
				&recordID,
				encryptedRecord,
			); err != nil {
				return err
			}

		case tacenvaentity.OperationUpdate:
			if err := fileTx.UpdateRaw(
				recordID,
				encryptedRecord,
			); err != nil {
				if !errors.Is(err, database.ErrRecordNotFound) {
					return err
				}
			}

		case tacenvaentity.OperationDelete:
			if err := fileTx.DeleteRaw(recordID); err != nil {
				if !errors.Is(err, database.ErrRecordNotFound) {
					return err
				}
			}
		}
	}

	return nil
}

func (r *Repository) GetChangeCount(
	sotID string,
	serviceID string,
	startID string,
	entityParts ...string,
) (int64, error) {
	return r.syncService.GetChangeCount(
		sotID,
		r.config.GetEntityName(serviceID, entityParts...),
		startID,
	)
}

func (r *Repository) RecordChange(
	tx *gorm.DB,
	syncChangeID *string,
	entityName string,
	entityID string,
	operation tacenvaentity.SyncOperation,
	sotID string,
	changedBy string,
) error {
	return r.syncService.RecordChange(
		tx,
		syncChangeID,
		entityName,
		entityID,
		operation,
		sotID,
		changedBy,
	)
}

func (r *Repository) GetSyncLatestChangeId(
	sotID string,
	serviceID string,
	entityParts ...string,
) (string, error) {
	state, err := r.syncService.GetSyncState(
		sotID,
		r.config.GetEntityName(serviceID, entityParts...),
	)
	if err != nil {
		return "", err
	}

	return state.LastChangeID, nil
}

func (r *Repository) mergePendingChanges(
	base *contract.EnvironmentRecordChange,
	comp *contract.EnvironmentRecordChange,
) *contract.EnvironmentRecordChange {
	if base == nil {
		return nil
	}

	var compChanges []tacenvaentity.SyncChange
	var compData map[string][]byte

	if comp != nil {
		compChanges = comp.SyncChanges
		compData = comp.EncryptedRecords
	}

	changes, data := sync.MergePendingChanges(
		base.SyncChanges,
		compChanges,
		base.EncryptedRecords,
		compData,
		nil,
	)

	return &contract.EnvironmentRecordChange{
		SyncChanges:      changes,
		EncryptedRecords: data,
	}
}

func (r *Repository) insertSyncChanges(
	tx *gorm.DB,
	sotID string,
	serviceID string,
	changes []tacenvaentity.SyncChange,
	entityParts ...string,
) error {
	return r.syncService.InsertSyncChanges(
		tx,
		sotID,
		r.config.GetEntityName(serviceID, entityParts...),
		changes,
	)
}

func (r *Repository) SyncOnReplica(
	environmentDir string,
	sotID string,
	serviceID string,
	recordFilename string,
	changeBase *contract.EnvironmentRecordChange,
	changeComp *contract.EnvironmentRecordChange,
	entityParts ...string,
) error {
	appliedChanges := r.mergePendingChanges(
		changeBase,
		changeComp,
	)

	if appliedChanges == nil {
		return nil
	}

	db := database.New(environmentDir)

	environmentFile, err := db.NewRawFile(recordFilename)
	if err != nil {
		return err
	}

	// debug.LogJSON("change base", changeBase)

	return transactionmanager.Transaction(
		r.db,
		environmentFile,
		func(gormTx *gorm.DB, fileTx *database.DatabaseFile) error {
			if err := r.applyChange(
				fileTx,
				appliedChanges,
			); err != nil {
				return err
			}

			return r.insertSyncChanges(
				gormTx,
				sotID,
				serviceID,
				changeBase.SyncChanges,
				entityParts...,
			)
		},
	)
}

func (r *Repository) SetSyncStateToBeLatest(
	sotID string,
	serviceID string,
	entityParts ...string,
) error {
	return r.syncService.Transaction(func(tx *gorm.DB) error {
		return r.syncService.SetSyncStateToBeLatest(
			tx,
			sotID,
			r.config.GetEntityName(serviceID, entityParts...),
		)
	})
}

func (r *Repository) SyncOnSot(
	authorizer *tacenvaentity.User,
	environmentDir string,
	sotID string,
	serviceID string,
	recordFilename string,
	changeMetadata *tacenvacontract.ChangeMetadata,
	replicaChanges *contract.EnvironmentRecordChange,
	entityParts ...string,
) error {
	if authorizer == nil {
		return errors.New("auth is required")
	}

	// isAllowed, err := r.IsAllowedToChange(
	// 	serviceID,
	// 	authorizer.AccessUnit.GroupID,
	// )
	// if err != nil {
	// 	return err
	// }
	// if !isAllowed {
	// 	return r.config.ErrForbidden
	// }

	sotChanges, err := r.GetChangesAfter(
		environmentDir,
		serviceID,
		recordFilename,
		sotID,
		changeMetadata,
		entityParts...,
	)
	if err != nil {
		return err
	}

	appliedChanges := r.mergePendingChanges(
		replicaChanges,
		sotChanges,
	)
	if appliedChanges == nil {
		return nil
	}

	db := database.New(environmentDir)

	recordFile, err := db.NewRawFile(recordFilename)
	if err != nil {
		return err
	}

	return transactionmanager.Transaction(
		r.db,
		recordFile,
		func(gormTx *gorm.DB, fileTx *database.DatabaseFile) error {
			if err := r.applyChange(
				fileTx,
				appliedChanges,
			); err != nil {
				return err
			}

			if replicaChanges == nil {
				return nil
			}

			for i := range replicaChanges.SyncChanges {
				replicaChanges.SyncChanges[i].ChangedBy =
					authorizer.IdentityKey()
			}

			return r.insertSyncChanges(
				gormTx,
				sotID,
				serviceID,
				replicaChanges.SyncChanges,
				entityParts...,
			)
		},
	)
}
