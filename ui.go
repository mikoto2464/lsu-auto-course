package main

import (
	"fmt"
	"strconv"
	"strings"
)

func banner() {
	title := paint("丽水学院自动选课", sBold, sCyan) + "  " + paint("v"+version, sDim)
	inner := displayWidth("丽水学院自动选课  v" + version)
	sub := " Ctrl+C 随时退出 "
	top := g.TL + strings.Repeat(g.H, inner+2) + g.TR
	bottomFill := inner + 2 - displayWidth(sub)
	if bottomFill < 2 {
		bottomFill = 2
	}
	bottom := g.BL + strings.Repeat(g.H, bottomFill/2) + sub + strings.Repeat(g.H, bottomFill-bottomFill/2) + g.BR
	fmt.Println(paint(top, sDim))
	fmt.Println(paint(g.V, sDim) + " " + title + " " + paint(g.V, sDim))
	fmt.Println(paint(bottom, sDim))
}

func step(index, total int, text string) {
	label := fmt.Sprintf("[%d/%d] %s ", index, total, text)
	fill := termWidth() - displayWidth(label) - 1
	if fill < 3 {
		fill = 3
	}
	fmt.Println(paint(fmt.Sprintf("[%d/%d]", index, total), sBold, sCyan) + " " + text + " " + paint(strings.Repeat(g.H, fill), sCyan))
}

func info(format string, a ...any)    { fmt.Println(paint(g.Arrow, sCyan), fmt.Sprintf(format, a...)) }
func success(format string, a ...any) { fmt.Println(paint(g.OK, sGreen), fmt.Sprintf(format, a...)) }
func warn(format string, a ...any)    { fmt.Println(paint("!", sYellow), fmt.Sprintf(format, a...)) }
func fail(format string, a ...any) {
	fmt.Println(paint(g.Fail, sBold, sRed), fmt.Sprintf(format, a...))
}

// ask 提示输入；def 非空时显示默认值，回车即采用。
func ask(prompt, def string) (string, error) {
	if def != "" {
		fmt.Printf("%s %s: ", prompt, paint("("+def+")", sCyan))
	} else {
		fmt.Printf("%s: ", prompt)
	}
	s, err := readLine()
	if err != nil {
		return "", err
	}
	if s == "" {
		return def, nil
	}
	return s, nil
}

func askPassword(prompt string) (string, error) {
	fmt.Printf("%s %s: ", prompt, paint("(输入时不显示)", sDim))
	return readPassword()
}

func confirm(prompt string, def bool) (bool, error) {
	hint := "y/N"
	if def {
		hint = "Y/n"
	}
	for {
		s, err := ask(prompt+" "+paint("["+hint+"]", sDim), "")
		if err != nil {
			return false, err
		}
		switch strings.ToLower(s) {
		case "":
			return def, nil
		case "y", "yes":
			return true, nil
		case "n", "no":
			return false, nil
		}
	}
}

// askSeconds 输入非负秒数，回车使用默认值。
func askSeconds(prompt string, def float64) (float64, error) {
	for {
		s, err := ask(prompt+" "+paint("(秒)", sDim), strconv.FormatFloat(def, 'f', -1, 64))
		if err != nil {
			return 0, err
		}
		if v, err := strconv.ParseFloat(s, 64); err == nil && v >= 0 {
			return v, nil
		}
		warn("请输入不小于 0 的数字，例如 0.1")
	}
}

// chooseIndex 让用户输入 1..count 的序号；回车返回 -1。
func chooseIndex(prompt string, count int) (int, error) {
	for {
		s, err := ask(fmt.Sprintf("%s %s", prompt, paint(fmt.Sprintf("(1-%d，回车返回)", count), sDim)), "")
		if err != nil {
			return -1, err
		}
		if s == "" {
			return -1, nil
		}
		if n, err := strconv.Atoi(s); err == nil && n >= 1 && n <= count {
			return n - 1, nil
		}
		warn("序号无效，请重新输入")
	}
}

func actions(items ...string) {
	var parts []string
	for i := 0; i+1 < len(items); i += 2 {
		parts = append(parts, paint(items[i], sBold)+" "+items[i+1])
	}
	fmt.Println(strings.Join(parts, "  "))
}

// ---- 视图 -------------------------------------------------------------

func showCourseList(courses []SavedCourse, title string) {
	if len(courses) == 0 {
		fmt.Println(paint("（"+title+"为空，先添加课程吧）", sDim))
		return
	}
	t := &Table{
		Title: fmt.Sprintf("%s（%d 门）", title, len(courses)),
		Columns: []Column{
			{Title: "#", Right: true, Style: []string{sDim}, NoWrap: true},
			{Title: "课程号", Style: []string{sCyan}, NoWrap: true},
			{Title: "教学班"}, {Title: "教师"}, {Title: "时间"}, {Title: "地点"},
			{Title: "学分", Right: true, NoWrap: true}, {Title: "轮次", NoWrap: true},
		},
	}
	for i, c := range courses {
		t.Add(nil, C(strconv.Itoa(i+1)), C(c.ID), C(c.Name), C(formatTeachers(c.Teacher)),
			C(cleanText(c.Time)), C(cleanText(c.Location)), C(c.Score), C(c.Round()))
	}
	printLines(t.Render(termWidth()))
}

