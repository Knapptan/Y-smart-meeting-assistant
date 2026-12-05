package llm

import (
	"fmt"
	"time"

	"github.com/Knapptan/Y-smart-meeting-assistant/internal/domain"
)

// New создаёт LLMClient по имени провайдера из конфигурации.
// Провайдер "mock" (или пустая строка) → MockClient.
// Неизвестный провайдер → ошибка.
func New(provider, summaryPath string, delay time.Duration) (domain.LLMClient, error) {
	switch provider {
	case "", "mock":
		return NewMockClient(summaryPath, delay), nil
	default:
		return nil, fmt.Errorf("unknown llm provider %q (supported: mock)", provider)
	}
}
