package service

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Knapptan/Y-smart-meeting-assistant/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ---------- моки репозиториев ----------

type mockUserRepo struct {
	getOrCreateFn     func(ctx context.Context, externalID string) (*domain.User, error)
	getByExternalIDFn func(ctx context.Context, externalID string) (*domain.User, error)
}

func (m *mockUserRepo) GetOrCreate(ctx context.Context, externalID string) (*domain.User, error) {
	if m.getOrCreateFn != nil {
		return m.getOrCreateFn(ctx, externalID)
	}
	return &domain.User{ID: 1, ExternalID: externalID}, nil
}
func (m *mockUserRepo) GetByExternalID(ctx context.Context, externalID string) (*domain.User, error) {
	if m.getByExternalIDFn != nil {
		return m.getByExternalIDFn(ctx, externalID)
	}
	return &domain.User{ID: 1, ExternalID: externalID}, nil
}

type mockMeetingRepo struct {
	createFn         func(ctx context.Context, m *domain.Meeting) (*domain.Task, error)
	getByIDForUserFn func(ctx context.Context, id, userID int64) (*domain.Meeting, error)
	listByUserFn     func(ctx context.Context, userID int64) ([]*domain.Meeting, error)
	updateStatusFn   func(ctx context.Context, id int64, s domain.Status, errMsg string) error
}

func (m *mockMeetingRepo) CreateMeetingWithTask(ctx context.Context, mm *domain.Meeting) (*domain.Task, error) {
	if m.createFn != nil {
		return m.createFn(ctx, mm)
	}
	mm.ID = 10
	return &domain.Task{ID: 100, MeetingID: 10, Status: domain.StatusCreated}, nil
}
func (m *mockMeetingRepo) GetByID(ctx context.Context, id int64) (*domain.Meeting, error) {
	return m.GetByIDForUser(ctx, id, 1)
}
func (m *mockMeetingRepo) GetByIDForUser(ctx context.Context, id, userID int64) (*domain.Meeting, error) {
	if m.getByIDForUserFn != nil {
		return m.getByIDForUserFn(ctx, id, userID)
	}
	return nil, nil
}
func (m *mockMeetingRepo) ListByUser(ctx context.Context, userID int64) ([]*domain.Meeting, error) {
	if m.listByUserFn != nil {
		return m.listByUserFn(ctx, userID)
	}
	return nil, nil
}
func (m *mockMeetingRepo) UpdateStatus(ctx context.Context, id int64, s domain.Status, errMsg string) error {
	if m.updateStatusFn != nil {
		return m.updateStatusFn(ctx, id, s, errMsg)
	}
	return nil
}

type mockTaskRepo struct {
	retryFn func(ctx context.Context, meetingID int64, maxAttempts int) (*domain.Task, error)
}

func (m *mockTaskRepo) NextPending(ctx context.Context) (*domain.Task, *domain.Meeting, error) {
	return nil, nil, nil
}
func (m *mockTaskRepo) UpdateStatus(ctx context.Context, id int64, s domain.Status, errMsg string) error {
	return nil
}
func (m *mockTaskRepo) IncAttempts(ctx context.Context, id int64) error { return nil }
func (m *mockTaskRepo) Retry(ctx context.Context, meetingID int64, maxAttempts int) (*domain.Task, error) {
	if m.retryFn != nil {
		return m.retryFn(ctx, meetingID, maxAttempts)
	}
	return nil, nil
}

type mockTranscriptRepo struct {
	saveFn func(ctx context.Context, t *domain.Transcript) error
	getFn  func(ctx context.Context, meetingID int64) (*domain.Transcript, error)
}

func (m *mockTranscriptRepo) Save(ctx context.Context, t *domain.Transcript) error {
	if m.saveFn != nil {
		return m.saveFn(ctx, t)
	}
	return nil
}
func (m *mockTranscriptRepo) GetByMeetingID(ctx context.Context, meetingID int64) (*domain.Transcript, error) {
	if m.getFn != nil {
		return m.getFn(ctx, meetingID)
	}
	return nil, nil
}

type mockSummaryRepo struct {
	saveFn func(ctx context.Context, s *domain.Summary) error
	getFn  func(ctx context.Context, meetingID int64) (*domain.Summary, error)
}

func (m *mockSummaryRepo) Save(ctx context.Context, s *domain.Summary) error {
	if m.saveFn != nil {
		return m.saveFn(ctx, s)
	}
	return nil
}
func (m *mockSummaryRepo) GetByMeetingID(ctx context.Context, meetingID int64) (*domain.Summary, error) {
	if m.getFn != nil {
		return m.getFn(ctx, meetingID)
	}
	return nil, nil
}

type mockSearchRepo struct {
	findFn func(ctx context.Context, userID int64, keyword string) ([]*domain.Meeting, error)
}

func (m *mockSearchRepo) FindByKeyword(ctx context.Context, userID int64, keyword string) ([]*domain.Meeting, error) {
	if m.findFn != nil {
		return m.findFn(ctx, userID, keyword)
	}
	return nil, nil
}

type mockLLM struct {
	askFn func(ctx context.Context, question, context string) (string, error)
}

