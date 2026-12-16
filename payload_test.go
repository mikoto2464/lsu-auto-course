package main

import (
	"strings"
	"testing"
)

var (
	testPage = &SelectionPage{Fields: map[string]string{"xkxnm": "2026", "xkxqm": "3", "zyh_id": "0801", "jg_id_1": "12"}}
	major    = Tab{"专业课", "01", "K1", "2024", "0801", "1"}
	general  = Tab{"通识选修课", "10", "K2", "2024", "0801", "2"}
)

func TestSearchPayload(t *testing.T) {
	data := buildSearchPayload(testPage, major, 0, "2", "T001")
	checks := map[string]string{"filter_list[0]": "T001", "rwlx": "1", "xklc": "2", "jg_id": "12", "xkkz_id": "K1", "xqh_id": "1", "jxbzb": ""}
	for k, want := range checks {
		if got, ok := data.Get(k); !ok || got != want {
			t.Errorf("%s = %q, want %q", k, got, want)
		}
	}
	if data.Len() != 49 || data.Keys()[0] != "filter_list[0]" || data.Keys()[48] != "jxbzb" {
		t.Errorf("keys = %v", data.Keys())
	}
	if got := buildSearchPayload(testPage, general, 1, "2", "x").Value("rwlx"); got != "2" {
		t.Errorf("rwlx = %q", got)
	}
}

func TestClassQueryDropsAndOrdersFields(t *testing.T) {
	data := buildClassQuery(buildSearchPayload(testPage, general, 1, "1", "T001"), "T001")
	for _, k := range []string{"njdm_id_1", "kspage", "jspage", "jxbzb", "xkkz_xh"} {
		if _, ok := data.Get(k); ok {
			t.Errorf("%s should be dropped", k)
		}
	}
	if data.Value("kch_id") != "T001" || data.Value("rlzlkz") != "1" {
		t.Errorf("data = %s", data.Encode())
	}
	keys := data.Keys()
	if keys[0] != "filter_list[0]" || strings.Join(keys[len(keys)-3:], ",") != "xkkz_id,cxbj,fxbj" {
		t.Errorf("keys = %v", keys)
	}
}

func TestSubmitPayload(t *testing.T) {
	option := ClassOption{
		Row:    Row{"kch_id": "L123", "kcmc": "高等数学", "xf": "4.0", "jxb_id": "JXB1", "xxkbj": "0", "cxbj": "0"},
		Detail: Row{"jxb_id": "JXB1", "do_jxb_id": "DO1"},
	}
	data := buildSubmitPayload(testPage, major, option, "1")
	want := "jxb_ids=DO1&kch_id=L123&kcmc=%28L123%29%E9%AB%98%E7%AD%89%E6%95%B0%E5%AD%A6%2B-%2B4.0%2B%E5%AD%A6%E5%88%86" +
		"&rwlx=1&rlkz=0&cdrlkz=0&rlzlkz=1&sxbj=1&xxkbj=0&qz=0&cxbj=0&xkkz_id=JXB1&njdm_id=2024&zyh_id=0801" +
		"&kklxdm=01&xklc=1&xkxnm=2026&xkxqm=3&jcxx_id="
	if got := data.Encode(); got != want {
		t.Errorf("encode =\n%s\nwant\n%s", got, want)
	}
}
