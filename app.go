package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"time"
)

const maxLoginAttempts = 3

// App 交互式选课流程：登录 → 维护预选清单 → 并发提交。
type App struct {
	files    DataFiles
	settings SubmitSettings
	client   *Client
	courses  []SavedCourse
	page     *SelectionPage
	xklc     string
}

func NewApp(files DataFiles, settings SubmitSettings) *App {
	return &App{files: files, settings: settings, client: NewClient()}
}

// Run 返回进程退出码。
func (a *App) Run(ctx context.Context) (int, error) {
	banner()
	info("数据目录：%s", a.files.Root)
	a.loadCourses()

	step(1, 3, "登录")
	if err := a.login(ctx); err != nil {
		return 1, err
	}

	step(2, 3, "选课清单")
	var (
		submit bool
		err    error
	)
	if len(a.courses) > 0 {
		submit, err = a.savedFlow(ctx)
	} else {
		submit, err = a.preselectFlow(ctx)
	}
	if err != nil {
		return 1, err
	}
	if !submit {
		if len(a.courses) > 0 {
			info("已退出，清单已保存。选课开始后再次运行，登录后回车即可提交。")
		} else {
			info("已退出。")
		}
		return 0, nil
	}

	step(3, 3, "正式提交")
	return a.submit(ctx, a.courses)
}

// savedFlow 已有预选清单（通常是选课当天）：登录后直接复用清单提交。
// 选课当天页面往往不显示分页，因此这里不访问选课页面，只有用户要修改清单时才打开。
func (a *App) savedFlow(ctx context.Context) (bool, error) {
	for {
		showCourseList(a.courses, "已保存的预选清单")
		actions("回车", "直接提交", "E", "修改清单", "Q", "退出")
		choice, err := ask("操作", "")
		if err != nil {
			return false, err
		}
		switch strings.ToUpper(choice) {
		case "":
			return true, nil
		case "E":
			ok, err := a.openPage(ctx)
			if err != nil {
				return false, err
			}
			if ok {
				return a.editMenu(ctx)
			}
		case "Q":
			return false, nil
		}
	}
}

// preselectFlow 没有预选清单：打开选课页面挑课，可保存留待选课当天，也可挑完直接提交。
func (a *App) preselectFlow(ctx context.Context) (bool, error) {
	ok, err := a.openPage(ctx)
	if err != nil {
		return false, err
	}
	if !ok {
		return false, courseErr("没有预选清单，且当前无法打开选课页面。请在开放预选时先运行一次保存清单。")
	}
	return a.editMenu(ctx)
}

// openPage 打开自主选课页面（只打开一次）。页面不可用时提示并返回 false。
func (a *App) openPage(ctx context.Context) (bool, error) {
	if a.page != nil {
		return true, nil
	}
	page, err := withSpinner("正在打开选课页面…", func() (*SelectionPage, error) { return a.client.LoadSelectionPage(ctx) })
	if errors.Is(err, ErrSessionExpired) {
		return false, err
	}
	if err != nil {
		fail("无法打开选课页面：%v", err)
		if len(a.courses) > 0 {
			info("选课当天页面通常不显示分页，可以直接使用已保存的清单提交。")
		}
		return false, nil
	}
	a.page = page
	success("已进入自主选课（%s）", page.Term())
	return true, a.chooseRound()
}

// ---- 登录 -------------------------------------------------------------

func (a *App) login(ctx context.Context) error {
	saved, _ := loadCredentials(a.files.Credentials())
	var cred *Credentials
	if saved != nil {
		c := *saved
		cred = &c
	}
	for attempt := 1; ; attempt++ {
		if cred == nil {
			username, err := ask("学号", "")
			if err != nil {
				return err
			}
			password, err := askPassword("密码")
			if err != nil {
				return err
			}
			cred = &Credentials{Username: username, Password: password}
			if saved != nil {
				cred.MenuCode = saved.MenuCode
			}
		} else {
			info("使用已保存的账号 %s", paint(cred.Username, sBold))
		}
		code, err := withSpinner("正在登录…", func() (string, error) { return a.client.Login(ctx, *cred) })
		if err == nil {
			cred.MenuCode = code
			break
		}
		// 只有账号密码错误才重新输入；其他错误交给上层统一提示，避免重复输出
		if !errors.Is(err, ErrLogin) {
			var ce *CourseError
			if errors.As(err, &ce) {
				return err
			}
			return fmt.Errorf("登录请求失败：%w", err)
		}
		if attempt == maxLoginAttempts {
			return err
		}
		fail("%v", err)
		cred = nil
	}
	success("登录成功：%s", cred.Username)

	if saved == nil || *saved != *cred {
		save := saved != nil
		if !save {
			var err error
			if save, err = confirm("在本机保存账号密码，下次免输入？（明文保存在 data.json）", true); err != nil {
				return err
			}
		}
		if save {
			if err := saveCredentials(a.files.Credentials(), *cred); err != nil {
				warn("保存账号失败：%v", err)
			}
		}
	}
	return nil
}

