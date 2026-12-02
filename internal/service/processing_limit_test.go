package service

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Knapptan/Y-smart-meeting-assistant/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// limitSpeech — контролирует, сколько воркеров одновременно внутри Recognize.
type limitSpeech struct {
	current   atomic.Int32
	maxActive atomic.Int32
	hold      time.Duration
}

func (s *limitSpeech) Recognize(ctx context.Context, _ string) (string, error) {
	n := s.current.Add(1)
	for {
		m := s.maxActive.Load()
		if n <= m || s.maxActive.CompareAndSwap(m, n) {
			break
		}
	}
	select {
	case <-time.After(s.hold):
	case <-ctx.Done():
	}
	s.current.Add(-1)
	return "text", nil
}

// TestProcessingService_RespectsWorkerLimit — одновременно активных
// обработок не больше, чем Workers.
func TestProcessingService_RespectsWorkerLimit(t *testing.T) {
	const (
		workers = 3
		tasks   = 15
	)

	list := make([]*domain.Task, 0, tasks)
	for i := 0; i < tasks; i++ {
		list = append(list, &domain.Task{ID: int64(i + 1), MeetingID: int64(i + 1)})
	}
	tasksRepo := &procTaskRepo{remaining: list}

	sp := &limitSpeech{hold: 40 * time.Millisecond}

	svc := NewProcessingService(
		ProcessingConfig{Workers: workers, PollInterval: 5 * time.Millisecond},
		tasksRepo,
		newProcMeetingRepo(),
		procTranscriptRepo{},
		procSummaryRepo{},
		sp,
		procLLM{},
	)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	done := make(chan error, 1)
	go func() { done <- svc.Run(ctx) }()

	require.Eventually(t, func() bool {
		return tasksRepo.done.Load() == int32(tasks)
	}, 5*time.Second, 10*time.Millisecond, "все %d задач должны быть обработаны", tasks)

	cancel()
	require.NoError(t, <-done)

	assert.LessOrEqual(t, sp.maxActive.Load(), int32(workers),
		"одновременно активных воркеров должно быть ≤ %d (получили %d)", workers, sp.maxActive.Load())
}

// TestProcessingService_SpeechTimeout — если speech не отвечает, задача → failed.
func TestProcessingService_SpeechTimeout(t *testing.T) {
	tasksRepo := &procTaskRepo{
		remaining: []*domain.Task{{ID: 1, MeetingID: 1}},
	}
	failing := &timeoutSpeech{}

	svc := NewProcessingService(
		ProcessingConfig{
			Workers:       1,
			PollInterval:  5 * time.Millisecond,
			SpeechTimeout: 20 * time.Millisecond,
		},
		tasksRepo,
		newProcMeetingRepo(),
		procTranscriptRepo{},
		procSummaryRepo{},
		failing,
		procLLM{},
	)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- svc.Run(ctx) }()

	require.Eventually(t, func() bool {
		return tasksRepo.done.Load() >= 1
	}, 2*time.Second, 10*time.Millisecond)

	cancel()
	_ = <-done
}

// timeoutSpeech блокируется до отмены ctx — имитирует зависший API.
type timeoutSpeech struct{}

func (timeoutSpeech) Recognize(ctx context.Context, _ string) (string, error) {
	<-ctx.Done()
	return "", ctx.Err()
}

// Заглушка, чтобы избежать unused import.
var _ = sync.Mutex{}
