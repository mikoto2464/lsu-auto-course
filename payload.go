package main

import "strings"

// 正方教务选课接口的表单构造。字段名均为教务系统原始字段（拼音缩写），取值与字段顺序沿用此前实测可用的组合。

// 查询教学班详情时需要从搜索表单中去掉的字段
var classQueryDrop = []string{
	"njdm_id_1", "zyh_id_1", "bjgkczxbbjwcx", "sfkgbcx", "sfrxtgkcxd", "xkkz_xh",
	"tykczgxdcs", "xkzgbj", "kspage", "jspage", "jxbzb",
}

var classQueryExtra = []string{
	"txbsfrl", "0", "xkxskcgskg", "0", "cdrlkz", "0", "cxcykclxxskg", "0",
	"rlzlkz", "1", "jxbzcxskg", "0", "cxbj", "0", "fxbj", "0",
}

// 与浏览器请求保持一致的字段顺序
var classQueryOrder = []string{
	"filter_list[0]", "rwlx", "xklc", "xkly", "bklx_id", "sfkkjyxdxnxq", "kzkcgs", "xqh_id", "jg_id",
	"zyh_id", "zyfx_id", "txbsfrl", "njdm_id", "bh_id", "xbm", "xslbdm", "mzm", "xz", "ccdm", "xsbj",
	"sfkknj", "gnjkxdnj", "sfkkzy", "kzybkxy", "sfznkx", "zdkxms", "sfkxq", "bhbcyxkjxb", "sfkcfx",
	"bbhzxjxb", "kkbk", "kkbkdj", "bklbkcj", "xkxnm", "xkxqm", "xkxskcgskg", "rlkz", "cdrlkz",
	"cxcykclxxskg", "rlzlkz", "kklxdm", "kch_id", "jxbzcxskg", "zxgbxkkg", "xkkz_id", "cxbj", "fxbj",
}

// searchRwlx 搜索时的任务类型：第一个分页且为专业课时为 1，其余为 2。
func searchRwlx(tab Tab, tabIndex int) string {
	if tabIndex == 0 && strings.Contains(tab.Name, "专业") {
		return "1"
	}
	return "2"
}

// submitRwlx 提交时的任务类型：L 开头课程号为 1，其余为 2。
func submitRwlx(kchID string) string {
	if strings.HasPrefix(kchID, "L") {
		return "1"
	}
	return "2"
}

func buildSearchPayload(page *SelectionPage, tab Tab, tabIndex int, xklc, keyword string) *OrderedMap {
	f := page.field
	return NewOrderedMap(
		"filter_list[0]", keyword,
		"rwlx", searchRwlx(tab, tabIndex),
		"xklc", xklc,
		"xkly", "0",
		"bklx_id", "0",
		"sfkkjyxdxnxq", "0",
		"kzkcgs", "0",
		"xqh_id", f("xqh_id", "1"),
		"jg_id", f("jg_id_1", "79"),
		"njdm_id_1", f("njdm_id_1", ""),
		"zyh_id_1", f("zyh_id_1", ""),
		"gnjkxdnj", "0",
		"zyh_id", f("zyh_id", ""),
		"zyfx_id", f("zyfx_id", ""),
		"njdm_id", tab.NjdmID,
		"bh_id", f("bh_id", ""),
		"bjgkczxbbjwcx", "0",
		"xbm", f("xbm", "1"),
		"xslbdm", f("xslbdm", "wlb"),
		"mzm", f("mzm", "12"),
		"xz", f("xz", "4"),
		"ccdm", f("ccdm", "3"),
		"xsbj", f("xsbj", "1"),
		"sfkknj", "0",
		"sfkkzy", "0",
		"kzybkxy", "0",
		"sfznkx", "0",
		"zdkxms", "0",
		"sfkxq", "0",
		"bhbcyxkjxb", "0",
		"sfkcfx", "0",
		"kkbk", "0",
		"kkbkdj", "0",
		"bklbkcj", "0",
		"sfkgbcx", "0",
		"sfrxtgkcxd", "0",
		"xkkz_xh", tab.XkkzXh,
		"tykczgxdcs", "0",
		"xkxnm", f("xkxnm", ""),
		"xkxqm", f("xkxqm", ""),
		"kklxdm", tab.Kklxdm,
		"bbhzxjxb", "0",
		"zxgbxkkg", "0",
		"xkkz_id", tab.XkkzID,
		"rlkz", "0",
		"xkzgbj", "0",
		"kspage", "1",
		"jspage", "1",
		"jxbzb", "",
	)
}

// buildClassQuery 由搜索表单派生“查询某课程全部教学班”的表单。
func buildClassQuery(search *OrderedMap, kchID string) *OrderedMap {
	data := search.Clone()
	for _, k := range classQueryDrop {
		data.Delete(k)
	}
	for i := 0; i < len(classQueryExtra); i += 2 {
		data.Set(classQueryExtra[i], classQueryExtra[i+1])
	}
	data.Set("kch_id", kchID)

	ordered := NewOrderedMap()
	for _, k := range classQueryOrder {
		if v, ok := data.Get(k); ok {
			ordered.Set(k, v)
		}
	}
	for _, k := range data.Keys() {
		if _, ok := ordered.Get(k); !ok {
			ordered.Set(k, data.Value(k))
		}
	}
	return ordered
}

func buildSubmitPayload(page *SelectionPage, tab Tab, option ClassOption, xklc string) *OrderedMap {
	row := option.Row
	kchID := row.Str("kch_id")
	get := func(key, def string) string {
		if _, ok := row[key]; ok {
			return row.Str(key)
		}
		return def
	}
	return NewOrderedMap(
		"jxb_ids", option.Detail.Str("do_jxb_id"),
		"kch_id", kchID,
		"kcmc", "("+kchID+")"+row.Str("kcmc")+"+-+"+row.Str("xf")+"+学分",
		"rwlx", submitRwlx(kchID),
		"rlkz", "0",
		"cdrlkz", "0",
		"rlzlkz", "1",
		"sxbj", "1",
		"xxkbj", get("xxkbj", "0"),
		"qz", "0",
		"cxbj", get("cxbj", "0"),
		"xkkz_id", row.Str("jxb_id"), // 实测提交接口在此处接受教学班 ID
		"njdm_id", tab.NjdmID,
		"zyh_id", page.field("zyh_id", ""),
		"kklxdm", tab.Kklxdm,
		"xklc", xklc,
		"xkxnm", page.field("xkxnm", ""),
		"xkxqm", page.field("xkxqm", ""),
		"jcxx_id", "",
	)
}
