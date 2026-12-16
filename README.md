<div align="center">

# 丽水学院自动选课

基于正方教务系统接口的命令行选课工具：提前整理选课清单，开放时一键并发提交。

[![CI](https://github.com/mikoto2464/lsu-auto-course/actions/workflows/ci.yml/badge.svg)](https://github.com/mikoto2464/lsu-auto-course/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/mikoto2464/lsu-auto-course?display_name=tag&sort=semver)](https://github.com/mikoto2464/lsu-auto-course/releases/latest)
[![Downloads](https://img.shields.io/github/downloads/mikoto2464/lsu-auto-course/total)](https://github.com/mikoto2464/lsu-auto-course/releases)
![Python](https://img.shields.io/badge/python-3.13%2B-blue)

</div>

## 功能

- **一次登录，全程复用**：CAS 统一认证登录后直接进入“自主选课”，密码加密在本地用纯 Python 实现，无需安装 Node.js。
- **可视化选课清单**：按分页 → 搜索 → 课程 → 教学班逐级选择，表格显示教师、时间、地点、已选/容量；清单可增删，每次修改都会立刻保存。
- **并发提交**：各门课错开首发、独立重试，实时显示每门课的状态、次数和教务返回信息；某门成功即停止该门，其余继续。
- **安全兜底**：登录失效或被限流（HTTP 429）时全部停止；同一门课连续出错达到上限后放弃，并提示到教务系统核对。
- **立即抢一门**：不进入清单，选好教学班后马上提交。

## 快速开始

1. 到 [Releases](https://github.com/mikoto2464/lsu-auto-course/releases/latest) 下载对应平台的程序（Windows 选 `lsu-course-vX.Y.Z-windows-x64.exe`）。
2. 放进一个**单独的、可写的文件夹**，双击运行。
3. 按提示操作：

```
[1/3] 登录        输入学号和密码（可选择保存，下次自动登录）
[2/3] 预选清单    确认选课轮次 → A 添加课程 / D 删除 / N 立即抢一门 / Q 退出
[3/3] 正式提交    核对清单 → 输入 y 确认 → 实时查看各门课状态
```

清单在开放选课前就可以准备好；到点后再次运行，登录后**直接回车**即可开始提交。提交过程中按 `Ctrl+C` 可随时停止。

### 命令行参数

| 参数 | 说明 | 默认值 |
| --- | --- | --- |
| `--stagger 秒` | 各门课首次请求之间的错开间隔 | `0.1` |
| `--retry-delay 秒` | 同一门课两次请求之间的间隔 | `0.1` |
| `--data-dir 目录` | 账号与清单的保存位置（也可用环境变量 `LSU_COURSE_HOME`） | 程序所在目录 |
| `-V, --version` | 显示版本号 | |

> 间隔过小可能触发教务系统限流，被限流时程序会全部停止，请适当调大后重试。

## 本地数据

| 文件 | 内容 |
| --- | --- |
| `data.json` | 学号、**明文密码**、选课菜单代码（仅在你同意保存时写入） |
| `preload.json` | 选课清单 |

两个文件与旧版格式兼容，升级后可直接沿用。**分享程序时只发送可执行文件本身**，不要连同文件夹一起发送。

## 从源码运行

需要 Python 3.13+ 和 [uv](https://docs.astral.sh/uv/)：

```bash
uv sync
uv run lsu-course          # 或 uv run python -m lsu_course
```

## 开发

```bash
uv sync                                  # 安装依赖（含 ruff、pytest）
uv run ruff check . && uv run ruff format --check .
uv run pytest                            # 若装有 Node.js，会额外与原版 security.js 对比加密结果
uv run --group build pyinstaller packaging/lsu-course.spec --noconfirm   # 打包到 dist/
```

可选：`uvx pre-commit install` 在提交前自动格式化。

```
src/lsu_course/
├── cli.py        命令行参数、入口
├── app.py        交互流程（登录 → 清单 → 提交）
├── ui.py         终端界面（rich）
├── client.py     教务系统 HTTP 客户端
├── submit.py     并发提交引擎
├── payloads.py   接口表单构造
├── parsing.py    HTML 解析
├── crypto.py     CAS 密码 RSA 加密
├── storage.py    本地 JSON 读写
├── models.py     数据模型
└── config.py     常量与配置
```

## 发布流程

推送到 `master` 或提交 PR 时，CI 会运行 Lint、Windows/Linux × Python 3.13/3.14 测试，并做一次 Windows EXE 冒烟构建。

发布新版本有两种方式，都会自动构建 Windows / Linux / macOS 可执行文件、校验版本号、生成 `SHA256SUMS.txt` 并创建 GitHub Release：

- **一键发布**：在 Actions → *Release* → *Run workflow* 中选择 `patch` / `minor` / `major`，工作流会自动更新版本号、提交、打 tag 并发布。（若 `master` 开启了分支保护，需要允许 GitHub Actions 推送。）
- **手动打 tag**：

  ```bash
  uv version --bump patch        # 更新 pyproject.toml 与 uv.lock
  git commit -am "chore(release): v$(uv version --short)"
  git tag "v$(uv version --short)" && git push --follow-tags
  ```

Release Notes 根据合并的 PR 自动生成，可通过 PR 标签（`feature` / `bug` 等）分类。

## 免责声明

本项目仅供学习交流使用。请遵守学校选课规定，合理设置请求间隔，因使用本工具造成的任何后果由使用者自行承担。