func (m *mockLLM) Summarize(ctx context.Context, t string) (string, error) { return "summary", nil }
func (m *mockLLM) Ask(ctx context.Context, q, c string) (string, error) {
	if m.askFn != nil {
		return m.askFn(ctx, q, c)
	}
	return "answer", nil
}

// ---------- тесты ----------

func newSvc(opts ...func(*testDeps)) *MeetingService {
	d := &testDeps{
		users:       &mockUserRepo{},
		meetings:    &mockMeetingRepo{},
		tasks:       &mockTaskRepo{},
		transcripts: &mockTranscriptRepo{},
		summaries:   &mockSummaryRepo{},
		search:      &mockSearchRepo{},
		llm:         &mockLLM{},
	}
	for _, o := range opts {
		o(d)
	}
	return NewMeetingService(d.users, d.meetings, d.tasks, d.transcripts, d.summaries, d.search, d.llm, 3)
}

type testDeps struct {
	users       *mockUserRepo
	meetings    *mockMeetingRepo
	tasks       *mockTaskRepo
	transcripts *mockTranscriptRepo
	summaries   *mockSummaryRepo
	search      *mockSearchRepo
	llm         *mockLLM
}

func TestMeetingService_Create(t *testing.T) {
	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		// Реальный временный файл: сервис валидирует существование.
		tmp := filepath.Join(t.TempDir(), "meeting.txt")
		require.NoError(t, os.WriteFile(tmp, []byte("audio"), 0o644))

		svc := newSvc()
		m, task, err := svc.Create(ctx, CreateInput{
			UserExternalID: "alice",
			FilePath:       tmp,
		})
		require.NoError(t, err)
		assert.Equal(t, int64(10), m.ID)
		assert.Equal(t, int64(100), task.ID)
		assert.Equal(t, tmp, m.Title) // title = path если не задан
	})

	t.Run("file does not exist", func(t *testing.T) {
		svc := newSvc()
		_, _, err := svc.Create(ctx, CreateInput{
			UserExternalID: "alice",
			FilePath:       "/tmp/definitely-missing-file-xyz.txt",
		})
		assert.ErrorIs(t, err, ErrInvalidInput)
	})

	t.Run("empty user id", func(t *testing.T) {
		svc := newSvc()
		_, _, err := svc.Create(ctx, CreateInput{FilePath: "/tmp/f.txt"})
		assert.ErrorIs(t, err, ErrInvalidInput)
	})

	t.Run("empty file path", func(t *testing.T) {
		svc := newSvc()
		_, _, err := svc.Create(ctx, CreateInput{UserExternalID: "alice"})
		assert.ErrorIs(t, err, ErrInvalidInput)
	})
}

func TestMeetingService_Get(t *testing.T) {
	ctx := context.Background()

	t.Run("success with transcript and summary", func(t *testing.T) {
		svc := newSvc(
			func(d *testDeps) {
				d.meetings.getByIDForUserFn = func(_ context.Context, id, uid int64) (*domain.Meeting, error) {
					return &domain.Meeting{ID: id, UserID: uid, Status: domain.StatusCompleted}, nil
				}
				d.transcripts.getFn = func(_ context.Context, _ int64) (*domain.Transcript, error) {
					return &domain.Transcript{Text: "transcript"}, nil
				}
				d.summaries.getFn = func(_ context.Context, _ int64) (*domain.Summary, error) {
					return &domain.Summary{Text: "summary"}, nil
				}
			},
		)
		full, err := svc.Get(ctx, "alice", 10)
		require.NoError(t, err)
		assert.Equal(t, "transcript", full.Transcript)
		assert.Equal(t, "summary", full.Summary)
	})

	t.Run("not found (чужой пользователь)", func(t *testing.T) {
		svc := newSvc(
			func(d *testDeps) {
				d.meetings.getByIDForUserFn = func(_ context.Context, _, _ int64) (*domain.Meeting, error) {
					return nil, nil // запись не принадлежит пользователю
				}
			},
		)
		_, err := svc.Get(ctx, "bob", 10)
		assert.ErrorIs(t, err, ErrNotFound)
	})

	t.Run("user not exists", func(t *testing.T) {
		svc := newSvc(
			func(d *testDeps) {
				d.users.getByExternalIDFn = func(_ context.Context, _ string) (*domain.User, error) {
					return nil, nil
				}
			},
		)
		_, err := svc.Get(ctx, "unknown", 10)
		assert.ErrorIs(t, err, ErrNotFound)
	})
}

func TestMeetingService_Find(t *testing.T) {
	ctx := context.Background()

	t.Run("empty keyword", func(t *testing.T) {
		svc := newSvc()
		_, err := svc.Find(ctx, "alice", "")
		assert.ErrorIs(t, err, ErrInvalidInput)
	})

	t.Run("filter applied by user in repo", func(t *testing.T) {
		var gotUserID int64
		svc := newSvc(
			func(d *testDeps) {
				d.users.getByExternalIDFn = func(_ context.Context, _ string) (*domain.User, error) {
					return &domain.User{ID: 42}, nil
				}
				d.search.findFn = func(_ context.Context, uid int64, kw string) ([]*domain.Meeting, error) {
					gotUserID = uid
					assert.Equal(t, "бюджет", kw)
					return []*domain.Meeting{{ID: 1}}, nil
				}
			},
		)
		res, err := svc.Find(ctx, "alice", "бюджет")
		require.NoError(t, err)
		assert.Equal(t, int64(42), gotUserID, "user_id должен передаваться в SQL-фильтр")
		assert.Len(t, res, 1)
	})
}

