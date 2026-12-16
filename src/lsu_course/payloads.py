"""正方教务选课接口的表单构造。

字段名均为教务系统原始字段（拼音缩写），取值沿用此前实测可用的组合，修改前请先抓包确认。
"""

from __future__ import annotations

from typing import Any

from lsu_course.models import ClassOption, SelectionPage, Tab

# 查询教学班详情时需要从搜索表单中去掉的字段
_CLASS_QUERY_DROP = (
    "njdm_id_1",
    "zyh_id_1",
    "bjgkczxbbjwcx",
    "sfkgbcx",
    "sfrxtgkcxd",
    "xkkz_xh",
    "tykczgxdcs",
    "xkzgbj",
    "kspage",
    "jspage",
    "jxbzb",
)

_CLASS_QUERY_EXTRA = {
    "txbsfrl": "0",
    "xkxskcgskg": "0",
    "cdrlkz": "0",
    "cxcykclxxskg": "0",
    "rlzlkz": "1",
    "jxbzcxskg": "0",
    "cxbj": "0",
    "fxbj": "0",
}

# 与浏览器请求保持一致的字段顺序
_CLASS_QUERY_ORDER = (
    "filter_list[0]", "rwlx", "xklc", "xkly", "bklx_id", "sfkkjyxdxnxq", "kzkcgs", "xqh_id", "jg_id",
    "zyh_id", "zyfx_id", "txbsfrl", "njdm_id", "bh_id", "xbm", "xslbdm", "mzm", "xz", "ccdm", "xsbj",
    "sfkknj", "gnjkxdnj", "sfkkzy", "kzybkxy", "sfznkx", "zdkxms", "sfkxq", "bhbcyxkjxb", "sfkcfx",
    "bbhzxjxb", "kkbk", "kkbkdj", "bklbkcj", "xkxnm", "xkxqm", "xkxskcgskg", "rlkz", "cdrlkz",
    "cxcykclxxskg", "rlzlkz", "kklxdm", "kch_id", "jxbzcxskg", "zxgbxkkg", "xkkz_id", "cxbj", "fxbj",
)  # fmt: skip


def search_rwlx(tab: Tab, tab_index: int) -> str:
    """搜索时的任务类型：第一个分页且为专业课时为 1，其余为 2。"""
    return "1" if tab_index == 0 and "专业" in tab.name else "2"


def submit_rwlx(kch_id: str) -> str:
    """提交时的任务类型：L 开头课程号为 1，其余为 2。"""
    return "1" if kch_id.startswith("L") else "2"


def build_search_payload(page: SelectionPage, tab: Tab, tab_index: int, xklc: str, keyword: str) -> dict[str, Any]:
    f = page.fields
    return {
        "filter_list[0]": keyword,
        "rwlx": search_rwlx(tab, tab_index),
        "xklc": xklc,
        "xkly": "0",
        "bklx_id": "0",
        "sfkkjyxdxnxq": "0",
        "kzkcgs": "0",
        "xqh_id": f.get("xqh_id", "1"),
        "jg_id": f.get("jg_id_1", "79"),
        "njdm_id_1": f.get("njdm_id_1", ""),
        "zyh_id_1": f.get("zyh_id_1", ""),
        "gnjkxdnj": "0",
        "zyh_id": f.get("zyh_id", ""),
        "zyfx_id": f.get("zyfx_id", ""),
        "njdm_id": tab.njdm_id,
        "bh_id": f.get("bh_id", ""),
        "bjgkczxbbjwcx": "0",
        "xbm": f.get("xbm", "1"),
        "xslbdm": f.get("xslbdm", "wlb"),
        "mzm": f.get("mzm", "12"),
        "xz": f.get("xz", "4"),
        "ccdm": f.get("ccdm", "3"),
        "xsbj": f.get("xsbj", "1"),
        "sfkknj": "0",
        "sfkkzy": "0",
        "kzybkxy": "0",
        "sfznkx": "0",
        "zdkxms": "0",
        "sfkxq": "0",
        "bhbcyxkjxb": "0",
        "sfkcfx": "0",
        "kkbk": "0",
        "kkbkdj": "0",
        "bklbkcj": "0",
        "sfkgbcx": "0",
        "sfrxtgkcxd": "0",
        "xkkz_xh": tab.xkkz_xh,
        "tykczgxdcs": "0",
        "xkxnm": f.get("xkxnm", ""),
        "xkxqm": f.get("xkxqm", ""),
        "kklxdm": tab.kklxdm,
        "bbhzxjxb": "0",
        "zxgbxkkg": "0",
        "xkkz_id": tab.xkkz_id,
        "rlkz": "0",
        "xkzgbj": "0",
        "kspage": "1",
        "jspage": "1",
        "jxbzb": "",
    }


def build_class_query(search_payload: dict[str, Any], kch_id: str) -> dict[str, Any]:
    """由搜索表单派生“查询某课程全部教学班”的表单。"""
    data = {k: v for k, v in search_payload.items() if k not in _CLASS_QUERY_DROP}
    data.update(_CLASS_QUERY_EXTRA)
    data["kch_id"] = kch_id
    ordered = {k: data[k] for k in _CLASS_QUERY_ORDER if k in data}
    ordered.update((k, v) for k, v in data.items() if k not in ordered)
    return ordered


def build_submit_payload(page: SelectionPage, tab: Tab, option: ClassOption, xklc: str) -> dict[str, Any]:
    row, detail = option.row, option.detail
    kch_id = str(row["kch_id"])
    return {
        "jxb_ids": detail["do_jxb_id"],
        "kch_id": kch_id,
        "kcmc": f"({kch_id}){row.get('kcmc', '')}+-+{row.get('xf', '')}+学分",
        "rwlx": submit_rwlx(kch_id),
        "rlkz": "0",
        "cdrlkz": "0",
        "rlzlkz": "1",
        "sxbj": "1",
        "xxkbj": row.get("xxkbj", "0"),
        "qz": "0",
        "cxbj": row.get("cxbj", "0"),
        # 实测提交接口在此处接受教学班 ID
        "xkkz_id": row.get("jxb_id", ""),
        "njdm_id": tab.njdm_id,
        "zyh_id": page.fields.get("zyh_id", ""),
        "kklxdm": tab.kklxdm,
        "xklc": xklc,
        "xkxnm": page.fields.get("xkxnm", ""),
        "xkxqm": page.fields.get("xkxqm", ""),
        "jcxx_id": "",
    }
