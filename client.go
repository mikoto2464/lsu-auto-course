package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// CourseError 可向用户直接展示的业务错误。
type CourseError struct{ Msg string }

func (e *CourseError) Error() string { return e.Msg }

func courseErr(format string, a ...any) error { return &CourseError{Msg: fmt.Sprintf(format, a...)} }

var (
	ErrLogin          = errors.New("登录失败：账号或密码错误，或账号需要验证码，请先在浏览器登录一次")
	ErrSessionExpired = errors.New("登录状态已失效，请重新运行程序登录")
	ErrRateLimited    = errors.New("请求过于频繁（HTTP 429），已全部停止，请稍后再试或调大轮询间隔")
)

// Client 教务系统 HTTP 客户端：登录、查询、提交。所有请求共用同一个 Cookie。
type Client struct {
	http       *http.Client
	noRedirect *http.Client
	MenuCode   string
}

func NewClient() *Client {
	jar, _ := cookiejar.New(nil)
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.MaxIdleConnsPerHost = 32
	return &Client{
		http: &http.Client{Transport: transport, Jar: jar, Timeout: requestTimeout},
		noRedirect: &http.Client{
			Transport: transport, Jar: jar, Timeout: requestTimeout,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}
}

type response struct {
	Status int
	URL    string
	Body   []byte
}

func (c *Client) do(ctx context.Context, hc *http.Client, method, rawURL string, form *OrderedMap, headers ...[2]string) (*response, error) {
	var body io.Reader
	if form != nil {
		body = strings.NewReader(form.Encode())
	}
	req, err := http.NewRequestWithContext(ctx, method, rawURL, body)
	if err != nil {
		return nil, err
	}
	for _, h := range defaultHeaders {
		req.Header.Set(h[0], h[1])
	}
	if form != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	for _, h := range headers {
		req.Header.Set(h[0], h[1])
	}
	resp, err := hc.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
	if err != nil {
		return nil, err
	}
	return &response{Status: resp.StatusCode, URL: resp.Request.URL.String(), Body: b}, nil
}

func (c *Client) get(ctx context.Context, u string) (*response, error) {
	return c.do(ctx, c.http, http.MethodGet, u, nil)
}

func (c *Client) post(ctx context.Context, u string, form *OrderedMap) (*response, error) {
	return c.do(ctx, c.http, http.MethodPost, u, form)
}

// ---- 登录 -------------------------------------------------------------

// Login CAS 登录并进入教务系统，返回“自主选课”菜单代码。
func (c *Client) Login(ctx context.Context, cred Credentials) (string, error) {
	resp, err := c.get(ctx, casBase+"/login")
	if err != nil {
		return "", err
	}
	execution, err := parseLoginExecution(string(resp.Body))
	if err != nil {
		return "", &CourseError{Msg: err.Error()}
	}
	// 页面加载时会请求一次验证码，服务端据此初始化会话
	if _, err := c.get(ctx, casBase+"/kaptcha?time="+strconv.FormatInt(time.Now().UnixMilli(), 10)); err != nil {
		return "", err
	}

	resp, err = c.do(ctx, c.http, http.MethodPost, casBase+"/v1/getPubKey", nil, [2]string{"Accept", "application/json"})
	if err != nil {
		return "", err
	}
	var key struct {
		Modulus  string `json:"modulus"`
		Exponent string `json:"exponent"`
	}
	if json.Unmarshal(resp.Body, &key) != nil || key.Modulus == "" || key.Exponent == "" {
		return "", courseErr("CAS 未返回加密公钥")
	}
	encrypted, err := encryptCASPassword(key.Modulus, key.Exponent, cred.Password)
	if err != nil {
		return "", fmt.Errorf("%w（%v）", ErrLogin, err)
	}

	form := NewOrderedMap(
		"username", cred.Username,
		"password", encrypted,
		"authcode", "",
		"execution", execution,
		"_eventId", "submit",
		"type", "zhmm",
	)
	resp, err = c.do(ctx, c.noRedirect, http.MethodPost, casBase+"/login", form)
	if err != nil {
		return "", err
	}
	if resp.Status != http.StatusFound {
		return "", ErrLogin
	}

	if _, err := c.get(ctx, portalURL); err != nil {
		return "", err
	}
	resp, err = c.get(ctx, jwglBase+"/")
	if err != nil {
		return "", err
	}
	c.MenuCode = or(parseMenuCode(string(resp.Body)), cred.MenuCode)
	if c.MenuCode == "" {
		return "", courseErr("教务首页没有“自主选课”入口，可能尚未开放选课")
	}
	return c.MenuCode, nil
}

// ---- 查询 -------------------------------------------------------------

func (c *Client) endpoint(name string, extra ...string) string {
	q := "gnmkdm=" + url.QueryEscape(c.MenuCode)
	for i := 0; i+1 < len(extra); i += 2 {
		q += "&" + url.QueryEscape(extra[i]) + "=" + url.QueryEscape(extra[i+1])
	}
	return xsxkBase + "/" + name + "?" + q
}

// decodeJSON 解析接口 JSON；被重定向到登录页时视为登录失效。
func decodeJSON(resp *response) (any, error) {
	switch resp.Status {
	case http.StatusMovedPermanently, http.StatusFound, http.StatusUnauthorized, http.StatusForbidden:
		return nil, ErrSessionExpired
	}
	if strings.Contains(resp.URL, "/cas/login") {
		return nil, ErrSessionExpired
	}
	dec := json.NewDecoder(bytes.NewReader(resp.Body))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		head := resp.Body
		if len(head) > 2000 {
			head = head[:2000]
		}
		if bytes.Contains(bytes.ToLower(head), []byte("login")) {
			return nil, ErrSessionExpired
		}
		return nil, courseErr("接口返回了非 JSON 内容（HTTP %d）", resp.Status)
	}
	return v, nil
}

