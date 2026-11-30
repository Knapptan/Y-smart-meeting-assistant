package config

import (
	"flag"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

// helper для изоляции флагов между тестами.
func resetFlags() {
	flag.CommandLine = flag.NewFlagSet(os.Args[0], flag.ContinueOnError)
}

func TestLoad_Defaults(t *testing.T) {
	resetFlags()
	os.Args = []string{"cmd"}

	t.Setenv("DB_DSN", "")
	t.Setenv("SPEECH_PROVIDER", "")
	t.Setenv("LLM_PROVIDER", "")
	t.Setenv("LOG_LEVEL", "")
	t.Setenv("USER_ID", "")

	cfg := Load()
	assert.Equal(t, "mock", cfg.SpeechProvider)
	assert.Equal(t, "mock", cfg.LLMProvider)
	assert.Equal(t, 3, cfg.MaxWorkers)
	assert.Equal(t, 60, cfg.SpeechTimeoutSec)
	assert.Equal(t, 60, cfg.LLMTimeoutSec)
	assert.Equal(t, "info", cfg.LogLevel)
	assert.Equal(t, "", cfg.UserID)
	assert.Equal(t, "migrations", cfg.MigrationsPath)
}

func TestLoad_Flags(t *testing.T) {
	resetFlags()
	os.Args = []string{"cmd", "-d", "postgres://x", "-workers", "5", "-user", "alice", "-log-level", "debug"}

	t.Setenv("DB_DSN", "")
	t.Setenv("SPEECH_PROVIDER", "")
	t.Setenv("LLM_PROVIDER", "")
	t.Setenv("LOG_LEVEL", "")
	t.Setenv("USER_ID", "")

	cfg := Load()
	assert.Equal(t, "postgres://x", cfg.DatabaseDSN)
	assert.Equal(t, 5, cfg.MaxWorkers)
	assert.Equal(t, "alice", cfg.UserID)
	assert.Equal(t, "debug", cfg.LogLevel)
}

func TestLoad_EnvOverridesFlag(t *testing.T) {
	resetFlags()
	os.Args = []string{"cmd", "-d", "from-flag"}

	t.Setenv("DB_DSN", "from-env")
	t.Setenv("USER_ID", "env-user")
	t.Setenv("LOG_LEVEL", "warn")

	cfg := Load()
	assert.Equal(t, "from-env", cfg.DatabaseDSN, "env должен победить flag")
	assert.Equal(t, "env-user", cfg.UserID)
	assert.Equal(t, "warn", cfg.LogLevel)
}
