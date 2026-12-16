package main

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"
)

var fast = SubmitSettings{MaxErrors: 3}

func course(jxb string) SavedCourse {
	return SavedCourse{ID: jxb, Name: jxb, PostData: NewOrderedMap("jxb_ids", jxb)}
}

// fakeClient 按课程脚本化返回：元素为 Row（接口返回）或 error。
type fakeClient struct {
	mu      sync.Mutex
	scripts map[string][]any
	calls   map[string]int
}

func newFake(scripts map[string][]any) *fakeClient {
	return &fakeClient{scripts: scripts, calls: map[string]int{}}
}

func (f *fakeClient) Submit(ctx context.Context, form *OrderedMap) (Row, error) {
	f.mu.Lock()
	jxb := form.Value("jxb_ids")
	script := f.scripts[jxb]
	step := script[min(f.calls[jxb], len(script)-1)]
	f.calls[jxb]++
	f.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err, ok := step.(error); ok {
		return nil, err
	}
	return step.(Row), nil
}

func runBoard(t *testing.T, client Submitter, settings SubmitSettings, courses ...SavedCourse) []TaskState {
	t.Helper()
	board := NewBoard(courses)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	SubmitAll(ctx, client, board, settings)
	return board.Snapshot()
}

func TestRetriesUntilSuccess(t *testing.T) {
	full := Row{"flag": "0", "msg": "人数已满"}
	client := newFake(map[string][]any{"A": {full, full, full, Row{"flag": "1"}}, "B": {Row{"flag": 1.0}}})
	states := runBoard(t, client, fast, course("A"), course("B"))
	if a := states[0]; a.Status != StatusSuccess || a.Attempts != 4 || a.Message != "选课成功" {
		t.Errorf("A = %+v", a)
	}
	if b := states[1]; b.Status != StatusSuccess || b.Attempts != 1 {
		t.Errorf("B = %+v", b)
	}
}

func TestDuplicatesSubmittedOnce(t *testing.T) {
	client := newFake(map[string][]any{"A": {Row{"flag": "1"}}})
	states := runBoard(t, client, fast, course("A"), course("A"))
	if len(states) != 1 || client.calls["A"] != 1 {
		t.Errorf("states=%d calls=%d", len(states), client.calls["A"])
	}
}

func TestGivesUpAfterConsecutiveErrors(t *testing.T) {
	client := newFake(map[string][]any{"A": {errors.New("boom")}, "B": {Row{"flag": "1"}}})
	states := runBoard(t, client, fast, course("A"), course("B"))
	if a := states[0]; a.Status != StatusFailed || a.Attempts != fast.MaxErrors {
		t.Errorf("A = %+v", a)
	}
	if states[1].Status != StatusSuccess {
		t.Errorf("B = %+v", states[1])
	}
}

func TestErrorsResetAfterValidResponse(t *testing.T) {
	e := errors.New("net")
	client := newFake(map[string][]any{"A": {e, e, Row{"flag": "0"}, e, e, Row{"flag": "1"}}})
	if s := runBoard(t, client, fast, course("A"))[0]; s.Status != StatusSuccess {
		t.Errorf("A = %+v", s)
	}
}

func TestSessionExpiredStopsEveryone(t *testing.T) {
	client := newFake(map[string][]any{"A": {ErrSessionExpired}, "B": {Row{"flag": "0", "msg": "未开放"}}})
	states := runBoard(t, client, SubmitSettings{RetryDelay: 10 * time.Millisecond, MaxErrors: 5}, course("A"), course("B"))
	for _, s := range states {
		if s.Status != StatusStopped || !strings.Contains(s.Message, "失效") {
			t.Errorf("%s = %+v", s.Course.ID, s)
		}
	}
}

func TestCancelMarksUnfinishedAsStopped(t *testing.T) {
	client := newFake(map[string][]any{"A": {Row{"flag": "0"}}})
	board := NewBoard([]SavedCourse{course("A")})
	ctx, cancel := context.WithCancel(context.Background())
	go func() { time.Sleep(60 * time.Millisecond); cancel() }()
	SubmitAll(ctx, client, board, SubmitSettings{RetryDelay: 10 * time.Millisecond, MaxErrors: 5})
	if s := board.Snapshot()[0]; s.Status != StatusStopped || s.Attempts < 2 {
		t.Errorf("A = %+v", s)
	}
}

func TestStaggerDelaysFirstRequest(t *testing.T) {
	client := newFake(map[string][]any{"A": {Row{"flag": "1"}}, "B": {Row{"flag": "1"}}})
	start := time.Now()
	runBoard(t, client, SubmitSettings{Stagger: 50 * time.Millisecond, MaxErrors: 1}, course("A"), course("B"))
	if elapsed := time.Since(start); elapsed < 50*time.Millisecond {
		t.Errorf("elapsed = %v", elapsed)
	}
}