func toRows(v any) []Row {
	list, _ := v.([]any)
	rows := make([]Row, 0, len(list))
	for _, item := range list {
		if m, ok := item.(map[string]any); ok {
			rows = append(rows, Row(m))
		}
	}
	return rows
}

func (c *Client) LoadSelectionPage(ctx context.Context) (*SelectionPage, error) {
	resp, err := c.get(ctx, c.endpoint("zzxkyzb_cxZzxkYzbIndex.html", "layout", "default"))
	if err != nil {
		return nil, err
	}
	if strings.Contains(resp.URL, "/cas/login") {
		return nil, ErrSessionExpired
	}
	fields, tabs := parseSelectionPage(string(resp.Body))
	if len(tabs) == 0 {
		if hint := pageMessage(string(resp.Body)); hint != "" {
			return nil, courseErr("选课页面没有可用分页：%s", hint)
		}
		return nil, courseErr("选课页面没有可用分页，可能尚未开放选课")
	}
	return &SelectionPage{Fields: fields, Tabs: tabs}, nil
}

// SearchCourses 按关键字搜索课程，结果按课程号分组。返回 (搜索表单, 课程列表)。
func (c *Client) SearchCourses(ctx context.Context, page *SelectionPage, tab Tab, tabIndex int, xklc, keyword string) (*OrderedMap, []CourseSummary, error) {
	payload := buildSearchPayload(page, tab, tabIndex, xklc, keyword)
	resp, err := c.post(ctx, c.endpoint("zzxkyzb_cxZzxkYzbPartDisplay.html"), payload)
	if err != nil {
		return nil, nil, err
	}
	data, err := decodeJSON(resp)
	if err != nil {
		return nil, nil, err
	}
	obj, _ := data.(map[string]any)
	var order []string
	groups := map[string][]Row{}
	for _, row := range toRows(obj["tmpList"]) {
		kch := row.Str("kch_id")
		if kch == "" {
			continue
		}
		if _, ok := groups[kch]; !ok {
			order = append(order, kch)
		}
		groups[kch] = append(groups[kch], row)
	}
	courses := make([]CourseSummary, 0, len(order))
	for _, kch := range order {
		rows := groups[kch]
		courses = append(courses, CourseSummary{KchID: kch, Kcmc: rows[0].Str("kcmc"), Credit: rows[0].Str("xf"), Rows: rows})
	}
	return payload, courses, nil
}

// ListClasses 查询课程全部教学班详情（时间、地点、教师），与搜索结果按 jxb_id 对齐。
func (c *Client) ListClasses(ctx context.Context, search *OrderedMap, course CourseSummary) ([]ClassOption, error) {
	resp, err := c.post(ctx, c.endpoint("zzxkyzbjk_cxJxbWithKchZzxkYzb.html"), buildClassQuery(search, course.KchID))
	if err != nil {
		return nil, err
	}
	data, err := decodeJSON(resp)
	if err != nil {
		return nil, err
	}
	details := map[string]Row{}
	for _, d := range toRows(data) {
		details[d.Str("jxb_id")] = d
	}
	var options []ClassOption
	for _, row := range course.Rows {
		if d, ok := details[row.Str("jxb_id")]; ok && d.Str("do_jxb_id") != "" {
			options = append(options, ClassOption{Row: row, Detail: d})
		}
	}
	return options, nil
}

// ---- 提交 -------------------------------------------------------------

// Submit 提交一次选课请求，返回接口 JSON（flag == "1" 表示成功）。
func (c *Client) Submit(ctx context.Context, form *OrderedMap) (Row, error) {
	resp, err := c.post(ctx, c.endpoint("zzxkyzbjk_xkBcZyZzxkYzb.html"), form)
	if err != nil {
		return nil, err
	}
	switch {
	case resp.Status == http.StatusTooManyRequests:
		return nil, ErrRateLimited
	case resp.Status == http.StatusUnauthorized || resp.Status == http.StatusForbidden:
		return nil, ErrSessionExpired
	case resp.Status >= 400:
		return nil, courseErr("HTTP %d", resp.Status)
	}
	data, err := decodeJSON(resp)
	if err != nil {
		return nil, err
	}
	obj, ok := data.(map[string]any)
	if !ok {
		s := fmt.Sprint(data)
		if len(s) > 80 {
			s = s[:80]
		}
		return nil, courseErr("无法识别的返回：%s", s)
	}
	return Row(obj), nil
}
