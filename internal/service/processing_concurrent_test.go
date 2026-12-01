package service

import (
	"context"
	"errors"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Knapptan/Y-smart-meeting-assistant/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// --- моки для processing ---

type procMeetingRepo struct {
	mu       sync.Mutex
	statuses map[int64]domain.Status
}

func newProcMeetingRepo() *procMeetingRepo {
	return &procMeetingRepo{statuses: make(map[int64]domain.Status)}
}

func (m *procMeetingRepo) CreateMeetingWithTask(context.Context, *domain.Meeting) (*domain.Task, error) {
	return nil, nil
}
func (m *procMeetingRepo) GetByID(context.Context, int64) (*domain.Meeting, error) {
	return nil, nil
}
func (m *procMeetingRepo) GetByIDForUser(context.Context, int64, int64) (*domain.Meeting, error) {
	return nil, nil
}
func (m *procMeetingRepo) ListByUser(context.Context, int64) ([]*domain.Meeting, error) {
	return nil, nil
}
func (m *procMeetingRepo) UpdateStatus(_ context.Context, id int64, s domain.Status, _ string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.statuses[id] = s
	return nil
}

type procTaskRepo struct {
	mu        sync.Mutex
	remaining []*domain.Task
	done      atomic.Int32
}

func (m *procTaskRepo) NextPending(context.Context) (*domain.Task, *domain.Meeting, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.remaining) == 0 {
		return nil, nil, nil
	}
	t := m.remaining[0]
	m.remaining = m.remaining[1:]
	return t, &domain.Meeting{ID: t.MeetingID}, nil
}
func (m *procTaskRepo) UpdateStatus(context.Context, int64, domain.Status, string) error {
	m.done.Add(1)
	return nil
}
func (m *procTaskRepo) IncAttempts(context.Context, int64) error { return nil }
func (m *procTaskRepo) Retry(context.Context, int64, int) (*domain.Task, error) {
	return nil, nil
}

type procTranscriptRepo struct{}

func (procTranscriptRepo) Save(context.Context, *domain.Transcript) error { return nil }
func (procTranscriptRepo) GetByMeetingID(context.Context, int64) (*domain.Transcript, error) {
	return nil, nil
}

type procSummaryRepo struct{}

func (procSummaryRepo) Save(context.Context, *domain.Summary) error { return nil }
func (procSummaryRepo) GetByMeetingID(context.Context, int64) (*domain.Summary, error) {
	return nil, nil
}

type procSpeech struct{}

func (procSpeech) Recognize(context.Context, string) (string, error) { return "text", nil }

type procLLM struct{}

func (procLLM) Summarize(context.Context, string) (string, error)   { return "summary", nil }
func (procLLM) Ask(context.Context, string, string) (string, error) { return "", nil }

// --- тесты ---

// TestProcessingService_WorkerPool_ProcessesAllTasks — M задач > N воркеров,
// все должны быть обработаны ровно один раз.
func TestProcessingService_WorkerPool_ProcessesAllTasks(t *testing.T) {
	const (
		workers = 3
		tasks   = 20
	)

	list := make([]*domain.Task, 0, tasks)
	for i := 0; i < tasks; i++ {
		list = append(list, &domain.Task{
			ID:        int64(i + 1),
			MeetingID: int64(i + 1),
			Status:    domain.StatusProcessing,
		})
	}
	tasksRepo := &procTaskRepo{remaining: list}

	svc := NewProcessingService(
		ProcessingConfig{Workers: workers, PollInterval: 5 * time.Millisecond},
		tasksRepo,
		newProcMeetingRepo(),
		procTranscriptRepo{},
		procSummaryRepo{},
		procSpeech{},
		procLLM{},
	)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- svc.Run(ctx) }()

	require.Eventually(t, func() bool {
		return tasksRepo.done.Load() == int32(tasks)
	}, 3*time.Second, 10*time.Millisecond, "все %d задач должны быть обработаны", tasks)

	cancel()
	require.NoError(t, <-done)
	assert.Equal(t, int32(tasks), tasksRepo.done.Load())
}

// TestProcessingService_NoGoroutineLeak — после Run горутины не должны висеть.
func TestProcessingService_NoGoroutineLeak(t *testing.T) {
	before := runtime.NumGoroutine()

	tasksRepo := &procTaskRepo{remaining: nil} // очередь пуста → воркеры спят
	svc := NewProcessingService(
		ProcessingConfig{Workers: 2, PollInterval: 20 * time.Millisecond},
		tasksRepo,
		newProcMeetingRepo(),
		procTranscriptRepo{},
		procSummaryRepo{},
		procSpeech{},
		procLLM{},
	)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- svc.Run(ctx) }()

	time.Sleep(100 * time.Millisecond)
	cancel()
	require.NoError(t, <-done)

	require.Eventually(t, func() bool {
		return runtime.NumGoroutine() <= before+1
	}, 2*time.Second, 20*time.Millisecond, "утечка горутин: было %d, стало %d", before, runtime.NumGoroutine())
}

// TestProcessingService_FailureMarksFailed — если speech падает, задача и встреча → failed.
func TestProcessingService_FailureMarksFailed(t *testing.T) {
	tasksRepo := &procTaskRepo{
		remaining: []*domain.Task{{ID: 1, MeetingID: 1}},
	}
	meetingsRepo := newProcMeetingRepo()

	var failedTask atomic.Bool
	tasksRepoUpdateStatus := tasksRepo // обёртка, чтобы не плодить структуру
	_ = tasksRepoUpdateStatus

	// Переопределяем UpdateStatus через анонимную обёртку — используем напрямую:
	tasksRepoWithFail := &procTaskRepoFail{
		inner: tasksRepo,
		onStatus: func(id int64, s domain.Status) {
			if s == domain.StatusFailed {
				failedTask.Store(true)
			}
		},
	}

	svc := NewProcessingService(
		ProcessingConfig{Workers: 1, PollInterval: 5 * time.Millisecond},
		tasksRepoWithFail,
		meetingsRepo,
		procTranscriptRepo{},
		procSummaryRepo{},
		failingSpeech{},
		procLLM{},
	)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- svc.Run(ctx) }()

	require.Eventually(t, func() bool {
		return failedTask.Load()
	}, 2*time.Second, 10*time.Millisecond, "задача должна перейти в failed")

	cancel()
	require.NoError(t, <-done)
}

// procTaskRepoFail — обёртка, чтобы поймать переход в failed.
type procTaskRepoFail struct {
	inner    *procTaskRepo
	onStatus func(int64, domain.Status)
}

func (m *procTaskRepoFail) NextPending(ctx context.Context) (*domain.Task, *domain.Meeting, error) {
	return m.inner.NextPending(ctx)
}
func (m *procTaskRepoFail) UpdateStatus(ctx context.Context, id int64, s domain.Status, errMsg string) error {
	if m.onStatus != nil {
		m.onStatus(id, s)
	}
	return m.inner.UpdateStatus(ctx, id, s, errMsg)
}
func (m *procTaskRepoFail) IncAttempts(ctx context.Context, id int64) error {
	return m.inner.IncAttempts(ctx, id)
}
func (m *procTaskRepoFail) Retry(ctx context.Context, id int64, n int) (*domain.Task, error) {
	return m.inner.Retry(ctx, id, n)
}

type failingSpeech struct{}

func (failingSpeech) Recognize(context.Context, string) (string, error) {
	return "", errors.New("speech unavailable")
}
