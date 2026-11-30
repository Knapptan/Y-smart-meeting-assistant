package cli

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"github.com/Knapptan/Y-smart-meeting-assistant/internal/domain"
	"github.com/Knapptan/Y-smart-meeting-assistant/internal/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// --- базовые тесты Run/help/checkUser ---

func TestCLI_NoArgs(t *testing.T) {
	var out, errOut bytes.Buffer
	c := New(newTestService(nil, nil, nil, nil, nil, nil, nil), "alice", &out, &errOut)

	err := c.Run(context.Background(), nil)
	require.NoError(t, err)
	assert.Contains(t, out.String(), "Команды:")
}

func TestCLI_UnknownCommand(t *testing.T) {
	var out, errOut bytes.Buffer
	c := New(newTestService(nil, nil, nil, nil, nil, nil, nil), "alice", &out, &errOut)

	err := c.Run(context.Background(), []string{"xyz"})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "unknown command")
}

func TestCLI_Help(t *testing.T) {
	var out, errOut bytes.Buffer
	c := New(newTestService(nil, nil, nil, nil, nil, nil, nil), "alice", &out, &errOut)

	err := c.Run(context.Background(), []string{"help"})
	require.NoError(t, err)
	assert.Contains(t, out.String(), "load")
}

func TestCLI_CheckUserRequired(t *testing.T) {
	var out, errOut bytes.Buffer
	c := New(newTestService(nil, nil, nil, nil, nil, nil, nil), "", &out, &errOut)

	err := c.Run(context.Background(), []string{"list"})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "user_id")
}

func TestCLI_BadID(t *testing.T) {
	var out, errOut bytes.Buffer
	c := New(newTestService(nil, nil, nil, nil, nil, nil, nil), "alice", &out, &errOut)

	err := c.Run(context.Background(), []string{"status", "not-a-number"})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid id")
}

// --- start ---

func TestCLI_Start_Success(t *testing.T) {
	var out, errOut bytes.Buffer
	c := New(newTestService(nil, nil, nil, nil, nil, nil, nil), "alice", &out, &errOut)

	err := c.Run(context.Background(), []string{"start"})
	require.NoError(t, err)
	assert.Contains(t, out.String(), "зарегистрирован")
}

func TestCLI_Start_Error(t *testing.T) {
	var out, errOut bytes.Buffer
	users := &mockUserRepo{
		GetOrCreateFunc: func(context.Context, string) (*domain.User, error) {
			return nil, errors.New("db down")
		},
	}
	c := New(newTestService(users, nil, nil, nil, nil, nil, nil), "alice", &out, &errOut)

	err := c.Run(context.Background(), []string{"start"})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "db down")
}

// --- load ---

func TestCLI_Load_Success(t *testing.T) {
	var out, errOut bytes.Buffer
	meetings := &mockMeetingRepo{
		CreateMeetingWithTaskFunc: func(_ context.Context, m *domain.Meeting) (*domain.Task, error) {
			m.ID = 42
			return &domain.Task{ID: 7, MeetingID: 42}, nil
		},
	}
	c := New(newTestService(nil, meetings, nil, nil, nil, nil, nil), "alice", &out, &errOut)

	err := c.Run(context.Background(), []string{"load", "testdata/a.txt"})
	require.NoError(t, err)
	assert.Contains(t, out.String(), "id=42")
	assert.Contains(t, out.String(), "задача=7")
}

func TestCLI_Load_NoArgs(t *testing.T) {
	var out, errOut bytes.Buffer
	c := New(newTestService(nil, nil, nil, nil, nil, nil, nil), "alice", &out, &errOut)

	err := c.Run(context.Background(), []string{"load"})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "usage: load")
}

func TestCLI_Load_ServiceError(t *testing.T) {
	var out, errOut bytes.Buffer
	users := &mockUserRepo{
		GetOrCreateFunc: func(context.Context, string) (*domain.User, error) {
			return nil, errors.New("db down")
		},
	}
	c := New(newTestService(users, nil, nil, nil, nil, nil, nil), "alice", &out, &errOut)

	err := c.Run(context.Background(), []string{"load", "a.txt"})
	assert.Error(t, err)
}

// --- list ---

func TestCLI_List_Empty(t *testing.T) {
	var out, errOut bytes.Buffer
	c := New(newTestService(nil, nil, nil, nil, nil, nil, nil), "alice", &out, &errOut)

	err := c.Run(context.Background(), []string{"list"})
	require.NoError(t, err)
	assert.Contains(t, out.String(), "Встреч пока нет")
}

