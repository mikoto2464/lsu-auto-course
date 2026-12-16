package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// readFile 读取文件；不存在时返回 (nil, nil)。兼容 Windows 记事本写入的 BOM。
func readFile(path string) ([]byte, error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return bytes.TrimPrefix(b, []byte("\uFEFF")), nil
}

// writeJSON 先写临时文件再替换，避免中途退出留下半个文件；权限 600（含明文密码）。
func writeJSON(path string, v any) error {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(buf.Bytes()); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmp.Name(), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// Credentials 对应 data.json：{"code": 菜单代码, "username": 学号, "password": 密码}。
type Credentials struct {
	MenuCode string `json:"code"`
	Username string `json:"username"`
	Password string `json:"password"`
}

func loadCredentials(path string) (*Credentials, error) {
	b, err := readFile(path)
	if err != nil || b == nil {
		return nil, err
	}
	var raw struct {
		Code     flexString `json:"code"`
		Username flexString `json:"username"`
		Password flexString `json:"password"`
	}
	if err := json.Unmarshal(b, &raw); err != nil || raw.Username == "" || raw.Password == "" {
		return nil, nil //nolint:nilerr // 格式不对按未保存处理，重新输入即可
	}
	return &Credentials{MenuCode: string(raw.Code), Username: string(raw.Username), Password: string(raw.Password)}, nil
}

func saveCredentials(path string, c Credentials) error { return writeJSON(path, c) }

// loadCourses 读取预选清单并去重；格式不对时返回错误。
func loadCourses(path string) ([]SavedCourse, error) {
	b, err := readFile(path)
	if err != nil || b == nil {
		return nil, err
	}
	var items []json.RawMessage
	if err := json.Unmarshal(b, &items); err != nil {
		return nil, fmt.Errorf("清单不是列表")
	}
	seen := map[string]bool{}
	var courses []SavedCourse
	for _, item := range items {
		c, err := parseSavedCourse(item)
		if err != nil {
			return nil, err
		}
		if key := c.Key(); !seen[key] {
			seen[key] = true
			courses = append(courses, c)
		}
	}
	return courses, nil
}

func saveCourses(path string, courses []SavedCourse) error {
	if courses == nil {
		courses = []SavedCourse{}
	}
	return writeJSON(path, courses)
}
