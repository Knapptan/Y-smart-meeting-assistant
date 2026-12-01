//go:build integration

package repository

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"sync"
	"testing"

	"github.com/Knapptan/Y-smart-meeting-assistant/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var testDB *DB

// TestMain подключается к БД и применяет миграции один раз на весь пакет.
// Без TEST_DB_DSN все тесты пакета не запускаются.
func TestMain(m *testing.M) {
	dsn := os.Getenv("TEST_DB_DSN")
	if dsn == "" {
		fmt.Println("TEST_DB_DSN not set, skipping integration tests")
		os.Exit(0)
	}

	db, err := Open(dsn)
	if err != nil {
		fmt.Fprintf(os.Stderr, "open db: %v\n", err)
		os.Exit(1)
	}

	if err := db.Migrate("../../migrations"); err != nil {
		fmt.Fprintf(os.Stderr, "migrate: %v\n", err)
		_ = db.Close()
		os.Exit(1)
	}

	testDB = db
	code := m.Run()
	_ = db.Close()
	os.Exit(code)
}

// truncate очищает таблицы между тестами.
func truncate(t *testing.T) {
	t.Helper()
	_, err := testDB.Exec(
		`TRUNCATE users, meetings, tasks, transcripts, summaries RESTART IDENTITY CASCADE`)
	require.NoError(t, err, "truncate failed")
}

// TestIntegration_CreateMeetingWithTask проверяет, что встреча и задача
// создаются атомарно (транзакция) и обе записи видны в БД.
func TestIntegration_CreateMeetingWithTask(t *testing.T) {
	truncate(t)
	ctx := context.Background()

	users := NewUserRepo(testDB)
	meetings := NewMeetingRepo(testDB)

	user, err := users.GetOrCreate(ctx, "alice")
	require.NoError(t, err)
	require.NotZero(t, user.ID)

	m := &domain.Meeting{
		UserID:   user.ID,
		Title:    "test meeting",
		Status:   domain.StatusCreated,
		FilePath: "/tmp/a.txt",
	}
	task, err := meetings.CreateMeetingWithTask(ctx, m)
	require.NoError(t, err)
	require.NotNil(t, task)

	assert.NotZero(t, m.ID)
	assert.NotZero(t, task.ID)
	assert.Equal(t, m.ID, task.MeetingID)
	assert.Equal(t, domain.StatusCreated, task.Status)

	// Встреча читается обратно
	got, err := meetings.GetByID(ctx, m.ID)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, "test meeting", got.Title)
	assert.Equal(t, user.ID, got.UserID)
	assert.Equal(t, domain.StatusCreated, got.Status)

	// Транзакция действительно создала задачу
	var cnt int
	err = testDB.QueryRow(`SELECT COUNT(*) FROM tasks WHERE meeting_id = $1`, m.ID).Scan(&cnt)
	require.NoError(t, err)
	assert.Equal(t, 1, cnt, "должна быть создана ровно одна задача")
}

// TestIntegration_UserIsolation проверяет, что встречи изолированы по user_id
// на уровне репозитория (GetByIDForUser / ListByUser).
func TestIntegration_UserIsolation(t *testing.T) {
	truncate(t)
	ctx := context.Background()

	users := NewUserRepo(testDB)
	meetings := NewMeetingRepo(testDB)

	alice, err := users.GetOrCreate(ctx, "alice")
	require.NoError(t, err)
	bob, err := users.GetOrCreate(ctx, "bob")
	require.NoError(t, err)

	mAlice := &domain.Meeting{
		UserID:   alice.ID,
		Title:    "alice meeting",
		Status:   domain.StatusCreated,
		FilePath: "/a",
	}
	_, err = meetings.CreateMeetingWithTask(ctx, mAlice)
	require.NoError(t, err)

	// alice видит свою встречу
	got, err := meetings.GetByIDForUser(ctx, mAlice.ID, alice.ID)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, mAlice.ID, got.ID)

	// bob НЕ видит встречу alice
	got, err = meetings.GetByIDForUser(ctx, mAlice.ID, bob.ID)
	require.NoError(t, err)
	assert.Nil(t, got, "bob не должен видеть встречу alice")

	// ListByUser у bob пустой
	bobMeetings, err := meetings.ListByUser(ctx, bob.ID)
	require.NoError(t, err)
	assert.Empty(t, bobMeetings)

	// ListByUser у alice — одна встреча
	aliceMeetings, err := meetings.ListByUser(ctx, alice.ID)
	require.NoError(t, err)
	require.Len(t, aliceMeetings, 1)
	assert.Equal(t, mAlice.ID, aliceMeetings[0].ID)
}

