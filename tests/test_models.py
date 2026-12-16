from lsu_course.models import ClassOption, clean_text, format_teachers


def test_clean_text():
    assert clean_text(None) == ""
    raw = "星期一第1-2节{1-16周}<br/>星期三第3-4节{1-16周}"
    assert clean_text(raw) == "星期一第1-2节{1-16周}\n星期三第3-4节{1-16周}"
    assert clean_text("A101;A101; B202 ") == "A101\nB202"
    assert clean_text(3) == "3"


def test_format_teachers():
    assert format_teachers("2005001/张三/副教授;2010002/李四/讲师") == "张三（副教授）\n李四（讲师）"
    assert format_teachers("2005001/张三") == "张三"
    assert format_teachers("张三") == "张三"
    assert format_teachers("") == ""


def test_class_option_fields():
    option = ClassOption(
        row={"jxbmc": "大学英语-01", "xf": "2.0", "yxzrs": "60", "kcxzmc": ""},
        detail={"jsxx": "1/张三/讲师", "sksj": "星期一第1-2节", "jxdd": "A101", "jxbrl": 60, "kcxzmc": "通识选修"},
    )
    assert option.teacher == "1/张三/讲师"
    assert option.teacher_display == "张三（讲师）"
    assert option.credit == "2.0"
    assert option.capacity == "60/60"
    assert option.is_full
    assert option.get("kcxzmc") == "通识选修"


def test_capacity_missing():
    option = ClassOption(row={}, detail={})
    assert option.capacity == ""
    assert not option.is_full
