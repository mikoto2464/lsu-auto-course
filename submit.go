package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

// 并发提交引擎：每门课一个 goroutine，按 Stagger 错开首发，失败后隔 RetryDelay 重试，
// 直到成功、被用户中断（Ctrl+C），或遇到需要全局停止的错误（登录失效、限流）。

type Status int

const (
	StatusWaiting Status = iota
	StatusRunning
	StatusSuccess
	StatusFailed
	StatusStopped
)

func (s Status) String() string {
	return [...]string{"等待", "提交中", "成功", "放弃", "已停止"}[s]
}

func (s Status) Finished() bool { return s >= StatusSuccess }

type TaskState struct {
	Course   SavedCourse
	Status   Status
	Attempts int
	Message  string
}

// Submitter 便于测试替换的提交接口。
type Submitter interface {
	Submit(ctx context.Context, form *OrderedMap) (Row, error)
}

// Board 提交过程中的共享状态，界面通过 Snapshot 实时读取。
type Board struct {
	mu     sync.Mutex
	states []*TaskState
}

// NewBoard 为每门课建立状态（按表单去重）。
func NewBoard(courses []SavedCourse) *Board {
	b := &Board{}
	seen := map[string]bool{}
	for _, c := range courses {
		if key := c.Key(); !seen[key] {
			seen[key] = true
			b.states = append(b.states, &TaskState{Course: c})
		}
	}
	return b
}

func (b *Board) Snapshot() []TaskState {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := make([]TaskState, len(b.states))
	for i, s := range b.states {
		out[i] = *s
	}
	return out
}

func (b *Board) update(s *TaskState, fn func(*TaskState)) {
	b.mu.Lock()
	fn(s)
	b.mu.Unlock()
}

func responseMessage(r Row) string {
	if m := r.Str("msg"); m != "" {
		return m
	}
	if m := r.Str("message"); m != "" {
		return m
	}
	return "flag=" + r.Str("flag")
}

func sleepCtx(ctx context.Context, d time.Duration) bool {
	if d <= 0 {
		return ctx.Err() == nil
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-t.C:
		return true
	}
}

// SubmitAll 并发提交并原地更新 Board；ctx 取消（Ctrl+C）时未完成的任务标为已停止。
func SubmitAll(ctx context.Context, client Submitter, board *Board, settings SubmitSettings) {
	stopCtx, stopAll := context.WithCancel(ctx)
	defer stopAll()
	var reasonMu sync.Mutex
	stopReason := ""

	var wg sync.WaitGroup
	for i, state := range board.states {
		wg.Add(1)
		go func(state *TaskState, delay time.Duration) {
			defer wg.Done()
			finish := func(status Status, msg string) {
				board.update(state, func(s *TaskState) { s.Status, s.Message = status, msg })
			}
			defer func() {
				board.update(state, func(s *TaskState) {
					if !s.Status.Finished() {
						reasonMu.Lock()
						s.Status, s.Message = StatusStopped, or(stopReason, "已停止")
						reasonMu.Unlock()
					}
				})
			}()

			if !sleepCtx(stopCtx, delay) {
				return
			}
			errCount := 0
			for stopCtx.Err() == nil {
				board.update(state, func(s *TaskState) { s.Attempts++; s.Status = StatusRunning })
				data, err := client.Submit(stopCtx, state.Course.PostData)
				switch {
				case errors.Is(err, ErrSessionExpired) || errors.Is(err, ErrRateLimited):
					reasonMu.Lock()
					if stopReason == "" {
						stopReason = err.Error()
					}
					reasonMu.Unlock()
					stopAll()
					return
				case stopCtx.Err() != nil:
					return
				case err != nil:
					errCount++
					if errCount >= settings.MaxErrors {
						finish(StatusFailed, fmt.Sprintf("连续 %d 次出错，请到教务系统核对：%v", errCount, err))
						return
					}
					finish(StatusRunning, "出错，重试中："+err.Error())
				default:
					errCount = 0
					if data.Str("flag") == "1" {
						finish(StatusSuccess, "选课成功")
						return
					}
					finish(StatusRunning, responseMessage(data))
				}
				if !sleepCtx(stopCtx, settings.RetryDelay) {
					return
				}
			}
		}(state, time.Duration(i)*settings.Stagger)
	}
	wg.Wait()
}
