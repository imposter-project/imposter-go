package adapter

import (
	"github.com/imposter-project/imposter-go/internal/adapter/mode"
)

// IsLambda returns true if running in AWS Lambda mode
func IsLambda() bool {
	return mode.IsLambda()
}
