package mode

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIsLambda(t *testing.T) {
	t.Run("false when function name is unset", func(t *testing.T) {
		t.Setenv(EnvLambdaFunctionName, "")
		assert.False(t, IsLambda())
	})

	t.Run("true when function name is set", func(t *testing.T) {
		t.Setenv(EnvLambdaFunctionName, "my-function")
		assert.True(t, IsLambda())
	})
}
