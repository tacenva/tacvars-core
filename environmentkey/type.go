package environmentkey

import (
	"github.com/tacenva/tacvars-core/entity"
	"github.com/tacenva/tacvars-core/internal/environmentrecord"
)

type KeyItem = environmentrecord.RecordOperation[*entity.EnvironmentKey]
type KeyItems = environmentrecord.RecordOperations[*entity.EnvironmentKey]
