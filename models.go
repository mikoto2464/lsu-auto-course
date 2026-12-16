package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// flexString 接受字符串、数字、null（旧版清单中学分等字段可能是数字）。
type flexString string

func (f *flexString) UnmarshalJSON(b []byte) error {
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return err
	}
	if v == nil {
		*f = ""
	} else {
		*f = flexString(fmt.Sprint(v))
	}
	return nil
}

// Tab 选课页面上的一个分页（如“通识选修课”“专业课”）。
type Tab struct {
	Name, Kklxdm, XkkzID, NjdmID, ZyhID, XkkzXh string
}

// SelectionPage 自主选课首页解析结果。
type SelectionPage struct {
	Fields map[string]string // 页面上的全部隐藏域
	Tabs   []Tab
}

func (p *SelectionPage) DefaultRound() string { return p.Fields["xklc"] }

func (p *SelectionPage) Term() string {
	if p.Fields["xkxnm"] == "" {
		return "未知学期"
	}
	return fmt.Sprintf("%s 学年 / 学期代码 %s", p.Fields["xkxnm"], p.Fields["xkxqm"])
}

// field 页面隐藏域，缺省时返回 def。
func (p *SelectionPage) field(key, def string) string {
	if v, ok := p.Fields[key]; ok {
		return v
	}
	return def
}

// Row 接口返回的一行 JSON。
type Row map[string]any

// Str 字段的字符串形式（数字按字面量，null/缺失为空串）。
func (r Row) Str(key string) string {
	v, ok := r[key]
	if !ok || v == nil {
		return ""
	}
	return fmt.Sprint(v)
}

// CourseSummary 搜索结果中的一门课程（可能包含多个教学班）。
type CourseSummary struct {
	KchID, Kcmc, Credit string
	Rows                []Row // 每行一个教学班
}

// ClassOption 一个可选的教学班：搜索结果行 + 教学班详情。
type ClassOption struct {
	Row, Detail Row
}

// extraColumns 教学班表格中可能出现的附加列（标题, 字段名），接口返回为空的列不显示。
var extraColumns = [][2]string{
	{"校区", "xqumc"},
	{"开课学院", "kkxymc"},
	{"课程性质", "kcxzmc"},
	{"课程类别", "kclbmc"},
	{"教学模式", "jxms"},
	{"授课方式", "skfsmc"},
	{"考核方式", "khfsmc"},
	{"备注", "xkbz"},
}

// Get 优先取教学班详情，其次取搜索结果行，已整理为纯文本。
func (o ClassOption) Get(key string) string {
	if v := cleanText(o.Detail.Str(key)); v != "" {
		return v
	}
	return cleanText(o.Row.Str(key))
}

func (o ClassOption) Name() string    { return o.Row.Str("jxbmc") }
func (o ClassOption) Teacher() string { return o.Detail.Str("jsxx") } // 保存到清单的原始教师信息
func (o ClassOption) Location() string {
	return o.Detail.Str("jxdd")
}

func (o ClassOption) Time() string {
	if v := o.Detail.Str("sksj"); v != "" {
		return v
	}
	return o.Row.Str("sksj")
}

func (o ClassOption) TeacherDisplay() string {
	if v := o.Detail.Str("jsxx"); v != "" {
		return formatTeachers(v)
	}
	return formatTeachers(o.Row.Str("jsxx"))
}

// Capacity 已选/容量，接口没给就留空。
func (o ClassOption) Capacity() string {
	taken, total := o.Get("yxzrs"), o.Get("jxbrl")
	if taken == "" && total == "" {
		return ""
	}
	return or(taken, "?") + "/" + or(total, "?")
}

func (o ClassOption) IsFull() bool {
	taken, err1 := strconv.Atoi(o.Get("yxzrs"))
	total, err2 := strconv.Atoi(o.Get("jxbrl"))
	return err1 == nil && err2 == nil && taken >= total
}

func or(s, def string) string {
	if s == "" {
		return def
	}
	return s
}

var (
	brRe  = regexp.MustCompile(`(?i)<br\s*/?>`)
	tagRe = regexp.MustCompile(`<[^>]+>`)
)

// cleanText 接口字段常夹带 <br/> 与分号分隔的多段内容，统一整理为多行纯文本（去重、去空行）。
func cleanText(s string) string {
	s = tagRe.ReplaceAllString(brRe.ReplaceAllString(s, "\n"), "")
	var lines []string
	seen := map[string]bool{}
	for _, part := range strings.Split(s, "\n") {
		for _, line := range strings.Split(part, ";") {
			if line = strings.TrimSpace(line); line != "" && !seen[line] {
				seen[line] = true
				lines = append(lines, line)
			}
		}
	}
	return strings.Join(lines, "\n")
}

// formatTeachers jsxx 形如 “工号/姓名/职称;工号/姓名/职称”，整理为 “姓名（职称）”。
func formatTeachers(s string) string {
	var names []string
	for _, item := range strings.Split(cleanText(s), "\n") {
		var parts []string
		for _, p := range strings.Split(item, "/") {
			if p = strings.TrimSpace(p); p != "" {
				parts = append(parts, p)
			}
		}
		switch {
		case len(parts) >= 3:
			names = append(names, parts[1]+"（"+parts[2]+"）")
		case len(parts) == 2:
			names = append(names, parts[1])
		case len(parts) == 1:
			names = append(names, parts[0])
		}
	}
	return strings.Join(names, "\n")
}

// SavedCourse 预选清单中的一条记录，PostData 即正式提交时发送的表单。字段与旧版 preload.json 兼容。
type SavedCourse struct {
	PostData *OrderedMap `json:"post_data"`
	ID       string      `json:"id"`
	Name     string      `json:"name"`
	Score    string      `json:"score"`
	Time     string      `json:"time"`
	Location string      `json:"location"`
	Teacher  string      `json:"teacher"`
}

// Key 去重键：表单内容完全相同即视为同一门。
func (c SavedCourse) Key() string { return c.PostData.CanonicalKey() }

func (c SavedCourse) Round() string { return c.PostData.Value("xklc") }

func parseSavedCourse(data []byte) (SavedCourse, error) {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return SavedCourse{}, errors.New("课程记录字段不完整")
	}
	for _, k := range []string{"id", "name", "score", "time", "location", "teacher", "post_data"} {
		if _, ok := raw[k]; !ok {
			return SavedCourse{}, errors.New("课程记录字段不完整")
		}
	}
	post := NewOrderedMap()
	if err := json.Unmarshal(raw["post_data"], post); err != nil || post.Value("jxb_ids") == "" {
		return SavedCourse{}, errors.New("课程记录缺少教学班信息")
	}
	str := func(k string) string {
		var f flexString
		_ = json.Unmarshal(raw[k], &f)
		return string(f)
	}
	return SavedCourse{
		PostData: post, ID: str("id"), Name: str("name"), Score: str("score"),
		Time: str("time"), Location: str("location"), Teacher: str("teacher"),
	}, nil
}