// ---- 清单 -------------------------------------------------------------

func (a *App) loadCourses() {
	courses, err := loadCourses(a.files.Courses())
	if err != nil {
		warn("旧清单无法读取（%v），将从空清单开始。", err)
		courses = nil
	}
	a.courses = courses
}

func (a *App) saveCourses() {
	if err := saveCourses(a.files.Courses(), a.courses); err != nil {
		warn("保存清单失败：%v", err)
	}
}

func (a *App) chooseRound() error {
	def := ""
	for _, c := range a.courses {
		if def = c.Round(); def != "" {
			break
		}
	}
	def = or(or(def, a.page.DefaultRound()), "1")
	round, err := ask("选课轮次", def)
	if err != nil {
		return err
	}
	a.xklc = round
	changed := 0
	for _, c := range a.courses {
		if c.Round() != round {
			c.PostData.Set("xklc", round)
			changed++
		}
	}
	if changed > 0 {
		a.saveCourses()
		info("已将清单中 %d 门课的轮次更新为 %s", changed, round)
	}
	return nil
}

// editMenu 挑选/维护清单。返回 true 表示立即提交，false 表示保存后退出。
func (a *App) editMenu(ctx context.Context) (bool, error) {
	if len(a.courses) == 0 {
		if err := a.addCourses(ctx); err != nil {
			return false, err
		}
	}
	for {
		showCourseList(a.courses, "预选清单")
		items := []string{"回车", "继续添加", "D", "删除", "Q", "保存并退出（选课当天再提交）"}
		if len(a.courses) > 0 {
			items = append([]string{"S", "立即提交"}, items...)
		}
		actions(items...)
		choice, err := ask("操作", "")
		if err != nil {
			return false, err
		}
		switch strings.ToUpper(choice) {
		case "S":
			if len(a.courses) > 0 {
				return true, nil
			}
		case "":
			if err := a.addCourses(ctx); err != nil {
				return false, err
			}
		case "D":
			if len(a.courses) == 0 {
				continue
			}
			index, err := chooseIndex("删除第几门", len(a.courses))
			if err != nil {
				return false, err
			}
			if index >= 0 {
				removed := a.courses[index]
				a.courses = append(a.courses[:index:index], a.courses[index+1:]...)
				a.saveCourses()
				success("已删除 %s", removed.Name)
			}
		case "Q":
			return false, nil
		}
	}
}

// addCourses 连续添加课程，直到用户在某一步回车返回。查询失败不影响已保存的清单。
func (a *App) addCourses(ctx context.Context) error {
	for {
		course, err := a.pickCourse(ctx)
		switch {
		case errors.Is(err, ErrSessionExpired), errors.Is(err, errQuit):
			return err
		case err != nil:
			fail("查询失败：%v", err)
			return nil
		case course == nil:
			return nil
		}
		a.add(*course)
	}
}

func (a *App) add(course SavedCourse) {
	for _, c := range a.courses {
		if c.Key() == course.Key() {
			warn("该教学班已在清单中")
			return
		}
	}
	a.courses = append(a.courses, course)
	a.saveCourses()
	success("已加入清单：%s %s（共 %d 门）", course.ID, course.Name, len(a.courses))
}