func TestCLI_List_WithMeetings(t *testing.T) {
	var out, errOut bytes.Buffer
	meetings := &mockMeetingRepo{
		ListByUserFunc: func(context.Context, int64) ([]*domain.Meeting, error) {
			return []*domain.Meeting{
				{ID: 1, Status: domain.StatusCreated, Title: "first"},
				{ID: 2, Status: domain.StatusCompleted, Title: "second"},
			}, nil
		},
	}
	c := New(newTestService(nil, meetings, nil, nil, nil, nil, nil), "alice", &out, &errOut)

	err := c.Run(context.Background(), []string{"list"})
	require.NoError(t, err)
	assert.Contains(t, out.String(), "first")
	assert.Contains(t, out.String(), "second")
}

func TestCLI_List_UserNotFound(t *testing.T) {
	var out, errOut bytes.Buffer
	users := &mockUserRepo{
		GetByExternalIDFunc: func(context.Context, string) (*domain.User, error) {
			return nil, nil
		},
	}
	c := New(newTestService(users, nil, nil, nil, nil, nil, nil), "alice", &out, &errOut)

	err := c.Run(context.Background(), []string{"list"})
	assert.ErrorIs(t, err, service.ErrNotFound)
}

// --- status ---

func TestCLI_Status_Success(t *testing.T) {
	var out, errOut bytes.Buffer
	meetings := &mockMeetingRepo{
		GetByIDForUserFunc: func(_ context.Context, id, userID int64) (*domain.Meeting, error) {
			return &domain.Meeting{ID: id, UserID: userID, Status: domain.StatusCompleted}, nil
		},
	}
	c := New(newTestService(nil, meetings, nil, nil, nil, nil, nil), "alice", &out, &errOut)

	err := c.Run(context.Background(), []string{"status", "42"})
	require.NoError(t, err)
	assert.Contains(t, out.String(), "Встреча 42")
	assert.Contains(t, out.String(), "completed")
}

func TestCLI_Status_NotFound(t *testing.T) {
	var out, errOut bytes.Buffer
	c := New(newTestService(nil, nil, nil, nil, nil, nil, nil), "alice", &out, &errOut)

	err := c.Run(context.Background(), []string{"status", "42"})
	assert.ErrorIs(t, err, service.ErrNotFound)
}

// --- get ---

func TestCLI_Get_WithData(t *testing.T) {
	var out, errOut bytes.Buffer
	meetings := &mockMeetingRepo{
		GetByIDForUserFunc: func(_ context.Context, id, userID int64) (*domain.Meeting, error) {
			return &domain.Meeting{ID: id, UserID: userID, Status: domain.StatusCompleted}, nil
		},
	}
	transcripts := &mockTranscriptRepo{
		GetByMeetingIDFunc: func(context.Context, int64) (*domain.Transcript, error) {
			return &domain.Transcript{Text: "hello transcript"}, nil
		},
	}
	summaries := &mockSummaryRepo{
		GetByMeetingIDFunc: func(context.Context, int64) (*domain.Summary, error) {
			return &domain.Summary{Text: "short summary"}, nil
		},
	}
	c := New(newTestService(nil, meetings, nil, transcripts, summaries, nil, nil), "alice", &out, &errOut)

	err := c.Run(context.Background(), []string{"get", "42"})
	require.NoError(t, err)
	assert.Contains(t, out.String(), "hello transcript")
	assert.Contains(t, out.String(), "short summary")
}

func TestCLI_Get_WithoutData(t *testing.T) {
	var out, errOut bytes.Buffer
	meetings := &mockMeetingRepo{
		GetByIDForUserFunc: func(_ context.Context, id, userID int64) (*domain.Meeting, error) {
			return &domain.Meeting{ID: id, UserID: userID, Status: domain.StatusCreated}, nil
		},
	}
	c := New(newTestService(nil, meetings, nil, nil, nil, nil, nil), "alice", &out, &errOut)

	err := c.Run(context.Background(), []string{"get", "42"})
	require.NoError(t, err)
	assert.Contains(t, out.String(), "(нет)")
}

func TestCLI_Get_NotFound(t *testing.T) {
	var out, errOut bytes.Buffer
	c := New(newTestService(nil, nil, nil, nil, nil, nil, nil), "alice", &out, &errOut)

	err := c.Run(context.Background(), []string{"get", "42"})
	assert.ErrorIs(t, err, service.ErrNotFound)
}

// --- find ---

func TestCLI_Find_NoKeyword(t *testing.T) {
	var out, errOut bytes.Buffer
	c := New(newTestService(nil, nil, nil, nil, nil, nil, nil), "alice", &out, &errOut)

	err := c.Run(context.Background(), []string{"find"})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "usage: find")
}

