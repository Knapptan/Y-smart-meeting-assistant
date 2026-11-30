package service

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Knapptan/Y-smart-meeting-assistant/internal/domain"
	"github.com/stretchr/testify/assert"
)

// nextPendingCountingRepo имитирует пустую очередь и считает вызовы NextPending.
type nextPendingCountingRepo struct {
	calls int32
}

func (r *nextPendingCountingRepo) NextPending(ctx context.Context) (*domain.Task, *domain.Meeting, error) {
	atomic.AddInt32(&r.calls, 1)
	return nil, nil, nil
}
func (r *nextPendingCountingRepo) UpdateStatus(ctx context.Context, id int64, s domain.Status, errMsg string) error {
	return nil
}
func (r *nextPendingCountingRepo) IncAttempts(ctx context.Context, id int64) error { return nil }
func (r *nextPendingCountingRepo) Retry(ctx context.Context, meetingID int64, maxAttempts int) (*domain.Task, error) {
	return nil, nil
}

func TestProcessing_GracefulShutdown(t *testing.T) {
	repo := &nextPendingCountingRepo{}
	svc := NewProcessingService(
		ProcessingConfig{
			Workers:      3,
			PollInterval: 20 * time.Millisecond,
		},
		repo, nil, nil, nil, nil, nil,
	)

	ctx, cancel := context.WithCancel(context.Background())

	done := make(chan error, 1)
	go func() { done <- svc.Run(ctx) }()

	// Даём воркерам покрутиться.
	time.Sleep(120 * time.Millisecond)
	cancel()

	select {
	case err := <-done:
		assert.NoError(t, err, "Run должен вернуться без ошибки после отмены ctx")
	case <-time.After(5 * time.Second):
		t.Fatal("Run не завершился после отмены ctx (graceful shutdown сломан)")
	}

	// Воркеры успели поработать — счётчик должен быть > 0.
	assert.Greater(t, atomic.LoadInt32(&repo.calls), int32(0), "воркеры должны были опросить очередь")
}

// Проверка, что Run немедленно возвращается при уже отменённом ctx.
func TestProcessing_RunWithCancelledCtx(t *testing.T) {
	repo := &nextPendingCountingRepo{}
	svc := NewProcessingService(
		ProcessingConfig{Workers: 1, PollInterval: 10 * time.Millisecond},
		repo, nil, nil, nil, nil, nil,
	)

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // отменяем сразу

	done := make(chan error, 1)
	go func() { done <- svc.Run(ctx) }()

	select {
	case err := <-done:
		assert.NoError(t, err)
	case <-time.After(2 * time.Second):
		t.Fatal("Run не вернулся при уже отменённом ctx")
	}
}
