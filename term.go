package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"time"

	"golang.org/x/term"
)

// ---- 颜色 -------------------------------------------------------------

var (
	// ansiOn 终端支持 ANSI 光标控制（原地刷新、转圈提示）
	ansiOn = false
	// colorOn 输出颜色（ansiOn 且未设置 NO_COLOR）
	colorOn = false
	// g 界面字符；旧版 Windows 中文控制台下用 ASCII 代替制表符
	g = fancyGlyphs
)

type glyphs struct {
	H, V, HeavyH                       string
	TL, TR, BL, BR, TDown, TUp, TRight string
	TLeft, Cross                       string
	OK, Fail, Arrow, Ellipsis          string
	Spinner                            []string
}

var fancyGlyphs = glyphs{
	H: "─", V: "│", HeavyH: "━",
	TL: "╭", TR: "╮", BL: "╰", BR: "╯", TDown: "┬", TUp: "┴", TRight: "├", TLeft: "┤", Cross: "┼",
	OK: "✓", Fail: "✗", Arrow: "›", Ellipsis: "…",
	Spinner: []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"},
}

// asciiGlyphs 中文代码页下的旧版 conhost 会把制表符按双宽显示，导致表格错位。
var asciiGlyphs = glyphs{
	H: "-", V: "|", HeavyH: "=",
	TL: "+", TR: "+", BL: "+", BR: "+", TDown: "+", TUp: "+", TRight: "+", TLeft: "+", Cross: "+",
	OK: "+", Fail: "x", Arrow: ">", Ellipsis: "...",
	Spinner: []string{"|", "/", "-", "\\"},
}

const (
	sBold    = "1"
	sDim     = "2"
	sRed     = "31"
	sGreen   = "32"
	sYellow  = "33"
	sMagenta = "35"
	sCyan    = "36"
)

func initTerminal() {
	ansiOn = term.IsTerminal(int(os.Stdout.Fd())) && enableVirtualTerminal()
	colorOn = ansiOn && os.Getenv("NO_COLOR") == ""
	if legacyConsole() {
		g = asciiGlyphs
	}
}

func paint(s string, styles ...string) string {
	if !colorOn || len(styles) == 0 || s == "" {
		return s
	}
	codes := strings.Join(styles, ";")
	if codes == "" {
		return s
	}
	return "\x1b[" + codes + "m" + s + "\x1b[0m"
}

func termWidth() int {
	if w, _, err := term.GetSize(int(os.Stdout.Fd())); err == nil && w > 20 {
		return w
	}
	return 100
}

// ---- 显示宽度（中文等宽字符占 2 列） ------------------------------------

func runeWidth(r rune) int {
	switch {
	case r == 0 || r < 0x20 || (r >= 0x7f && r < 0xa0):
		return 0
	case r >= 0x300 && r <= 0x36f, r >= 0x200b && r <= 0x200f, r >= 0xfe00 && r <= 0xfe0f:
		return 0
	case r >= 0x1100 && r <= 0x115f,
		r >= 0x2e80 && r <= 0x303e,
		r >= 0x3041 && r <= 0x33ff,
		r >= 0x3400 && r <= 0x4dbf,
		r >= 0x4e00 && r <= 0x9fff,
		r >= 0xa000 && r <= 0xa4cf,
		r >= 0xac00 && r <= 0xd7a3,
		r >= 0xf900 && r <= 0xfaff,
		r >= 0xfe30 && r <= 0xfe4f,
		r >= 0xff00 && r <= 0xff60,
		r >= 0xffe0 && r <= 0xffe6,
		r >= 0x1f300 && r <= 0x1f64f,
		r >= 0x1f900 && r <= 0x1f9ff,
		r >= 0x20000 && r <= 0x3fffd:
		return 2
	}
	return 1
}

func displayWidth(s string) int {
	w := 0
	for _, r := range s {
		w += runeWidth(r)
	}
	return w
}

func padRight(s string, w int) string {
	if d := w - displayWidth(s); d > 0 {
		return s + strings.Repeat(" ", d)
	}
	return s
}

func padLeft(s string, w int) string {
	if d := w - displayWidth(s); d > 0 {
		return strings.Repeat(" ", d) + s
	}
	return s
}

