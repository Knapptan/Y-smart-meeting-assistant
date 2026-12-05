package cli

import (
	"context"

	"github.com/Knapptan/Y-smart-meeting-assistant/internal/domain"
	"github.com/Knapptan/Y-smart-meeting-assistant/internal/service"
)

type mockUserRepo struct {
	GetOrCreateFunc     func(context.Context, string) (*domain.User, error)
	GetByExternalIDFunc func(context.Context, string) (*domain.User, error)
}

func (m *mockUserRepo) GetOrCreate(ctx context.Context, id string) (*domain.User, error) {
	if m.GetOrCreateFunc != nil {
		return m.GetOrCreateFunc(ctx, id)
	}
	return &domain.User{ID: 1, ExternalID: id}, nil
}

func (m *mockUserRepo) GetByExternalID(ctx context.Context, id string) (*domain.User, error) {
	if m.GetByExternalIDFunc != nil {
		return m.GetByExternalIDFunc(ctx, id)
	}
	return &domain.User{ID: 1, ExternalID: id}, nil
}

type mockMeetingRepo struct {
	CreateMeetingWithTaskFunc func(context.Context, *domain.Meeting) (*domain.Task, error)
	GetByIDFunc               func(context.Context, int64) (*domain.Meeting, error)
	GetByIDForUserFunc        func(context.Context, int64, int64) (*domain.Meeting, error)
	ListByUserFunc            func(context.Context, int64) ([]*domain.Meeting, error)
	UpdateStatusFunc          func(context.Context, int64, domain.Status, string) error
}

func (m *mockMeetingRepo) CreateMeetingWithTask(ctx context.Context, mt *domain.Meeting) (*domain.Task, error) {
	if m.CreateMeetingWithTaskFunc != nil {
		return m.CreateMeetingWithTaskFunc(ctx, mt)
	}
	return &domain.Task{ID: 1, MeetingID: 1}, nil
}
func (m *mockMeetingRepo) GetByID(ctx context.Context, id int64) (*domain.Meeting, error) {
	if m.GetByIDFunc != nil {
		return m.GetByIDFunc(ctx, id)
	}
	return nil, nil
}
func (m *mockMeetingRepo) GetByIDForUser(ctx context.Context, id, userID int64) (*domain.Meeting, error) {
	if m.GetByIDForUserFunc != nil {
		return m.GetByIDForUserFunc(ctx, id, userID)
	}
	return nil, nil
}
func (m *mockMeetingRepo) ListByUser(ctx context.Context, userID int64) ([]*domain.Meeting, error) {
	if m.ListByUserFunc != nil {
		return m.ListByUserFunc(ctx, userID)
	}
	return nil, nil
}
func (m *mockMeetingRepo) UpdateStatus(ctx context.Context, id int64, s domain.Status, errMsg string) error {
	if m.UpdateStatusFunc != nil {
		return m.UpdateStatusFunc(ctx, id, s, errMsg)
	}
	return nil
}

type mockTaskRepo struct {
	NextPendingFunc  func(context.Context) (*domain.Task, *domain.Meeting, error)
	UpdateStatusFunc func(context.Context, int64, domain.Status, string) error
	IncAttemptsFunc  func(context.Context, int64) error
	RetryFunc        func(context.Context, int64, int) (*domain.Task, error)
}

func (m *mockTaskRepo) NextPending(ctx context.Context) (*domain.Task, *domain.Meeting, error) {
	if m.NextPendingFunc != nil {
		return m.NextPendingFunc(ctx)
	}
	return nil, nil, nil
}
func (m *mockTaskRepo) UpdateStatus(ctx context.Context, id int64, s domain.Status, errMsg string) error {
	if m.UpdateStatusFunc != nil {
		return m.UpdateStatusFunc(ctx, id, s, errMsg)
	}
	return nil
}
func (m *mockTaskRepo) IncAttempts(ctx context.Context, id int64) error {
	if m.IncAttemptsFunc != nil {
		return m.IncAttemptsFunc(ctx, id)
	}
	return nil
}
func (m *mockTaskRepo) Retry(ctx context.Context, meetingID int64, maxAttempts int) (*domain.Task, error) {
	if m.RetryFunc != nil {
		return m.RetryFunc(ctx, meetingID, maxAttempts)
	}
	return &domain.Task{ID: 1, MeetingID: meetingID, Attempts: 1}, nil
}

type mockTranscriptRepo struct {
	SaveFunc           func(context.Context, *domain.Transcript) error
	GetByMeetingIDFunc func(context.Context, int64) (*domain.Transcript, error)
}

func (m *mockTranscriptRepo) Save(ctx context.Context, t *domain.Transcript) error {
	if m.SaveFunc != nil {
		return m.SaveFunc(ctx, t)
	}
	return nil
}
func (m *mockTranscriptRepo) GetByMeetingID(ctx context.Context, id int64) (*domain.Transcript, error) {
	if m.GetByMeetingIDFunc != nil {
		return m.GetByMeetingIDFunc(ctx, id)
	}
	return nil, nil
}

type mockSummaryRepo struct {
	SaveFunc           func(context.Context, *domain.Summary) error
	GetByMeetingIDFunc func(context.Context, int64) (*domain.Summary, error)
}

func (m *mockSummaryRepo) Save(ctx context.Context, s *domain.Summary) error {
	if m.SaveFunc != nil {
		return m.SaveFunc(ctx, s)
	}
	return nil
}
func (m *mockSummaryRepo) GetByMeetingID(ctx context.Context, id int64) (*domain.Summary, error) {
	if m.GetByMeetingIDFunc != nil {
		return m.GetByMeetingIDFunc(ctx, id)
	}
	return nil, nil
}

type mockSearchRepo struct {
	FindByKeywordFunc func(context.Context, int64, string) ([]*domain.Meeting, error)
}

func (m *mockSearchRepo) FindByKeyword(ctx context.Context, userID int64, kw string) ([]*domain.Meeting, error) {
	if m.FindByKeywordFunc != nil {
		return m.FindByKeywordFunc(ctx, userID, kw)
	}
	return nil, nil
}

type mockLLMClient struct {
	SummarizeFunc func(context.Context, string) (string, error)
	AskFunc       func(context.Context, string, string) (string, error)
}

func (m *mockLLMClient) Summarize(ctx context.Context, t string) (string, error) {
	if m.SummarizeFunc != nil {
		return m.SummarizeFunc(ctx, t)
	}
	return "summary", nil
}
func (m *mockLLMClient) Ask(ctx context.Context, q, c string) (string, error) {
	if m.AskFunc != nil {
		return m.AskFunc(ctx, q, c)
	}
	return "answer", nil
}

// newTestService собирает MeetingService со всеми моками (nil → дефолтный mock).
func newTestService(
	users *mockUserRepo,
	meetings *mockMeetingRepo,
	tasks *mockTaskRepo,
	transcripts *mockTranscriptRepo,
	summaries *mockSummaryRepo,
	search *mockSearchRepo,
	llm *mockLLMClient,
) *service.MeetingService {
	if users == nil {
		users = &mockUserRepo{}
	}
	if meetings == nil {
		meetings = &mockMeetingRepo{}
	}
	if tasks == nil {
		tasks = &mockTaskRepo{}
	}
	if transcripts == nil {
		transcripts = &mockTranscriptRepo{}
	}
	if summaries == nil {
		summaries = &mockSummaryRepo{}
	}
	if search == nil {
		search = &mockSearchRepo{}
	}
	if llm == nil {
		llm = &mockLLMClient{}
	}
	return service.NewMeetingService(users, meetings, tasks, transcripts, summaries, search, llm, 3)
}
