from lsu_course.models import ClassOption, SelectionPage, Tab
from lsu_course.payloads import build_class_query, build_search_payload, build_submit_payload

PAGE = SelectionPage(fields={"xkxnm": "2026", "xkxqm": "3", "zyh_id": "0801", "jg_id_1": "12"}, tabs=[])
MAJOR = Tab("专业课", "01", "K1", "2024", "0801", "1")
GENERAL = Tab("通识选修课", "10", "K2", "2024", "0801", "2")


def test_search_payload():
    data = build_search_payload(PAGE, MAJOR, 0, "2", "T001")
    assert data["filter_list[0]"] == "T001"
    assert data["rwlx"] == "1"
    assert data["xklc"] == "2"
    assert data["jg_id"] == "12"
    assert data["xkkz_id"] == "K1"
    assert build_search_payload(PAGE, GENERAL, 1, "2", "x")["rwlx"] == "2"


def test_class_query_drops_and_orders_fields():
    search = build_search_payload(PAGE, GENERAL, 1, "1", "T001")
    data = build_class_query(search, "T001")
    for dropped in ("njdm_id_1", "kspage", "jspage", "jxbzb", "xkkz_xh"):
        assert dropped not in data
    assert data["kch_id"] == "T001"
    assert data["rlzlkz"] == "1"
    keys = list(data)
    assert keys[0] == "filter_list[0]"
    assert keys[-3:] == ["xkkz_id", "cxbj", "fxbj"]


def test_submit_payload():
    option = ClassOption(
        row={"kch_id": "L123", "kcmc": "高等数学", "xf": "4.0", "jxb_id": "JXB1", "xxkbj": "0", "cxbj": "0"},
        detail={"jxb_id": "JXB1", "do_jxb_id": "DO1"},
    )
    data = build_submit_payload(PAGE, MAJOR, option, "1")
    assert data["jxb_ids"] == "DO1"
    assert data["kcmc"] == "(L123)高等数学+-+4.0+学分"
    assert data["rwlx"] == "1"
    assert data["xkkz_id"] == "JXB1"
    assert data["xklc"] == "1"
    assert data["xkxnm"] == "2026"
