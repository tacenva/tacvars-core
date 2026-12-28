package groupaccess

import (
	"gorm.io/gorm"
)

type ChangeData[R any, A any] struct {
	Resource   R
	AccessList []A
}

type Repository[A any, R any] struct {
	db     *gorm.DB
	config Config[A, R]
}

func NewRepository[A any, R any](
	db *gorm.DB,
	config Config[A, R],
) *Repository[A, R] {
	return &Repository[A, R]{
		db:     db,
		config: config,
	}
}

func (r *Repository[A, R]) CreateBulk(
	tx *gorm.DB,
	items []A,
) error {
	if len(items) == 0 {
		return nil
	}

	return tx.CreateInBatches(items, 100).Error
}

func (r *Repository[A, R]) DeleteBulk(
	tx *gorm.DB,
	ownerID string,
	groupIDs []string,
) error {
	if len(groupIDs) == 0 {
		return nil
	}

	return tx.
		Where(
			r.config.OwnerColumn+" = ? AND "+r.config.GroupColumn+" IN ?",
			ownerID,
			groupIDs,
		).
		Delete(&r.config.AccessModel).
		Error
}

func (r *Repository[A, R]) FindByOwner(
	tx *gorm.DB,
	ownerID string,
) ([]A, error) {
	var result []A

	err := tx.
		Model(&r.config.AccessModel).
		Where(r.config.OwnerColumn+" = ?", ownerID).
		Find(&result).
		Error

	return result, err
}

func (r *Repository[A, R]) FindByOwnerAndGroup(
	ownerID string,
	groupID string,
) (*A, error) {
	var result A

	err := r.db.
		Model(&r.config.AccessModel).
		Where(
			r.config.OwnerColumn+" = ? AND "+r.config.GroupColumn+" = ?",
			ownerID,
			groupID,
		).
		First(&result).
		Error

	if err != nil {
		return nil, err
	}

	return &result, nil
}

func (r *Repository[A, R]) Exists(
	ownerID string,
	groupID string,
) (bool, error) {
	var count int64

	err := r.db.Debug().
		Model(&r.config.AccessModel).
		Where(
			r.config.OwnerColumn+" = ? AND "+r.config.GroupColumn+" = ?",
			ownerID,
			groupID,
		).
		Count(&count).
		Error

	// fmt.Printf(
	// 	"Exists debug: ownerID=%s, groupID=%s, count=%d, err=%v\n",
	// 	ownerID,
	// 	groupID,
	// 	count,
	// 	err,
	// )

	return count > 0, err
}

func (r *Repository[A, R]) CountAccessible(
	ownerIDs []string,
	groupID string,
) (int64, error) {
	if len(ownerIDs) == 0 {
		return 0, nil
	}

	var count int64

	err := r.db.
		Model(&r.config.AccessModel).
		Where(r.config.OwnerColumn+" IN ?", ownerIDs).
		Where(r.config.GroupColumn+" = ?", groupID).
		Count(&count).
		Error

	return count, err
}

func (r *Repository[A, R]) FindChangeData(
	ownerIDs []string,
	groupID string,
) (map[string]ChangeData[R, A], error) {
	if len(ownerIDs) == 0 {
		return nil, nil
	}

	var accesses []A

	err := r.db.
		Model(&r.config.AccessModel).
		Where(r.config.OwnerColumn+" IN ?", ownerIDs).
		Where(r.config.GroupColumn+" = ?", groupID).
		Find(&accesses).
		Error

	if err != nil {
		return nil, err
	}

	result := make(map[string]ChangeData[R, A])

	if len(accesses) == 0 {
		return result, nil
	}

	accessByOwner := make(map[string][]A, len(accesses))
	accessibleIDs := make([]string, 0, len(accesses))
	seen := make(map[string]struct{}, len(accesses))

	for _, access := range accesses {
		ownerID, err := getStringField(
			access,
			r.config.OwnerField,
		)
		if err != nil {
			return nil, err
		}

		accessByOwner[ownerID] = append(
			accessByOwner[ownerID],
			access,
		)

		if _, exists := seen[ownerID]; !exists {
			seen[ownerID] = struct{}{}
			accessibleIDs = append(accessibleIDs, ownerID)
		}
	}

	var resources []R

	err = r.db.
		Model(&r.config.ResourceModel).
		Where(
			r.config.ResourceIDColumn+" IN ?",
			accessibleIDs,
		).
		Find(&resources).
		Error

	if err != nil {
		return nil, err
	}

	for _, resource := range resources {
		ownerID, err := getStringField(
			resource,
			r.config.ResourceIDField,
		)
		if err != nil {
			return nil, err
		}

		result[ownerID] = ChangeData[R, A]{
			Resource:   resource,
			AccessList: accessByOwner[ownerID],
		}
	}

	return result, nil
}
