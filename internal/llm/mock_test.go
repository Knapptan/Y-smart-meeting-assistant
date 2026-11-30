package llm

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMockClient_Summarize(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "s.txt")
	require.NoError(t, os.WriteFile(p, []byte("выжимка"), 0o644))

	c := NewMockClient(p, 0)
	out, err := c.Summarize(context.Background(), "any")
	require.NoError(t, err)
	assert.Equal(t, "выжимка", out)
}

func TestMockClient_AskKeywordMatching(t *testing.T) {
	c := NewMockClient("", 0)
	ctxText := "Первый вопрос. Второй вопрос — бюджет на маркетинг. Утвердили сумму."

	cases := map[string]string{
		"Какой бюджет на маркетинг?": "бюджет",
		"Какие сроки?":               "дедлайн", // нет в тексте — вернёт заглушку
		"Что решили по найму?":       "найм",    // нет в тексте — вернёт заглушку
	}
	for q, mustContain := range cases {
		out, err := c.Ask(context.Background(), q, ctxText)
		require.NoError(t, err)
		if q == "Какой бюджет на маркетинг?" {
			assert.True(t, strings.Contains(strings.ToLower(out), "бюджет"),
				"ответ по бюджету должен содержать слово из контекста: %q", out)
		} else {
			assert.NotEmpty(t, out, "ответ не должен быть пустым для %q, получили %q (ждём про %s)", q, out, mustContain)
		}
	}
}

func TestMockClient_AskEmptyContext(t *testing.T) {
	c := NewMockClient("", 0)
	out, err := c.Ask(context.Background(), "любой вопрос", "")
	require.NoError(t, err)
	assert.NotEmpty(t, out)
}
