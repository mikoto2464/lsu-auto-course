import asyncio
import json
import re
from pathlib import Path
from tempfile import NamedTemporaryFile

from bs4 import BeautifulSoup
from curl_cffi import AsyncSession
from utils import *

try:
    with open("cookies.json", "r", encoding="utf-8-sig") as f:
        cookies = json.load(f)
except FileNotFoundError:
    cookies = {}

try:
    with open("data.json", "r", encoding="utf-8-sig") as f:
        global_data = json.load(f)
except FileNotFoundError:
    global_data = {}

async def main():
    xklc = input('请输入选课轮次: ')

    async with AsyncSession(headers={
        "Host": "jwgl.lsu.edu.cn",
        "User-Agent": "Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:155.0) Gecko/20100101 Firefox/155.0",
        "Accept": "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8",
        "Accept-Language": "zh-CN,zh;q=0.9,zh-TW;q=0.8,zh-HK;q=0.7,en-US;q=0.6,en;q=0.5",
        "Accept-Encoding": "gzip, deflate, br, zstd",
        "Connection": "keep-alive",
        "Upgrade-Insecure-Requests": "1",
        "Sec-Fetch-Dest": "document",
        "Sec-Fetch-Mode": "navigate",
        "Sec-Fetch-Site": "none",
        "Sec-Fetch-User": "?1",
        "Priority": "u=0, i"
    }, cookies=cookies) as session:

        preload_courses = []

        while True:
            await clear_screen()
            await print_header()

            url_index = f'https://jwgl.lsu.edu.cn/jwglxt/xsxk/zzxkyzb_cxZzxkYzbIndex.html?gnmkdm={global_data["code"]}&layout=default'
            resp = await session.get(url_index)

            html_content = resp.text
            soup = BeautifulSoup(html_content, 'lxml')

            base_data = {}
            for inp in soup.find_all('input', type='hidden'):
                raw_name = inp.get('name') or inp.get('id')
                if not raw_name:
                    continue

                name_str = raw_name[0] if isinstance(raw_name, list) else str(raw_name)

                raw_value = inp.get('value', '')
                value_str = raw_value[0] if isinstance(raw_value, list) else str(raw_value)

                base_data[name_str] = value_str

            tabs = []
            for a_tag in soup.select('#nav_tab a[data-toggle="tab"]'):
                raw_onclick = a_tag.get('onclick', '')

                onclick_str = raw_onclick[0] if isinstance(raw_onclick, list) else str(raw_onclick)

                match = re.search(
                    r"queryCourse\(this,\s*'([^']+)',\s*'([^']+)',\s*'([^']+)',\s*'([^']+)',\s*'([^']+)'\)",
                    onclick_str)
                if match:
                    tabs.append({
                        'name': a_tag.text.strip(),
                        'kklxdm': match.group(1),
                        'xkkz_id': match.group(2),
                        'njdm_id': match.group(3),
                        'zyh_id': match.group(4),
                        'xkkz_xh': match.group(5)
                    })

            # 只有一个页签时，页面不渲染 nav_tab，参数改放在 first* 隐藏域里
            if not tabs and base_data.get('firstKklxdm'):
                tabs.append({
                    'name': base_data.get('firstKklxmc') or '默认',
                    'kklxdm': base_data.get('firstKklxdm', ''),
                    'xkkz_id': base_data.get('firstXkkzId', ''),
                    'njdm_id': base_data.get('firstNjdmId', ''),
                    'zyh_id': base_data.get('firstZyhId', ''),
                    'xkkz_xh': base_data.get('firstXkkzXh', '')
                })

            if not tabs:
                print("未解析到任何分页标签")
                input('按回车重试')
                continue

            print('可用分页')
            for idx, tab in enumerate(tabs):
                print(f"[{idx + 1}] {tab['name']}")

            tab_choice_str = input("输入序号:")

            if tab_choice_str == '':
                continue

            try:
                tab_choice = int(tab_choice_str)
                selected_tab = tabs[tab_choice - 1]
            except (ValueError, IndexError):
                print("选择无效")
                input('按回车重试')
                selected_tab = tabs[0]

            search = input('搜索课程 (建议用课程号):')

            if tab_choice == 1 and '专业' in selected_tab['name']:
                rwlx = 1
            else:
                rwlx = 2

            post_data = {
                "filter_list[0]": search,
                "rwlx": rwlx,
                "xklc": xklc,
                "xkly": "0",
                "bklx_id": "0",
                "sfkkjyxdxnxq": "0",
                "kzkcgs": "0",
                "xqh_id": base_data.get('xqh_id', '1'),
                "jg_id": base_data.get('jg_id_1', '79'),
                "njdm_id_1": base_data.get('njdm_id_1', ''),
                "zyh_id_1": base_data.get('zyh_id_1', ''),
                "gnjkxdnj": "0",
                "zyh_id": base_data.get('zyh_id', ''),
                "zyfx_id": base_data.get('zyfx_id', ''),
                "njdm_id": selected_tab['njdm_id'],
                "bh_id": base_data.get('bh_id', ''),
                "bjgkczxbbjwcx": "0",
                "xbm": base_data.get('xbm', '1'),
                "xslbdm": base_data.get('xslbdm', 'wlb'),
                "mzm": base_data.get('mzm', '12'),
                "xz": base_data.get('xz', '4'),
                "ccdm": base_data.get('ccdm', '3'),
                "xsbj": base_data.get('xsbj', '1'),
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
                "xkkz_xh": selected_tab['xkkz_xh'],
                "tykczgxdcs": "0",
                "xkxnm": base_data.get('xkxnm', ''),
                "xkxqm": base_data.get('xkxqm', ''),
                "kklxdm": selected_tab['kklxdm'],
                "bbhzxjxb": "0",
                "zxgbxkkg": "0",
                "xkkz_id": selected_tab['xkkz_id'],
                "rlkz": "0",
                "xkzgbj": "0",
                "kspage": '1',
                "jspage": '1',
                "jxbzb": ""
            }

            await clear_screen()
            await print_header()

            print("正在查询")
            resp1 = await session.post(
                f'https://jwgl.lsu.edu.cn/jwglxt/xsxk/zzxkyzb_cxZzxkYzbPartDisplay.html?gnmkdm={global_data["code"]}',
                data=post_data
            )
            resp1_json = resp1.json()

            post_data = transform_payload(post_data)
            post_data['kch_id'] = resp1_json['tmpList'][0]['kch_id'] # TODO 未在除通识课以外测试
            resp2 = await session.post(
                f'https://jwgl.lsu.edu.cn/jwglxt/xsxk/zzxkyzbjk_cxJxbWithKchZzxkYzb.html?gnmkdm={global_data["code"]}',
                data=post_data
            )
            resp2_json = resp2.json()

            if not 'tmpList' in resp1_json:
                print("查找不到课程")
                input('按回车重试')
                continue

            for i in range(len(resp1_json['tmpList'])):
                course = resp1_json['tmpList'][i]
                print(f'[{i + 1}] {course["jxbmc"]}')
            index = input('输入序号:')
            if not index.isdigit():
                print("非数字")
                input('按回车重试')
                continue
            course1 = resp1_json['tmpList'][int(index) - 1]

            for c in resp2_json:
                if c['jxb_id'] == course1['jxb_id']:
                    course2 = c
                    break

            if course1['kch_id'].startswith('L'):
                rwlx = 1
            elif course1['kch_id'].startswith('T'):
                rwlx = 2
            else:
                rwlx = 2
            post_data = {
              "jxb_ids": course2['do_jxb_id'],
              "kch_id": course1['kch_id'],
              "kcmc": f"({course1['kch_id']}){course1['kcmc']}+-+{course1['xf']}+学分",
              "rwlx": rwlx,
              "rlkz": "0",
              "cdrlkz": "0",
              "rlzlkz": "1",
              "sxbj": "1",
              "xxkbj": course1['xxkbj'],
              "qz": "0",
              "cxbj": course1['cxbj'],
              "xkkz_id": course1['jxb_id'],
              "njdm_id": selected_tab['njdm_id'],
              "zyh_id": base_data.get('zyh_id', ''),
              "kklxdm": selected_tab['kklxdm'],
              "xklc": xklc,
              "xkxnm": base_data.get('xkxnm', ''),
              "xkxqm": base_data.get('xkxqm', ''),
              "jcxx_id": ""
            }
            course_record = {
                'post_data': post_data,
                'id': course1['kch_id'],
                'name': course1['jxbmc'],
                'score': course1['xf'],
                'time': course2['sksj'],
                'location': course2['jxdd'],
                'teacher': course2['jsxx'],
            }
            if not any(item['post_data'] == post_data for item in preload_courses):
                preload_courses.append(course_record)
            with NamedTemporaryFile('w', encoding='utf-8', dir='.', delete=False) as tmp:
                json.dump(preload_courses, tmp)
            Path(tmp.name).replace('preload.json')
            print(f'预选清单已保存，共 {len(preload_courses)} 门。')
            print('===================================')
            print(f'课程ID: {course1["kch_id"]} 课程名称: {course1["jxbmc"]}')
            print(f'学分: {course1["xf"]} 时间: {course1["sksj"] if "sksj" in course1 else "N/A"}')
            print(f'上课地点: {course2["jxdd"]} 教学老师: {course2["jsxx"]}')
            print('===================================')
            await add_header(f'课程ID: {course1["kch_id"]} 课程名称: {course1["jxbmc"]}')
            choice = input('是否继续预选课程?(Y/N 默认Y):')
            if choice.lower() == 'y':
                continue
            elif choice.lower() == 'n':
                break
        with open("cookies.json", "w", encoding="utf-8") as f:
            json.dump(session.cookies.get_dict(), f)
            print("Cookies 已保存")

if __name__ == '__main__':
    asyncio.run(main())
