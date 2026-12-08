import json
import re
from pathlib import Path

from bs4 import BeautifulSoup

from utils import *
import time

import execjs
from curl_cffi import AsyncSession

with Path(__file__).with_name('security.js').open('r', encoding='utf-8') as f:
    js_code = f.read()
ctx = execjs.compile(js_code)

try:
    with open("data.json", "r", encoding="utf-8-sig") as f:
        global_data = json.load(f)
except FileNotFoundError:
    global_data = {}

async def main():
    if 'username' not in global_data:
        username = input('用户名:')
        password = input('密码:')
    else:
        username = global_data['username']
        password = global_data['password']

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
    }) as session:
        resp = await session.get('https://cas.lsu.edu.cn/cas/login')
        execution = resp.text.split('<input type="hidden" name="execution" value="')[1].split('"/>')[0]
        await session.get(f'https://cas.lsu.edu.cn/cas/kaptcha?time={int(time.time() * 1000)}')

        # 公钥处理
        resp = await session.post('https://cas.lsu.edu.cn/cas/v1/getPubKey', headers={'Accept': 'application/json'})
        data = resp.json()
        modules = data.get('modulus')
        exponent = data.get('exponent')

        encrypted_password = ctx.call("get_cas_pwd", modules, exponent, password)

        resp = await session.post('https://cas.lsu.edu.cn/cas/login', data={
            'username': username,
            'password': encrypted_password,
            'authcode': '',
            'execution': execution,
            '_eventId': 'submit',
            'type': 'zhmm'
        }, allow_redirects=False)
        if resp.status_code != 302:
            raise ValueError('账号密码错误')

        await session.get('https://my.lsu.edu.cn')
        resp = await session.get('https://jwgl.lsu.edu.cn/')
        soup = BeautifulSoup(resp.text, 'html.parser')
        tag = soup.find('a', string='自主选课')

        result = None
        if tag is not None:
            attr = tag.get('onclick')
            onclick_str = attr[0] if isinstance(attr, list) else (attr if isinstance(attr, str) else '')

            match = re.search(r"clickMenu\(['\"]([^'\"]+)['\"]", onclick_str)
            if match:
                result = match.group(1)

        data = {
            'code': result,
            'username': username,
            'password': password,
        }
        with open("data.json", "w", encoding="utf-8") as f:
            json.dump(data, f)
            print("Data 已保存")

        with open("cookies.json", "w", encoding="utf-8") as f:
            json.dump(session.cookies.get_dict(), f)
            print("Cookies 已保存")

        input('预登录已完成')


        with open("cookies.json", "w") as f:
            json.dump(session.cookies.get_dict(), f)
            print("Cookies 已保存")
if __name__ == '__main__':
    asyncio.run(main())