// pickCourse 分页 → 搜索 → 课程 → 教学班，任意一步回车返回 nil。
func (a *App) pickCourse(ctx context.Context) (*SavedCourse, error) {
	page := a.page
	tabIndex := 0
	if len(page.Tabs) > 1 {
		showTabs(page.Tabs)
		var err error
		if tabIndex, err = chooseIndex("选择分页", len(page.Tabs)); err != nil || tabIndex < 0 {
			return nil, err
		}
	}
	tab := page.Tabs[tabIndex]

	for {
		keyword, err := ask(fmt.Sprintf("[%s] 搜索课程（建议输入课程号，回车返回）", tab.Name), "")
		if err != nil || keyword == "" {
			return nil, err
		}
		type result struct {
			payload *OrderedMap
			courses []CourseSummary
		}
		res, err := withSpinner("正在搜索…", func() (result, error) {
			p, c, err := a.client.SearchCourses(ctx, page, tab, tabIndex, a.xklc, keyword)
			return result{p, c}, err
		})
		if err != nil {
			return nil, err
		}
		if len(res.courses) == 0 {
			warn("没有找到课程，换个关键字试试")
			continue
		}

		course := res.courses[0]
		if len(res.courses) > 1 {
			showSearchResults(res.courses)
			index, err := chooseIndex("选择课程", len(res.courses))
			if err != nil {
				return nil, err
			}
			if index < 0 {
				continue
			}
			course = res.courses[index]
		}

		options, err := withSpinner("正在查询教学班…", func() ([]ClassOption, error) {
			return a.client.ListClasses(ctx, res.payload, course)
		})
		if err != nil {
			return nil, err
		}
		if len(options) == 0 {
			warn("该课程暂无可选教学班")
			continue
		}
		showClassOptions(course, options)
		index, err := chooseIndex("选择教学班", len(options))
		if err != nil {
			return nil, err
		}
		if index < 0 {
			continue
		}
		option := options[index]
		return &SavedCourse{
			ID:       course.KchID,
			Name:     option.Name(),
			Score:    course.Credit,
			Time:     option.Time(),
			Location: option.Location(),
			Teacher:  option.Teacher(),
			PostData: buildSubmitPayload(page, tab, option, a.xklc),
		}, nil
	}
}

// ---- 提交 -------------------------------------------------------------

func (a *App) submit(ctx context.Context, courses []SavedCourse) (int, error) {
	delay, err := askSeconds("每门课的轮询间隔，回车使用默认值", a.settings.RetryDelay.Seconds())
	if err != nil {
		return 1, err
	}
	a.settings.RetryDelay = time.Duration(delay * float64(time.Second))
	info("开始提交 %d 门课程（轮询间隔 %s 秒），按 Ctrl+C 可随时停止", len(courses), trimFloat(delay))

	// 提交期间接管 Ctrl+C：停止所有任务并展示结果，而不是直接结束进程
	runCtx, stop := signal.NotifyContext(ctx, os.Interrupt)
	defer stop()

	board := NewBoard(courses)
	done := make(chan struct{})
	go func() {
		SubmitAll(runCtx, a.client, board, a.settings)
		close(done)
	}()

	if ansiOn {
		// 终端支持光标控制：表格原地刷新
		live := &liveArea{}
		ticker := time.NewTicker(120 * time.Millisecond)
	loop:
		for {
			live.draw(liveSubmitLines(board.Snapshot()))
			select {
			case <-done:
				break loop
			case <-ticker.C:
			}
		}
		ticker.Stop()
		live.clear()
	} else {
		// 不支持光标控制（输出被重定向等）：状态或返回信息变化时逐行输出
		ticker := time.NewTicker(200 * time.Millisecond)
		last := map[int]string{}
	poll:
		for {
			finished := false
			select {
			case <-done:
				finished = true
			case <-ticker.C:
			}
			for i, s := range board.Snapshot() {
				if line := s.Status.String() + " " + s.Message; s.Attempts > 0 && line != last[i] {
					last[i] = line
					fmt.Printf("%s %s：%s（第 %d 次）%s\n", s.Course.ID, s.Course.Name, s.Status, s.Attempts, " "+s.Message)
				}
			}
			if finished {
				break poll
			}
		}
		ticker.Stop()
	}

	states := board.Snapshot()
	showSubmitSummary(states)
	for _, s := range states {
		if s.Status != StatusSuccess {
			return 1, nil
		}
	}
	return 0, nil
}

func trimFloat(v float64) string {
	return strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.3f", v), "0"), ".")
}