func TestMeetingService_Chat(t *testing.T) {
	ctx := context.Background()

	t.Run("empty question", func(t *testing.T) {
		svc := newSvc()
		_, err := svc.Chat(ctx, "alice", 1, "   ")
		assert.ErrorIs(t, err, ErrInvalidInput)
	})

	t.Run("meeting belongs to another user", func(t *testing.T) {
		svc := newSvc(
			func(d *testDeps) {
				d.meetings.getByIDForUserFn = func(_ context.Context, _, _ int64) (*domain.Meeting, error) {
					return nil, nil
				}
			},
		)
		_, err := svc.Chat(ctx, "bob", 10, "вопрос")
		assert.ErrorIs(t, err, ErrNotFound)
	})

	t.Run("success", func(t *testing.T) {
		svc := newSvc(
			func(d *testDeps) {
				d.meetings.getByIDForUserFn = func(_ context.Context, id, uid int64) (*domain.Meeting, error) {
					return &domain.Meeting{ID: id, UserID: uid}, nil
				}
				d.transcripts.getFn = func(_ context.Context, _ int64) (*domain.Transcript, error) {
					return &domain.Transcript{Text: "контекст"}, nil
				}
				d.llm.askFn = func(_ context.Context, q, c string) (string, error) {
					assert.Equal(t, "вопрос", q)
					assert.Equal(t, "контекст", c)
					return "ответ", nil
				}
			},
		)
		answer, err := svc.Chat(ctx, "alice", 10, "вопрос")
		require.NoError(t, err)
		assert.Equal(t, "ответ", answer)
	})
}

func TestMeetingService_Retry(t *testing.T) {
	ctx := context.Background()

	t.Run("not failed", func(t *testing.T) {
		svc := newSvc(
			func(d *testDeps) {
				d.meetings.getByIDForUserFn = func(_ context.Context, id, uid int64) (*domain.Meeting, error) {
					return &domain.Meeting{ID: id, UserID: uid, Status: domain.StatusCompleted}, nil
				}
			},
		)
		_, err := svc.Retry(ctx, "alice", 10)
		assert.ErrorIs(t, err, ErrRetryNotAllowed)
	})

	t.Run("repo returns nil (attempts exhausted)", func(t *testing.T) {
		svc := newSvc(
			func(d *testDeps) {
				d.meetings.getByIDForUserFn = func(_ context.Context, id, uid int64) (*domain.Meeting, error) {
					return &domain.Meeting{ID: id, UserID: uid, Status: domain.StatusFailed}, nil
				}
				d.tasks.retryFn = func(_ context.Context, _ int64, _ int) (*domain.Task, error) {
					return nil, nil
				}
			},
		)
		_, err := svc.Retry(ctx, "alice", 10)
		assert.ErrorIs(t, err, ErrRetryNotAllowed)
	})

	t.Run("success", func(t *testing.T) {
		svc := newSvc(
			func(d *testDeps) {
				d.meetings.getByIDForUserFn = func(_ context.Context, id, uid int64) (*domain.Meeting, error) {
					return &domain.Meeting{ID: id, UserID: uid, Status: domain.StatusFailed}, nil
				}
				d.tasks.retryFn = func(_ context.Context, mid int64, max int) (*domain.Task, error) {
					assert.Equal(t, 3, max)
					return &domain.Task{ID: 100, MeetingID: mid, Status: domain.StatusCreated, Attempts: 2}, nil
				}
			},
		)
		task, err := svc.Retry(ctx, "alice", 10)
		require.NoError(t, err)
		assert.Equal(t, 2, task.Attempts)
	})
}

// проверка, что ошибка обёрнута корректно (errors.Is работает)
func TestMeetingService_ErrorWrapping(t *testing.T) {
	ctx := context.Background()
	repoErr := errors.New("db is dead")

	// Реальный файл, чтобы пройти валидацию до вызова репозитория.
	tmp := filepath.Join(t.TempDir(), "x.txt")
	require.NoError(t, os.WriteFile(tmp, []byte("audio"), 0o644))

	svc := newSvc(
		func(d *testDeps) {
			d.users.getOrCreateFn = func(_ context.Context, _ string) (*domain.User, error) {
				return nil, repoErr
			}
		},
	)
	_, _, err := svc.Create(ctx, CreateInput{UserExternalID: "alice", FilePath: tmp})
	require.Error(t, err)
	assert.True(t, errors.Is(err, repoErr), "ошибка репозитория должна быть обёрнута, а не потеряна")
	assert.True(t, strings.Contains(err.Error(), "get or create user"))
}