// wrapText 按显示宽度折行，保留原有换行。
func wrapText(s string, width int) []string {
	var out []string
	for _, line := range strings.Split(s, "\n") {
		if width <= 0 || displayWidth(line) <= width {
			out = append(out, line)
			continue
		}
		var cur strings.Builder
		cw := 0
		for _, r := range line {
			rw := runeWidth(r)
			if cw+rw > width && cw > 0 {
				out = append(out, cur.String())
				cur.Reset()
				cw = 0
			}
			cur.WriteRune(r)
			cw += rw
		}
		out = append(out, cur.String())
	}
	return out
}

func truncate(s string, width int) string {
	if displayWidth(s) <= width {
		return s
	}
	var b strings.Builder
	w := 0
	for _, r := range s {
		if w+runeWidth(r) > width-displayWidth(g.Ellipsis) {
			break
		}
		b.WriteRune(r)
		w += runeWidth(r)
	}
	return b.String() + g.Ellipsis
}

// ---- 表格 -------------------------------------------------------------

type Cell struct {
	Text  string
	Style []string
}

func C(text string, style ...string) Cell { return Cell{Text: text, Style: style} }

type Column struct {
	Title  string
	Right  bool
	Style  []string
	NoWrap bool
}

type Table struct {
	Title    string
	Columns  []Column
	Rows     [][]Cell
	RowStyle [][]string // 整行样式（可选）
	Boxed    bool       // 圆角边框 + 行分隔线；否则为简洁样式
}

func (t *Table) Add(style []string, cells ...Cell) {
	t.Rows = append(t.Rows, cells)
	t.RowStyle = append(t.RowStyle, style)
}

// Render 渲染为若干行，自动收窄较宽的列以适应终端宽度。
func (t *Table) Render(maxWidth int) []string {
	n := len(t.Columns)
	widths := make([]int, n)
	minW := make([]int, n)
	for i, c := range t.Columns {
		widths[i] = displayWidth(c.Title)
		minW[i] = widths[i]
	}
	for _, row := range t.Rows {
		for i, cell := range row {
			for _, line := range strings.Split(cell.Text, "\n") {
				if w := displayWidth(line); w > widths[i] {
					widths[i] = w
				}
				if t.Columns[i].NoWrap && displayWidth(line) > minW[i] {
					minW[i] = displayWidth(line)
				}
			}
		}
	}
	for i := range minW {
		if !t.Columns[i].NoWrap && minW[i] < 4 {
			minW[i] = 4
		}
		if minW[i] > widths[i] {
			minW[i] = widths[i]
		}
	}

	overhead := 1 + 2*(n-1) // 简洁样式：行首 1 空格、列间 2 空格
	if t.Boxed {
		overhead = 1 + 3*n
	}
	for total := sum(widths) + overhead; total > maxWidth; total-- {
		best := -1
		for i := range widths {
			if widths[i] > minW[i] && (best < 0 || widths[i] > widths[best]) {
				best = i
			}
		}
		if best < 0 {
			break
		}
		widths[best]--
	}

	var lines []string
	if t.Title != "" {
		lines = append(lines, paint(t.Title, sBold))
	}
	border := func(l, m, r string) string {
		parts := make([]string, n)
		for i, w := range widths {
			parts[i] = strings.Repeat(g.H, w+2)
		}
		return paint(l+strings.Join(parts, m)+r, sDim)
	}
	renderRow := func(cells []Cell, rowStyle []string, header bool) {
		cols := make([][]string, n)
		height := 1
		for i := range t.Columns {
			text := ""
			if i < len(cells) {
				text = cells[i].Text
			}
			cols[i] = wrapText(text, widths[i])
			if len(cols[i]) > height {
				height = len(cols[i])
			}
		}
		for h := 0; h < height; h++ {
			parts := make([]string, n)
			for i, col := range t.Columns {
				text := ""
				if h < len(cols[i]) {
					text = cols[i][h]
				}
				if col.Right {
					text = padLeft(text, widths[i])
				} else {
					text = padRight(text, widths[i])
				}
				var style []string
				switch {
				case header:
					style = []string{sBold, sCyan}
				case i < len(cells) && len(cells[i].Style) > 0:
					style = cells[i].Style
				case len(rowStyle) > 0:
					style = rowStyle
				default:
					style = col.Style
				}
				parts[i] = paint(text, style...)
			}
			if t.Boxed {
				sep := paint(g.V, sDim)
				lines = append(lines, sep+" "+strings.Join(parts, " "+sep+" ")+" "+sep)
			} else {
				lines = append(lines, " "+strings.Join(parts, "  "))
			}
		}
	}

	header := make([]Cell, n)
	for i, c := range t.Columns {
		header[i] = Cell{Text: c.Title}
	}
	if t.Boxed {
		lines = append(lines, border(g.TL, g.TDown, g.TR))
		renderRow(header, nil, true)
		for r, row := range t.Rows {
			lines = append(lines, border(g.TRight, g.Cross, g.TLeft))
			renderRow(row, t.RowStyle[r], false)
		}
		lines = append(lines, border(g.BL, g.TUp, g.BR))
	} else {
		renderRow(header, nil, true)
		lines = append(lines, paint(" "+strings.Repeat(g.HeavyH, sum(widths)+2*(n-1)), sDim))
		for r, row := range t.Rows {
			renderRow(row, t.RowStyle[r], false)
		}
	}
	return lines
}