func TestCLI_Find_Empty(t *testing.T) {
	var out, errOut bytes.Buffer
	c := New(newTestService(nil, nil, nil, nil, nil, nil, nil), "alice", &out, &errOut)

	err := c.Run(context.Background(), []string{"find", "budget"})
	require.NoError(t, err)
	assert.Contains(t, out.String(), "Ничего не найдено")
}

func TestCLI_Find_WithResults(t *testing.T) {
	var out, errOut bytes.Buffer
	search := &mockSearchRepo{
		FindByKeywordFunc: func(context.Context, int64, string) ([]*domain.Meeting, error) {
			return []*domain.Meeting{{ID: 1, Title: "quarterly planning"}}, nil
		},
	}
	c := New(newTestService(nil, nil, nil, nil, nil, search, nil), "alice", &out, &errOut)

	err := c.Run(context.Background(), []string{"find", "planning"})
	require.NoError(t, err)
	assert.Contains(t, out.String(), "quarterly planning")
}

// --- chat ---

func TestCLI_Chat_Success(t *testing.T) {
	var out, errOut bytes.Buffer
	meetings := &mockMeetingRepo{
		GetByIDForUserFunc: func(_ context.Context, id, userID int64) (*domain.Meeting, error) {
			return &domain.Meeting{ID: id, UserID: userID}, nil
		},
	}
	transcripts := &mockTranscriptRepo{
		GetByMeetingIDFunc: func(context.Context, int64) (*domain.Transcript, error) {
			return &domain.Transcript{Text: "context text"}, nil
		},
	}
	llm := &mockLLMClient{
		AskFunc: func(context.Context, string, string) (string, error) {
			return "the answer is 42", nil
		},
	}
	c := New(newTestService(nil, meetings, nil, transcripts, nil, nil, llm), "alice", &out, &errOut)

	err := c.Run(context.Background(), []string{"chat", "1", "what is", "the answer?"})
	require.NoError(t, err)
	assert.Contains(t, out.String(), "the answer is 42")
}

func TestCLI_Chat_NoContext(t *testing.T) {
	var out, errOut bytes.Buffer
	meetings := &mockMeetingRepo{
		GetByIDForUserFunc: func(_ context.Context, id, userID int64) (*domain.Meeting, error) {
			return &domain.Meeting{ID: id, UserID: userID}, nil
		},
	}
	c := New(newTestService(nil, meetings, nil, nil, nil, nil, nil), "alice", &out, &errOut)

	err := c.Run(context.Background(), []string{"chat", "1", "question"})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "no transcript or summary")
}

func TestCLI_Chat_TooFewArgs(t *testing.T) {
	var out, errOut bytes.Buffer
	c := New(newTestService(nil, nil, nil, nil, nil, nil, nil), "alice", &out, &errOut)

	err := c.Run(context.Background(), []string{"chat", "1"})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "usage: chat")
}

// --- retry ---

func TestCLI_Retry_Success(t *testing.T) {
	var out, errOut bytes.Buffer
	meetings := &mockMeetingRepo{
		GetByIDForUserFunc: func(_ context.Context, id, userID int64) (*domain.Meeting, error) {
			return &domain.Meeting{ID: id, UserID: userID, Status: domain.StatusFailed}, nil
		},
	}
	tasks := &mockTaskRepo{
		RetryFunc: func(_ context.Context, meetingID int64, _ int) (*domain.Task, error) {
			return &domain.Task{ID: 7, MeetingID: meetingID, Attempts: 2}, nil
		},
	}
	c := New(newTestService(nil, meetings, tasks, nil, nil, nil, nil), "alice", &out, &errOut)

	err := c.Run(context.Background(), []string{"retry", "1"})
	require.NoError(t, err)
	assert.Contains(t, out.String(), "попытка 2")
}

func TestCLI_Retry_NotAllowed(t *testing.T) {
	var out, errOut bytes.Buffer
	meetings := &mockMeetingRepo{
		GetByIDForUserFunc: func(_ context.Context, id, userID int64) (*domain.Meeting, error) {
			return &domain.Meeting{ID: id, UserID: userID, Status: domain.StatusCompleted}, nil
		},
	}
	c := New(newTestService(nil, meetings, nil, nil, nil, nil, nil), "alice", &out, &errOut)

	err := c.Run(context.Background(), []string{"retry", "1"})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "нельзя перезапустить")
}

// --- CheckUserExists (заглушка) ---

func TestCLI_CheckUserExists_Stub(t *testing.T) {
	var out, errOut bytes.Buffer
	c := New(newTestService(nil, nil, nil, nil, nil, nil, nil), "alice", &out, &errOut)

	user, err := c.CheckUserExists(context.Background())
	assert.NoError(t, err)
	assert.Nil(t, user)
}
