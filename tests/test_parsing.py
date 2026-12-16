import pytest

from lsu_course.models import Tab
from lsu_course.parsing import parse_login_execution, parse_menu_code, parse_selection_page

MULTI_TAB_PAGE = """
<html><body>
<input type="hidden" name="xkxnm" value="2026"/>
<input type="hidden" name="xkxqm" value="3"/>
<input type="hidden" id="zyh_id" value="0801"/>
<ul id="nav_tab">
  <li><a data-toggle="tab" onclick="queryCourse(this, '01', 'K1', '2024', '0801', '1')">主修课程</a></li>
  <li><a data-toggle="tab" onclick="queryCourse(this,'10','K2','2024','0801','2')"> 通识选修课 </a></li>
  <li><a data-toggle="tab" onclick="somethingElse()">其他</a></li>
</ul>
</body></html>
"""

SINGLE_TAB_PAGE = """
<input type="hidden" name="firstKklxdm" value="10"/>
<input type="hidden" name="firstKklxmc" value="通识选修课"/>
<input type="hidden" name="firstXkkzId" value="K9"/>
<input type="hidden" name="firstNjdmId" value="2024"/>
<input type="hidden" name="firstZyhId" value="0801"/>
<input type="hidden" name="firstXkkzXh" value="3"/>
"""


def test_parse_tabs_from_nav():
    fields, tabs = parse_selection_page(MULTI_TAB_PAGE)
    assert fields["xkxnm"] == "2026"
    assert fields["zyh_id"] == "0801"
    assert tabs == [
        Tab("主修课程", "01", "K1", "2024", "0801", "1"),
        Tab("通识选修课", "10", "K2", "2024", "0801", "2"),
    ]


def test_parse_tabs_single_tab_fallback():
    _, tabs = parse_selection_page(SINGLE_TAB_PAGE)
    assert tabs == [Tab("通识选修课", "10", "K9", "2024", "0801", "3")]


def test_parse_tabs_empty():
    assert parse_selection_page("<p>当前不属于选课阶段</p>") == ({}, [])


def test_parse_menu_code():
    html = """
    <a onclick="clickMenu('N000001','x')">成绩查询</a>
    <a href="#" onclick="clickMenu('N253512','/jwglxt/xsxk/zzxkyzb_cxZzxkYzbIndex.html','自主选课')">自主选课</a>
    """
    assert parse_menu_code(html) == "N253512"
    assert parse_menu_code("<a>自主选课</a>") is None


def test_parse_login_execution():
    html = '<form><input type="hidden" name="execution" value="e1s1-abc"/></form>'
    assert parse_login_execution(html) == "e1s1-abc"
    with pytest.raises(ValueError, match="execution"):
        parse_login_execution("<form></form>")
