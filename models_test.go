package main

import (
	"strings"
	"testing"
)

func TestCleanText(t *testing.T) {
	cases := map[string]string{
		"": "",
		"星期一第1-2节{1-16周}<br/>星期三第3-4节{1-16周}": "星期一第1-2节{1-16周}\n星期三第3-4节{1-16周}",
		"A101;A101; B202 ":    "A101\nB202",
		"<span>x</span><BR>y": "x\ny",
	}
	for in, want := range cases {
		if got := cleanText(in); got != want {
			t.Errorf("cleanText(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestFormatTeachers(t *testing.T) {
	cases := map[string]string{
		"2005001/张三/副教授;2010002/李四/讲师": "张三（副教授）\n李四（讲师）",
		"2005001/张三": "张三",
		"张三":         "张三",
		"":           "",
	}
	for in, want := range cases {
		if got := formatTeachers(in); got != want {
			t.Errorf("formatTeachers(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestClassOptionFields(t *testing.T) {
	o := ClassOption{
		Row:    Row{"jxbmc": "大学英语-01", "xf": "2.0", "yxzrs": "60", "kcxzmc": ""},
		Detail: Row{"jsxx": "1/张三/讲师", "sksj": "星期一第1-2节", "jxdd": "A101", "jxbrl": 60.0, "kcxzmc": "通识选修"},
	}
	if o.Teacher() != "1/张三/讲师" || o.TeacherDisplay() != "张三（讲师）" || o.Get("xf") != "2.0" {
		t.Errorf("fields wrong: %+v", o)
	}
	if o.Capacity() != "60/60" || !o.IsFull() || o.Get("kcxzmc") != "通识选修" {
		t.Errorf("capacity=%q full=%v kcxzmc=%q", o.Capacity(), o.IsFull(), o.Get("kcxzmc"))
	}
	empty := ClassOption{Row: Row{}, Detail: Row{}}
	if empty.Capacity() != "" || empty.IsFull() {
		t.Error("empty option")
	}
}

func TestOrderedMap(t *testing.T) {
	m := NewOrderedMap("b", "1", "a", "2", "c", "3")
	m.Set("a", "x")
	m.Delete("b")
	m.Set("d", "a b+&")
	if got := m.Encode(); got != "a=x&c=3&d=a+b%2B%26" {
		t.Errorf("encode = %s", got)
	}
	other := NewOrderedMap("d", "a b+&", "c", "3", "a", "x")
	if m.CanonicalKey() != other.CanonicalKey() {
		t.Error("canonical key should ignore order")
	}
	b, _ := m.MarshalJSON()
	back := NewOrderedMap()
	if err := back.UnmarshalJSON(b); err != nil || back.Encode() != m.Encode() {
		t.Errorf("roundtrip = %s, %v", back.Encode(), err)
	}
}

func TestTableFitsWidth(t *testing.T) {
	tb := &Table{Boxed: true, Columns: []Column{{Title: "#"}, {Title: "教学班"}, {Title: "上课时间"}}}
	tb.Add(nil, C("1"), C("大学英语-01"), C(strings.Repeat("星期一第1-2节{1-16周}", 5)))
	for _, line := range tb.Render(60) {
		if w := displayWidth(stripANSI(line)); w > 60 {
			t.Errorf("line too wide (%d): %s", w, line)
		}
	}
}

func stripANSI(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == 0x1b {
			for i < len(s) && s[i] != 'm' {
				i++
			}
			continue
		}
		b.WriteByte(s[i])
	}
	return b.String()
}
