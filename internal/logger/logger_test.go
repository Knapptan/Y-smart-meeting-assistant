package logger

import (
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestInit(t *testing.T) {
	for _, lvl := range []string{"debug", "info", "warn", "error", "unknown"} {
		t.Run(lvl, func(t *testing.T) {
			Init(lvl)
			assert.NotNil(t, slog.Default())
		})
	}
}
