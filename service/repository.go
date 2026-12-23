package service

import (
	"encoding/json"

	tacenvacontract "github.com/tacenva/tacenva-core/contract"
	tacenvaentity "github.com/tacenva/tacenva-core/entity"
	"github.com/tacenva/tacenva-core/sync"
	"github.com/tacenva/tacvars-core/entity"
	"gorm.io/gorm"
)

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
	service *entity.Service,
) error {
	return tx.Create(service).Error
}

func (r *repository) FindByID(
	id string,
) (*entity.Service, error) {
	var service entity.Service

	err := r.db.
		Where("id = ?", id).
		First(&service).
		Error
	if err != nil {
		return nil, err
	}

	return &service, nil
}

func (r *repository) FindAccessible(
	groupID string,
) ([]entity.Service, error) {
	type serviceResult struct {
		entity.Service
		WrappedKey string `gorm:"column:wrapped_key"`
	}

	var results []serviceResult

	err := r.db.
		Model(&entity.Service{}).
		Select(`
			services.*,
			service_accesses.wrapped_service_key AS wrapped_key
		`).
		Joins(`
			LEFT JOIN service_accesses
				ON service_accesses.service_id = services.id
				AND service_accesses.access_group_id = ?
		`, groupID).
		Where(`
			EXISTS (
				SELECT 1
				FROM json_each(
					CASE
						WHEN json_valid(services.group_ids)
						THEN services.group_ids
						ELSE '[]'
					END
				)
				WHERE json_each.value = ?
			)
		`, groupID).
		Order("services.id ASC").
		Scan(&results).
		Error
	if err != nil {
		return nil, err
	}

	services := make([]entity.Service, len(results))
	for i, result := range results {
		services[i] = result.Service
		services[i].WrappedKey = result.WrappedKey
	}

	return services, nil
}

func (r *repository) Update(
	tx *gorm.DB,
	service *entity.Service,
) *gorm.DB {
	groupIDsJSON, err := json.Marshal(service.GroupIDs)
	if err != nil {
		return &gorm.DB{Error: err}
	}

	return tx.
		Model(&entity.Service{}).
		Where("id = ?", service.ID).
		Updates(map[string]interface{}{
			"name":      service.Name,
			"group_ids": string(groupIDsJSON),
		})
}

func (r *repository) Delete(
	tx *gorm.DB,
	id string,
) error {
	return tx.
		Where("id = ?", id).
		Delete(&entity.Service{}).
		Error
}

// Sync operations

func (r *repository) GetChangesAfter(
	sotID string,
	changeMetadata *tacenvacontract.ChangeMetadata,
) ([]tacenvaentity.SyncChange, error) {
	return r.syncService.GetChangesAfter(
		sotID,
		syncEntityService,
		changeMetadata,
	)
}

func (r *repository) GetChangeCount(
	sotID string,
	lastChangeID string,
) (int64, error) {
	return r.syncService.GetChangeCount(
		sotID,
		syncEntityService,
		lastChangeID,
	)
}

func (r *repository) GetSyncLatestChangeID(
	sotID string,
) (string, error) {
	state, err := r.syncService.GetSyncState(
		sotID,
		syncEntityService,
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
		syncEntityService,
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
		syncEntityService,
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
		syncEntityService,
	)
}

func (r *repository) DeleteSyncByEntityPrefix(
	sotID string,
) error {
	return r.syncService.DeleteByEntityPrefix(
		sotID,
		syncEntityService,
	)
}