// TestIntegration_FindByKeyword проверяет поиск по транскрипции/выжимке
// с фильтрацией по user_id.
func TestIntegration_FindByKeyword(t *testing.T) {
	truncate(t)
	ctx := context.Background()

	users := NewUserRepo(testDB)
	meetings := NewMeetingRepo(testDB)
	transcripts := NewTranscriptRepo(testDB)
	search := NewSearchRepo(testDB)

	alice, err := users.GetOrCreate(ctx, "alice")
	require.NoError(t, err)
	bob, err := users.GetOrCreate(ctx, "bob")
	require.NoError(t, err)

	mAlice := &domain.Meeting{UserID: alice.ID, Title: "planning", Status: domain.StatusCreated, FilePath: "/a"}
	_, err = meetings.CreateMeetingWithTask(ctx, mAlice)
	require.NoError(t, err)

	mBob := &domain.Meeting{UserID: bob.ID, Title: "other", Status: domain.StatusCreated, FilePath: "/b"}
	_, err = meetings.CreateMeetingWithTask(ctx, mBob)
	require.NoError(t, err)

	require.NoError(t, transcripts.Save(ctx, &domain.Transcript{
		MeetingID: mAlice.ID,
		Text:      "обсудили бюджет на маркетинг",
	}))
	require.NoError(t, transcripts.Save(ctx, &domain.Transcript{
		MeetingID: mBob.ID,
		Text:      "обсудили бюджет на разработку",
	}))

	// alice ищет "маркетинг" — находит только свою встречу
	results, err := search.FindByKeyword(ctx, alice.ID, "маркетинг")
	require.NoError(t, err)
	require.Len(t, results, 1)
	assert.Equal(t, mAlice.ID, results[0].ID)

	// bob не находит "маркетинг" (у него другая встреча)
	results, err = search.FindByKeyword(ctx, bob.ID, "маркетинг")
	require.NoError(t, err)
	assert.Empty(t, results)

	// По "бюджет" у alice находит только её встречу
	results, err = search.FindByKeyword(ctx, alice.ID, "бюджет")
	require.NoError(t, err)
	require.Len(t, results, 1)
	assert.Equal(t, mAlice.ID, results[0].ID)
}

// TestIntegration_TaskNextPendingSkipLocked проверяет, что два параллельных
// воркера получают разные задачи благодаря FOR UPDATE SKIP LOCKED.
func TestIntegration_TaskNextPendingSkipLocked(t *testing.T) {
	truncate(t)
	ctx := context.Background()

	users := NewUserRepo(testDB)
	meetings := NewMeetingRepo(testDB)
	tasks := NewTaskRepo(testDB)

	user, err := users.GetOrCreate(ctx, "alice")
	require.NoError(t, err)

	// Создаём 5 задач (5 встреч → 5 задач в status='created')
	const total = 5
	for i := 0; i < total; i++ {
		m := &domain.Meeting{
			UserID:   user.ID,
			Title:    fmt.Sprintf("m%d", i),
			Status:   domain.StatusCreated,
			FilePath: "/a",
		}
		_, err := meetings.CreateMeetingWithTask(ctx, m)
		require.NoError(t, err)
	}

	// Два «воркера» одновременно забирают задачи
	var wg sync.WaitGroup
	type result struct {
		task *domain.Task
		err  error
	}
	results := make([]result, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			task, _, err := tasks.NextPending(ctx)
			results[idx] = result{task: task, err: err}
		}(i)
	}
	wg.Wait()

	for i, r := range results {
		require.NoError(t, r.err, "воркер %d", i)
		require.NotNil(t, r.task, "воркер %d должен получить задачу", i)
	}
	assert.NotEqual(t, results[0].task.ID, results[1].task.ID,
		"два воркера не должны получить одну и ту же задачу (SKIP LOCKED)")

	// После двух NextPending осталось 3 задачи в created
	var remaining int
	err = testDB.QueryRow(`SELECT COUNT(*) FROM tasks WHERE status = 'created'`).Scan(&remaining)
	require.NoError(t, err)
	assert.Equal(t, total-2, remaining)

	// Вызванные задачи перешли в processing
	var processing int
	err = testDB.QueryRow(`SELECT COUNT(*) FROM tasks WHERE status = 'processing'`).Scan(&processing)
	require.NoError(t, err)
	assert.Equal(t, 2, processing)
}

// Заглушка, чтобы избежать unused import sql в некоторых версиях компилятора.
var _ = sql.ErrNoRows
