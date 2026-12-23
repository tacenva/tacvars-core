package environment

import (
	"encoding/json"

	tacenvacontract "github.com/tacenva/tacenva-core/contract"
	tacenvaentity "github.com/tacenva/tacenva-core/entity"
	"github.com/tacenva/tacenva-core/sync"
	"github.com/tacenva/tacvars-core/entity"
	"gorm.io/gorm"
)

const syncEntityEnvironment = "environment"

type repository struct {
	db          *gorm.DB
	syncService *sync.Service
}

func NewRepository(
	db *gorm.DB,
	syncService *sync.Service,
) *repository {
	return &repository{
		db:          db,
		syncService: syncService,
	}
}

func (r *repository) Create(
	tx *gorm.DB,
	environment *entity.Environment,
) error {
	return tx.Create(environment).Error
}

func (r *repository) FindByID(
	id string,
) (*entity.Environment, error) {
	var environment entity.Environment

	err := r.db.
		Where("id = ?", id).
		First(&environment).
		Error
	if err != nil {
		return nil, err
	}

	return &environment, nil
}

func (r *repository) FindAccessible(
	groupID string,
) ([]entity.Environment, error) {
	type environmentResult struct {
		entity.Environment
		WrappedKey string `gorm:"column:wrapped_key"`
	}

	var results []environmentResult

	err := r.db.
		Model(&entity.Environment{}).
		Select(`
			environments.*,
			environment_accesses.wrapped_environment_key AS wrapped_key
		`).
		Joins(`
			LEFT JOIN environment_accesses
				ON environment_accesses.environment_id = environments.id
				AND environment_accesses.access_group_id = ?
		`, groupID).
		Where(`
			EXISTS (
				SELECT 1
				FROM json_each(
					CASE
						WHEN json_valid(environments.group_ids)
						THEN environments.group_ids
						ELSE '[]'
					END
				)
				WHERE json_each.value = ?
			)
		`, groupID).
		Order("environments.id ASC").
		Scan(&results).
		Error
	if err != nil {
		return nil, err
	}

	environments := make([]entity.Environment, len(results))
	for i, result := range results {
		environments[i] = result.Environment
		environments[i].WrappedKey = result.WrappedKey
	}

	return environments, nil
}

func (r *repository) Update(
	tx *gorm.DB,
	environment *entity.Environment,
) *gorm.DB {
	groupIDsJSON, err := json.Marshal(environment.GroupIDs)
	if err != nil {
		return &gorm.DB{Error: err}
	}

	return tx.
		Model(&entity.Environment{}).
		Where("id = ?", environment.ID).
		Updates(map[string]interface{}{
			"name":      environment.Name,
			"group_ids": string(groupIDsJSON),
		})
}

func (r *repository) Delete(
	tx *gorm.DB,
	id string,
) error {
	return tx.
		Where("id = ?", id).
		Delete(&entity.Environment{}).
		Error
}

func (r *repository) GetChangesAfter(
	sotID string,
	changeMetadata *tacenvacontract.ChangeMetadata,
) ([]tacenvaentity.SyncChange, error) {
	return r.syncService.GetChangesAfter(
		sotID,
		syncEntityEnvironment,
		changeMetadata,
	)
}

func (r *repository) GetChangeCount(
	sotID string,
	lastChangeID string,
) (int64, error) {
	return r.syncService.GetChangeCount(
		sotID,
		syncEntityEnvironment,
		lastChangeID,
	)
}

func (r *repository) GetSyncLatestChangeID(
	sotID string,
) (string, error) {
	state, err := r.syncService.GetSyncState(
		sotID,
		syncEntityEnvironment,
	)
	if err != nil {
		return "", err
	}

	return state.LastChangeID, nil
}

func (r *repository) RecordChange(
	tx *gorm.DB,
	lastChangeID *string,
	entityID string,
	operation tacenvaentity.SyncOperation,
	sotID string,
	identityKey string,
) error {
	return r.syncService.RecordChange(
		tx,
		lastChangeID,
		syncEntityEnvironment,
		entityID,
		operation,
		sotID,
		identityKey,
	)
}

func (r *repository) InsertSyncChanges(
	tx *gorm.DB,
	sotID string,
	changes []tacenvaentity.SyncChange,
) error {
	return r.syncService.InsertSyncChanges(
		tx,
		sotID,
		syncEntityEnvironment,
		changes,
	)
}

func (r *repository) SetSyncStateToBeLatest(
	tx *gorm.DB,
	sotID string,
) error {
	return r.syncService.SetSyncStateToBeLatest(
		tx,
		sotID,
		syncEntityEnvironment,
	)
}

func (r *repository) DeleteSyncByEntityPrefix(
	sotID string,
) error {
	return r.syncService.DeleteByEntityPrefix(
		sotID,
		syncEntityEnvironment,
	)
}
