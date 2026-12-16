package main

import (
	"reflect"
	"testing"
)

const multiTabPage = `
<html><body>
<input type="hidden" name="xkxnm" value="2026"/>
<input type="hidden" name="xkxqm" value="3"/>
<input type="hidden" id="zyh_id" value="0801"/>
<ul id="nav_tab">
  <li><a data-toggle="tab" onclick="queryCourse(this, '01', 'K1', '2024', '0801', '1')">主修课程</a></li>
  <li><a data-toggle="tab" onclick="queryCourse(this,'10','K2','2024','0801','2')"> 通识选修课 </a></li>
  <li><a data-toggle="tab" onclick="somethingElse()">其他</a></li>
</ul>
<a data-toggle="tab" onclick="queryCourse(this,'99','X','X','X','X')">不在 nav_tab 内</a>
</body></html>`

const singleTabPage = `
<input type="hidden" name="firstKklxdm" value="10"/>
<input type="hidden" name="firstKklxmc" value="通识选修课"/>
<input type="hidden" name="firstXkkzId" value="K9"/>
<input type="hidden" name="firstNjdmId" value="2024"/>
<input type="hidden" name="firstZyhId" value="0801"/>
<input type="hidden" name="firstXkkzXh" value="3"/>`

func TestParseTabsFromNav(t *testing.T) {
	fields, tabs := parseSelectionPage(multiTabPage)
	if fields["xkxnm"] != "2026" || fields["zyh_id"] != "0801" {
		t.Fatalf("fields = %v", fields)
	}
	want := []Tab{{"主修课程", "01", "K1", "2024", "0801", "1"}, {"通识选修课", "10", "K2", "2024", "0801", "2"}}
	if !reflect.DeepEqual(tabs, want) {
		t.Fatalf("tabs = %+v", tabs)
	}
}

func TestParseTabsSingleTabFallback(t *testing.T) {
	_, tabs := parseSelectionPage(singleTabPage)
	if want := []Tab{{"通识选修课", "10", "K9", "2024", "0801", "3"}}; !reflect.DeepEqual(tabs, want) {
		t.Fatalf("tabs = %+v", tabs)
	}
}

func TestParseTabsEmptyAndMessage(t *testing.T) {
	page := `<html><head><title>提示</title></head><body><div class="nodata"><span>对不起，当前不属于选课阶段</span></div></body></html>`
	fields, tabs := parseSelectionPage(page)
	if len(fields) != 0 || len(tabs) != 0 {
		t.Fatalf("fields=%v tabs=%v", fields, tabs)
	}
	if msg := pageMessage(page); msg != "对不起，当前不属于选课阶段" {
		t.Fatalf("message = %q", msg)
	}
}

func TestParseMenuCode(t *testing.T) {
	page := `<a onclick="clickMenu('N000001','x')">成绩查询</a>
	<a href="#" onclick="clickMenu('N253512','/jwglxt/xsxk/zzxkyzb_cxZzxkYzbIndex.html','自主选课')">自主选课</a>`
	if got := parseMenuCode(page); got != "N253512" {
		t.Fatalf("got %q", got)
	}
	if got := parseMenuCode("<a>自主选课</a>"); got != "" {
		t.Fatalf("got %q", got)
	}
}

func TestParseLoginExecution(t *testing.T) {
	if got, err := parseLoginExecution(`<form><input type="hidden" name="execution" value="e1s1-abc"/></form>`); err != nil || got != "e1s1-abc" {
		t.Fatalf("got %q, %v", got, err)
	}
	if _, err := parseLoginExecution("<form></form>"); err == nil {
		t.Fatal("expected error")
	}
}
