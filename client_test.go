package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// fakeServer 模拟 CAS 与教务系统的最小行为。
func fakeServer(t *testing.T, loginStatus int) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /cas/login", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<form><input type="hidden" name="execution" value="e1s1"/></form>`)
	})
	mux.HandleFunc("GET /cas/kaptcha", func(w http.ResponseWriter, r *http.Request) {
		http.SetCookie(w, &http.Cookie{Name: "SESSION", Value: "s1", Path: "/"})
	})
	mux.HandleFunc("POST /cas/v1/getPubKey", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `{"modulus":%q,"exponent":"10001"}`, testModulus)
	})
	mux.HandleFunc("POST /cas/login", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if !strings.HasPrefix(string(body), "username=2024001&password=") || !strings.HasSuffix(string(body), "&authcode=&execution=e1s1&_eventId=submit&type=zhmm") {
			t.Errorf("login form = %s", body)
		}
		if c, err := r.Cookie("SESSION"); err != nil || c.Value != "s1" {
			t.Error("cookie not sent")
		}
		if loginStatus == http.StatusFound {
			http.Redirect(w, r, "/portal", http.StatusFound)
			return
		}
		w.WriteHeader(loginStatus)
	})
	mux.HandleFunc("GET /portal", func(w http.ResponseWriter, r *http.Request) {})
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<a onclick="clickMenu('N253512','/x','自主选课')">自主选课</a>`)
	})
	mux.HandleFunc("GET /jwglxt/xsxk/zzxkyzb_cxZzxkYzbIndex.html", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.RawQuery != "gnmkdm=N253512&layout=default" {
			t.Errorf("query = %s", r.URL.RawQuery)
		}
		fmt.Fprint(w, multiTabPage)
	})
	mux.HandleFunc("POST /jwglxt/xsxk/zzxkyzb_cxZzxkYzbPartDisplay.html", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"tmpList":[
			{"kch_id":"T001","kcmc":"大学英语","xf":"2.0","jxbmc":"大学英语-01","jxb_id":"J1","yxzrs":30},
			{"kch_id":"T001","kcmc":"大学英语","xf":"2.0","jxbmc":"大学英语-02","jxb_id":"J2"},
			{"kch_id":"T002","kcmc":"体育","xf":1,"jxbmc":"体育-01","jxb_id":"J3"}]}`)
	})
	mux.HandleFunc("POST /jwglxt/xsxk/zzxkyzbjk_cxJxbWithKchZzxkYzb.html", func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		if r.PostForm.Get("kch_id") != "T001" {
			t.Errorf("kch_id = %s", r.PostForm.Get("kch_id"))
		}
		fmt.Fprint(w, `[{"jxb_id":"J1","do_jxb_id":"DO1","jsxx":"1/张三/讲师","sksj":"星期一","jxdd":"A101"},
			{"jxb_id":"J2","do_jxb_id":""}]`)
	})
	mux.HandleFunc("POST /jwglxt/xsxk/zzxkyzbjk_xkBcZyZzxkYzb.html", func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		switch r.PostForm.Get("jxb_ids") {
		case "OK", "DO1":
			fmt.Fprint(w, `{"flag":"1"}`)
		case "LIMIT":
			w.WriteHeader(http.StatusTooManyRequests)
		case "EXPIRED":
			http.Redirect(w, r, "/cas/login?service=x", http.StatusFound)
		default:
			fmt.Fprint(w, `{"flag":"0","msg":"不在选课时间"}`)
		}
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	oldCas, oldPortal, oldJwgl, oldXsxk := casBase, portalURL, jwglBase, xsxkBase
	casBase, portalURL, jwglBase, xsxkBase = srv.URL+"/cas", srv.URL+"/portal", srv.URL, srv.URL+"/jwglxt/xsxk"
	t.Cleanup(func() { casBase, portalURL, jwglBase, xsxkBase = oldCas, oldPortal, oldJwgl, oldXsxk })
	return srv
}

func TestClientFullFlow(t *testing.T) {
	fakeServer(t, http.StatusFound)
	ctx := context.Background()
	c := NewClient()

	code, err := c.Login(ctx, Credentials{Username: "2024001", Password: "pw"})
	if err != nil || code != "N253512" {
		t.Fatalf("login = %q, %v", code, err)
	}

	page, err := c.LoadSelectionPage(ctx)
	if err != nil || len(page.Tabs) != 2 {
		t.Fatalf("page = %+v, %v", page, err)
	}

	payload, courses, err := c.SearchCourses(ctx, page, page.Tabs[1], 1, "1", "T00")
	if err != nil || len(courses) != 2 || courses[0].KchID != "T001" || len(courses[0].Rows) != 2 || courses[1].Credit != "1" {
		t.Fatalf("courses = %+v, %v", courses, err)
	}

	options, err := c.ListClasses(ctx, payload, courses[0])
	if err != nil || len(options) != 1 || options[0].TeacherDisplay() != "张三（讲师）" {
		t.Fatalf("options = %+v, %v", options, err)
	}

	resp, err := c.Submit(ctx, NewOrderedMap("jxb_ids", "OK"))
	if err != nil || resp.Str("flag") != "1" {
		t.Fatalf("submit = %v, %v", resp, err)
	}
	resp, _ = c.Submit(ctx, NewOrderedMap("jxb_ids", "X"))
	if responseMessage(resp) != "不在选课时间" {
		t.Errorf("message = %v", resp)
	}
	if _, err := c.Submit(ctx, NewOrderedMap("jxb_ids", "LIMIT")); !errors.Is(err, ErrRateLimited) {
		t.Errorf("429 err = %v", err)
	}
	if _, err := c.Submit(ctx, NewOrderedMap("jxb_ids", "EXPIRED")); !errors.Is(err, ErrSessionExpired) {
		t.Errorf("expired err = %v", err)
	}
}

func TestClientLoginFailure(t *testing.T) {
	fakeServer(t, http.StatusOK)
	if _, err := NewClient().Login(context.Background(), Credentials{Username: "2024001", Password: "pw"}); !errors.Is(err, ErrLogin) {
		t.Fatalf("err = %v", err)
	}
}
