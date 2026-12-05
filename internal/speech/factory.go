package speech

import (
	"fmt"
	"time"

	"github.com/Knapptan/Y-smart-meeting-assistant/internal/domain"
)

// New создаёт SpeechClient по имени провайдера из конфигурации.
// Провайдер "mock" (или пустая строка) → MockClient.
// Неизвестный провайдер → ошибка (не молчаливый fallback).
func New(provider, transcriptPath string, delay time.Duration) (domain.SpeechClient, error) {
	switch provider {
	case "", "mock":
		return NewMockClient(transcriptPath, delay), nil
	default:
		return nil, fmt.Errorf("unknown speech provider %q (supported: mock)", provider)
	}
}