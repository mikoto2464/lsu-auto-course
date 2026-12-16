package main

import (
	"bufio"
	"context"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// runApp 以脚本化的键盘输入运行完整交互流程。
func runApp(t *testing.T, dir, input string) int {
	t.Helper()
	old := stdin
	stdin = bufio.NewReader(strings.NewReader(input))
	t.Cleanup(func() { stdin = old })
	settings := defaultSubmitSettings()
	settings.RetryDelay = 0
	code, err := NewApp(DataFiles{Root: dir}, settings).Run(context.Background())
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	return code
}

func TestAppPreselectThenSubmitNextDay(t *testing.T) {
	fakeServer(t, http.StatusFound)
	dir := t.TempDir()

	// 前一天：输入账号 → 保存 → 轮次 1 → 第 2 个分页 → 搜索 T00 → 选第 1 门课 → 第 1 个教学班 → 回车返回 → Q 保存退出
	if code := runApp(t, dir, "2024001\npw\ny\n1\n2\nT00\n1\n1\n\nQ\n"); code != 0 {
		t.Fatalf("exit = %d", code)
	}
	courses, err := loadCourses(filepath.Join(dir, "preload.json"))
	if err != nil || len(courses) != 1 {
		t.Fatalf("courses = %+v, %v", courses, err)
	}
	c := courses[0]
	if c.ID != "T001" || c.Name != "大学英语-01" || c.PostData.Value("jxb_ids") != "DO1" || c.Round() != "1" || c.Teacher != "1/张三/讲师" {
		t.Errorf("course = %+v", c)
	}
	if cred, _ := loadCredentials(filepath.Join(dir, "data.json")); cred == nil || cred.MenuCode != "N253512" {
		t.Errorf("credentials = %+v", cred)
	}

	// 选课当天：自动登录 → 回车直接提交 → 回车使用默认轮询间隔
	if code := runApp(t, dir, "\n\n"); code != 0 {
		t.Fatalf("submit exit = %d", code)
	}
}

func TestAppDirectSubmitWithoutPreselect(t *testing.T) {
	fakeServer(t, http.StatusFound)
	dir := t.TempDir()
	// 不保存账号；选课 → S 立即提交
	if code := runApp(t, dir, "2024001\npw\nn\n1\n2\nT00\n1\n1\n\nS\n0.05\n"); code != 0 {
		t.Fatalf("exit = %d", code)
	}
	if _, err := os.Stat(filepath.Join(dir, "data.json")); !os.IsNotExist(err) {
		t.Error("credentials should not be saved")
	}
}

func TestAppQuitOnEOF(t *testing.T) {
	fakeServer(t, http.StatusFound)
	old := stdin
	stdin = bufio.NewReader(strings.NewReader("2024001\n"))
	t.Cleanup(func() { stdin = old })
	if _, err := NewApp(DataFiles{Root: t.TempDir()}, defaultSubmitSettings()).Run(context.Background()); err != errQuit {
		t.Fatalf("err = %v", err)
	}
}
