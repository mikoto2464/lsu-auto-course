import json

from curl_cffi import AsyncSession
from utils import *

delay = 0.01

with open("data.json", "r") as f:
    global_data = json.load(f)

with open("cookies.json", "r") as f:
    cookies = json.load(f)

with open("preload.json", "r") as f:
    preloads = json.load(f)

async def main():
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
        for preload in preloads:
            await add_header(f'正在选课\n课程ID: {preload['id']} 课程名称: {preload['name']}\n学分: {preload['score']} 时间: {preload['time']}\n上课地点: {preload['location']} 教学老师: {preload['teacher']}\n')
            while True:
                await clear_screen()
                await print_header()

                result = await session.post(f'https://jwgl.lsu.edu.cn/jwglxt/xsxk/zzxkyzbjk_xkBcZyZzxkYzb.html?gnmkdm={global_data['code']}', data=preload['post_data'])
                data = result.json()
                if data['flag'] == '1':
                    break
                print(data)
                await asyncio.sleep(delay)
            await remove_header(f'正在选课\n课程ID: {preload['id']} 课程名称: {preload['name']}\n学分: {preload['score']} 时间: {preload['time']}\n上课地点: {preload['location']} 教学老师: {preload['teacher']}\n')
            await add_header(f'选课成功\n课程ID: {preload['id']} 课程名称: {preload['name']}\n学分: {preload['score']} 时间: {preload['time']}\n上课地点: {preload['location']} 教学老师: {preload['teacher']}\n')

if __name__ == '__main__':
    asyncio.run(main())