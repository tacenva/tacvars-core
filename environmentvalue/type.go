package environmentvalue

import (
	"github.com/tacenva/tacvars-core/entity"
	"github.com/tacenva/tacvars-core/internal/environmentrecord"
)

type ValueItem = environmentrecord.RecordOperation[*entity.EnvironmentValue]
type ValueItems = environmentrecord.RecordOperations[*entity.EnvironmentValue]

const LocalEnvironmentValueFilename = "local_environment_value"
