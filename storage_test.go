package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
)

func makeCourse(jxb string) SavedCourse {
	return SavedCourse{
		PostData: NewOrderedMap("jxb_ids", jxb, "xklc", "1"),
		ID:       "T001", Name: "大学英语-01", Score: "2", Time: "周一1-2节", Location: "A101", Teacher: "张老师",
	}
}

func TestCoursesRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "preload.json")
	courses := []SavedCourse{makeCourse("A"), makeCourse("B")}
	if err := saveCourses(path, courses); err != nil {
		t.Fatal(err)
	}
	got, err := loadCourses(path)
	if err != nil || !reflect.DeepEqual(got, courses) {
		t.Fatalf("got %+v, %v", got, err)
	}
	if runtime.GOOS != "windows" {
		if st, _ := os.Stat(path); st.Mode().Perm() != 0o600 {
			t.Errorf("perm = %v", st.Mode().Perm())
		}
	}
	if matches, _ := filepath.Glob(filepath.Join(filepath.Dir(path), "*.tmp")); len(matches) > 0 {
		t.Errorf("leftover temp files: %v", matches)
	}
}

func TestLoadLegacyFile(t *testing.T) {
	// 旧版 Python 写出的文件：BOM、重复记录、数字类型的学分/rwlx、字段顺序须保持
	path := filepath.Join(t.TempDir(), "preload.json")
	record := `{"post_data": {"jxb_ids": "DO1", "kch_id": "T001", "rwlx": 2, "xklc": "1"}, "id": "T001", "name": "n",
		"score": 2.0, "time": null, "location": "A", "teacher": "t"}`
	if err := os.WriteFile(path, []byte("\uFEFF["+record+","+record+"]"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := loadCourses(path)
	if err != nil || len(got) != 1 {
		t.Fatalf("got %+v, %v", got, err)
	}
	c := got[0]
	if c.Score != "2.0" || c.Time != "" || c.PostData.Value("rwlx") != "2" {
		t.Errorf("course = %+v", c)
	}
	if c.PostData.Encode() != "jxb_ids=DO1&kch_id=T001&rwlx=2&xklc=1" {
		t.Errorf("order lost: %s", c.PostData.Encode())
	}
}

func TestMissingFiles(t *testing.T) {
	dir := t.TempDir()
	if c, err := loadCourses(filepath.Join(dir, "nope.json")); c != nil || err != nil {
		t.Errorf("courses = %v, %v", c, err)
	}
	if c, err := loadCredentials(filepath.Join(dir, "nope.json")); c != nil || err != nil {
		t.Errorf("credentials = %v, %v", c, err)
	}
}

func TestInvalidCourseFiles(t *testing.T) {
	for _, content := range []string{
		`{"a": 1}`,
		`[{"id": "x"}]`,
		`[{"id":"x","name":"","score":"","time":"","location":"","teacher":"","post_data":{}}]`,
	} {
		path := filepath.Join(t.TempDir(), "preload.json")
		_ = os.WriteFile(path, []byte(content), 0o600)
		if _, err := loadCourses(path); err == nil {
			t.Errorf("%s: expected error", content)
		}
	}
}

func TestCredentialsRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data.json")
	cred := Credentials{MenuCode: "N253512", Username: "2024001", Password: "secret"}
	if err := saveCredentials(path, cred); err != nil {
		t.Fatal(err)
	}
	var raw map[string]string
	b, _ := os.ReadFile(path)
	_ = json.Unmarshal(b, &raw)
	if !reflect.DeepEqual(raw, map[string]string{"code": "N253512", "username": "2024001", "password": "secret"}) {
		t.Errorf("raw = %v", raw)
	}
	if got, err := loadCredentials(path); err != nil || *got != cred {
		t.Errorf("got %+v, %v", got, err)
	}
	// 旧版可能写入 code: null
	_ = os.WriteFile(path, []byte(`{"code": null, "username": "u", "password": "p"}`), 0o600)
	if got, _ := loadCredentials(path); got == nil || got.MenuCode != "" || got.Username != "u" {
		t.Errorf("got %+v", got)
	}
}

func TestResolveDataFiles(t *testing.T) {
	program, user := t.TempDir(), t.TempDir()
	t.Setenv("LSU_COURSE_HOME", "")
	if got := resolveDataFiles(false, program, user).Root; got != user {
		t.Errorf("default = %s", got)
	}
	if got := resolveDataFiles(true, program, user).Root; got != program {
		t.Errorf("portable = %s", got)
	}
	_ = os.WriteFile(filepath.Join(program, "preload.json"), []byte("[]"), 0o600)
	if got := resolveDataFiles(false, program, user).Root; got != program {
		t.Errorf("existing files = %s", got)
	}
	t.Setenv("LSU_COURSE_HOME", "/custom")
	if got := resolveDataFiles(true, program, user).Root; got != "/custom" {
		t.Errorf("env = %s", got)
	}
}
