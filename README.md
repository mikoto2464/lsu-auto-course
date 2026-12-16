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
- **提前预选，当天一键提交**：前一天挑好课程保存清单；选课当天登录后直接回车即可提交，不依赖当天的选课页面。
- **教学班一览**：表格列出教师（含职称）、上课时间、地点、已选/容量、校区、课程性质等，已满的教学班置灰显示；清单可增删，每次修改都会立刻保存。
- **并发提交**：各门课错开首发、独立重试，实时显示每门课的状态、次数和教务返回信息；某门成功即停止该门，其余继续。
- **安全兜底**：登录失效或被限流（HTTP 429）时全部停止；同一门课连续出错达到上限后放弃，并提示到教务系统核对。
- **未预选也能用**：没有清单时，挑完课程直接提交。
- **多端可用**：Windows、macOS、Linux 的 x86_64 与 ARM64 均提供单文件可执行程序，无需安装 Python。

## 下载

到 [Releases](https://github.com/mikoto2464/lsu-auto-course/releases/latest) 下载对应系统的压缩包：

| 系统 | 文件 |
| --- | --- |
| Windows 10/11（大多数电脑） | `lsu-course_windows_amd64.zip` |
| Windows ARM | `lsu-course_windows_arm64.zip` |
| macOS Apple 芯片（M1/M2/M3/M4…） | `lsu-course_darwin_arm64.tar.gz` |
| macOS Intel | `lsu-course_darwin_amd64.tar.gz` |
| Linux x86_64 | `lsu-course_linux_amd64.tar.gz` |
| Linux ARM64（树莓派等） | `lsu-course_linux_arm64.tar.gz` |

## 使用

### Windows

解压后双击 `lsu-course.exe`。

> 如果 SmartScreen 提示“已保护你的电脑”，点击“更多信息 → 仍要运行”。

### macOS / Linux

```sh
tar xzf lsu-course_*.tar.gz
cd lsu-course_*/
./start.sh
```

`start.sh` 会自动补上执行权限，并在 macOS 上去除下载隔离标记。之后也可以直接运行 `./lsu-course`。

### 操作流程

**选课前一天（预选）**：登录 → 确认选课轮次 → 选分页、搜索课程、选教学班（表格会列出教师、上课时间、地点、已选/容量等）→ 可连续添加多门 → `Q` 保存并退出。

**选课当天**：运行程序 → 自动登录 → 显示前一天保存的清单 → **直接回车** → 设置轮询间隔（回车沿用默认值）→ 开始提交。选课当天页面通常不显示分页，这一步不会访问选课页面，只用登录拿到的会话提交。

**没有预选**：登录后直接进入挑课，选好后输入 `S` 立即提交。

```
[1/3] 登录        首次输入学号和密码（可保存，之后自动登录）
[2/3] 选课清单    有清单：回车 直接提交 / E 修改 / Q 退出
                  无清单：挑课 → S 立即提交 / 回车 继续添加 / D 删除 / Q 保存并退出
[3/3] 正式提交    先设置轮询间隔（默认 0.1 秒），之后实时显示每门课的状态、次数和返回信息，Ctrl+C 随时停止
```

### 命令行参数

| 参数 | 说明 | 默认值 |
| --- | --- | --- |
| `--stagger 秒` | 各门课首次请求之间的错开间隔 | `0.1` |
| `--retry-delay 秒` | 同一门课两次请求之间的间隔（提交前也可在程序里修改） | `0.1` |
| `--portable` | 便携模式：数据保存在程序所在目录 | |
| `--data-dir 目录` | 自定义数据目录 | 见下文 |
| `-V, --version` | 显示版本号 | |

> 间隔过小可能触发教务系统限流，被限流时程序会全部停止，请适当调大后重试。

## 本地数据

| 文件 | 内容 |
| --- | --- |
| `data.json` | 学号、**明文密码**、选课菜单代码（仅在你同意保存时写入） |
| `preload.json` | 选课清单 |

默认保存在系统用户配置目录（程序启动时会显示实际路径）：

| 系统 | 路径 |
| --- | --- |
| Windows | `%APPDATA%\lsu-auto-course\` |
| macOS | `~/Library/Application Support/lsu-auto-course/` |
| Linux | `~/.config/lsu-auto-course/`（遵循 `XDG_CONFIG_HOME`） |

如果程序同目录下已有 `data.json` 或 `preload.json`，会优先使用（便携模式，兼容旧版）。也可以用 `--data-dir` 或环境变量 `LSU_COURSE_HOME` 指定目录。

文件在 macOS / Linux 上以 `600` 权限写入。两个文件与旧版格式兼容，升级后可直接沿用。**分享程序时只发送压缩包**，不要连同数据文件一起发送。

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

推送到 `master` 或提交 PR 时，CI 会运行 Lint、Windows / Linux × Python 3.13 / 3.14 测试，并在两个系统上各做一次打包冒烟测试（macOS 只在发布时构建，避免托管 Runner 排队）。

发布新版本有两种方式，都会在原生 Runner 上构建 Windows、Linux、macOS 的 amd64 与 arm64 共 6 个版本，校验版本号、生成 `SHA256SUMS.txt` 并创建 GitHub Release：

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
