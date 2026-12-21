package wiring

import (
	"errors"

	aimodels "github.com/NeoLabs-Systems/neoagent/internal/ai/models"
)

// taskFailures tells routines which failures are model outages, by the same
// rules the model health memory uses to block and recover models.
type taskFailures struct{ health *aimodels.Failures }

func (t taskFailures) IsOutage(err error) bool {
	var none *aimodels.Unavailable
	return errors.As(err, &none) || t.health.IsRecoverableModelFailure(err)
}