func showTabs(tabs []Tab) {
	t := &Table{Title: "可选分页", Columns: []Column{{Title: "#", Right: true, Style: []string{sDim}}, {Title: "分页"}}}
	for i, tab := range tabs {
		t.Add(nil, C(strconv.Itoa(i+1)), C(tab.Name))
	}
	printLines(t.Render(termWidth()))
}

func showSearchResults(courses []CourseSummary) {
	t := &Table{Title: "搜索结果", Columns: []Column{
		{Title: "#", Right: true, Style: []string{sDim}, NoWrap: true},
		{Title: "课程号", Style: []string{sCyan}, NoWrap: true},
		{Title: "课程名称"}, {Title: "学分", Right: true}, {Title: "教学班数", Right: true},
	}}
	for i, c := range courses {
		t.Add(nil, C(strconv.Itoa(i+1)), C(c.KchID), C(c.Kcmc), C(c.Credit), C(strconv.Itoa(len(c.Rows))))
	}
	printLines(t.Render(termWidth()))
}

// showClassOptions 展示一门课的全部教学班。教师、时间、地点等多段内容分行显示，空列自动隐藏，已满置灰。
func showClassOptions(course CourseSummary, options []ClassOption) {
	type col struct {
		Column
		get func(ClassOption) string
	}
	cols := []col{
		{Column{Title: "教学班", Style: []string{sBold}}, ClassOption.Name},
		{Column{Title: "教师"}, ClassOption.TeacherDisplay},
		{Column{Title: "上课时间"}, func(o ClassOption) string { return cleanText(o.Time()) }},
		{Column{Title: "上课地点"}, func(o ClassOption) string { return cleanText(o.Location()) }},
		{Column{Title: "已选/容量", Right: true, NoWrap: true}, ClassOption.Capacity},
	}
	for _, ec := range extraColumns {
		key := ec[1]
		cols = append(cols, col{Column{Title: ec[0]}, func(o ClassOption) string { return o.Get(key) }})
	}
	var shown []col
	for _, c := range cols {
		for _, o := range options {
			if c.get(o) != "" {
				shown = append(shown, c)
				break
			}
		}
	}

	t := &Table{
		Title:   fmt.Sprintf("%s  %s  ·  %s 学分  ·  共 %d 个教学班", course.KchID, course.Kcmc, or(course.Credit, "?"), len(options)),
		Columns: []Column{{Title: "#", Right: true, Style: []string{sDim}, NoWrap: true}},
		Boxed:   true,
	}
	for _, c := range shown {
		t.Columns = append(t.Columns, c.Column)
	}
	anyFull := false
	for i, o := range options {
		cells := []Cell{C(strconv.Itoa(i + 1))}
		for _, c := range shown {
			cells = append(cells, C(or(c.get(o), "-")))
		}
		var style []string
		if o.IsFull() {
			style, anyFull = []string{sDim}, true
			for j := range cells {
				cells[j].Style = style
			}
		}
		t.Add(style, cells...)
	}
	printLines(t.Render(termWidth()))
	if anyFull {
		fmt.Println(paint("灰色行表示人数已满", sDim))
	}
}

var statusStyle = map[Status][]string{
	StatusWaiting: {sDim},
	StatusRunning: {sYellow},
	StatusSuccess: {sBold, sGreen},
	StatusFailed:  {sBold, sRed},
	StatusStopped: {sMagenta},
}

func submitTable(states []TaskState, boxed bool) *Table {
	t := &Table{Boxed: boxed, Columns: []Column{
		{Title: "课程号", Style: []string{sCyan}, NoWrap: true},
		{Title: "教学班"},
		{Title: "状态", NoWrap: true},
		{Title: "次数", Right: true, NoWrap: true},
		{Title: "最近返回"},
	}}
	for _, s := range states {
		t.Add(nil, C(s.Course.ID), C(s.Course.Name), C(s.Status.String(), statusStyle[s.Status]...),
			C(strconv.Itoa(s.Attempts)), C(s.Message))
	}
	return t
}

// liveSubmitLines 提交过程中的实时表格。表格按终端宽度排版，不会被终端自动折行，
// 因此渲染出的行数就是屏幕上占用的行数，可以原地刷新。
func liveSubmitLines(states []TaskState) []string {
	width := termWidth()
	for i := range states {
		states[i].Message = truncate(strings.ReplaceAll(states[i].Message, "\n", " "), max(width/2, 20))
	}
	return submitTable(states, false).Render(width - 1)
}

func showSubmitSummary(states []TaskState) {
	ok := 0
	for _, s := range states {
		if s.Status == StatusSuccess {
			ok++
		}
	}
	style := []string{sBold, sRed}
	switch {
	case ok == len(states):
		style = []string{sBold, sGreen}
	case ok > 0:
		style = []string{sBold, sYellow}
	}
	t := submitTable(states, true)
	t.Title = "提交结果"
	printLines(t.Render(termWidth()))
	fmt.Println(paint(fmt.Sprintf("成功 %d / %d 门", ok, len(states)), style...))
}