func sum(xs []int) int {
	s := 0
	for _, x := range xs {
		s += x
	}
	return s
}

func printLines(lines []string) {
	fmt.Println(strings.Join(lines, "\n"))
}

// ---- 原地刷新区域（提交时实时显示状态） -------------------------------

type liveArea struct{ lines int }

func (l *liveArea) draw(lines []string) {
	var b strings.Builder
	if l.lines > 0 {
		fmt.Fprintf(&b, "\x1b[%dF\x1b[J", l.lines)
	}
	b.WriteString(strings.Join(lines, "\n"))
	b.WriteByte('\n')
	fmt.Print(b.String())
	l.lines = len(lines)
}

func (l *liveArea) clear() {
	if l.lines > 0 {
		fmt.Printf("\x1b[%dF\x1b[J", l.lines)
		l.lines = 0
	}
}

// ---- 转圈提示 -----------------------------------------------------------

func withSpinner[T any](msg string, fn func() (T, error)) (T, error) {
	if !ansiOn {
		fmt.Println(paint(g.Arrow, sCyan), msg)
		return fn()
	}
	done := make(chan struct{})
	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		frames := g.Spinner
		for i := 0; ; i++ {
			fmt.Printf("\r%s %s", paint(frames[i%len(frames)], sCyan), msg)
			select {
			case <-done:
				fmt.Print("\r\x1b[K")
				return
			case <-time.After(90 * time.Millisecond):
			}
		}
	}()
	v, err := fn()
	close(done)
	<-stopped
	return v, err
}

// ---- 输入 -------------------------------------------------------------

var stdin = bufio.NewReader(os.Stdin)

// errQuit 输入流结束（Ctrl+D / 管道读完），按退出处理。
var errQuit = fmt.Errorf("输入已结束")

func readLine() (string, error) {
	s, err := stdin.ReadString('\n')
	if err != nil && (err != io.EOF || s == "") {
		return "", errQuit
	}
	return strings.TrimSpace(strings.TrimPrefix(s, "\uFEFF")), nil
}

func readPassword() (string, error) {
	fd := int(os.Stdin.Fd())
	if term.IsTerminal(fd) {
		// 输入密码时关闭了回显；若此时按 Ctrl+C，先恢复终端状态再退出，避免之后输入不可见
		if state, err := term.GetState(fd); err == nil {
			sig := make(chan os.Signal, 1)
			signal.Notify(sig, os.Interrupt)
			done := make(chan struct{})
			defer func() { signal.Stop(sig); close(done) }()
			go func() {
				select {
				case <-sig:
					_ = term.Restore(fd, state)
					fmt.Println()
					os.Exit(130)
				case <-done:
				}
			}()
		}
		b, err := term.ReadPassword(fd)
		fmt.Println()
		if err != nil {
			return "", errQuit
		}
		return strings.TrimSpace(string(b)), nil
	}
	return readLine()
}
