package speech

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMockClient_Recognize(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "t.txt")
	require.NoError(t, os.WriteFile(path, []byte("привет"), 0o644))

	c := NewMockClient(path, 0)
	out, err := c.Recognize(context.Background(), "ignored.mp3")
	require.NoError(t, err)
	assert.Equal(t, "привет", out)
}

func TestMockClient_FileNotFound(t *testing.T) {
	c := NewMockClient("/nonexistent/path.txt", 0)
	_, err := c.Recognize(context.Background(), "ignored.mp3")
	assert.Error(t, err)
}

func TestMockClient_RespectsCancellation(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "t.txt")
	require.NoError(t, os.WriteFile(path, []byte("x"), 0o644))

	c := NewMockClient(path, 500*time.Millisecond)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()

	_, err := c.Recognize(ctx, "ignored.mp3")
	assert.ErrorIs(t, err, context.DeadlineExceeded)
}
