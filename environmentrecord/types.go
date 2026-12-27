package environmentrecord

import (
	"errors"

	"github.com/tacenva/tacvars-core/environmentkey"
	"github.com/tacenva/tacvars-core/environmentvalue"
)

type EnvironmentID = string
type KeyItem = environmentkey.KeyItem
type ValueItem = environmentvalue.ValueItem

type EnvironmentRecord struct {
	*KeyItem
	ValueItems *map[EnvironmentID]ValueItem
}

type EnvironmentAccessKeys struct {
	Service      string
	Environments map[EnvironmentID]string
}

type EnvironmentAccess struct {
	AccessKey         EnvironmentAccessKeys
	LastKeyChangeID   *string
	LastValueChangeID map[EnvironmentID]*string
}

var (
	ErrForbidden = errors.New("forbidden")
)
