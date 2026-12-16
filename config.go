package main

import (
	"os"
	"path/filepath"
	"time"
)

// 服务地址（测试时替换为本地模拟服务器）
var (
	casBase   = "https://cas.lsu.edu.cn/cas"
	portalURL = "https://my.lsu.edu.cn"
	jwglBase  = "https://jwgl.lsu.edu.cn"
	xsxkBase  = jwglBase + "/jwglxt/xsxk"
)

const (
	selectMenuText = "自主选课"
	requestTimeout = 20 * time.Second
	appDirName     = "lsu-auto-course"
)

// defaultHeaders 与浏览器请求保持一致。Accept-Encoding 交给 net/http 自动处理（gzip 透明解压）。
var defaultHeaders = [][2]string{
	{"User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:155.0) Gecko/20100101 Firefox/155.0"},
	{"Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8"},
	{"Accept-Language", "zh-CN,zh;q=0.9,zh-TW;q=0.8,zh-HK;q=0.7,en-US;q=0.6,en;q=0.5"},
	{"Upgrade-Insecure-Requests", "1"},
	{"Sec-Fetch-Dest", "document"},
	{"Sec-Fetch-Mode", "navigate"},
	{"Sec-Fetch-Site", "none"},
	{"Sec-Fetch-User", "?1"},
	{"Priority", "u=0, i"},
}

// SubmitSettings 并发提交节奏。
type SubmitSettings struct {
	Stagger    time.Duration // 各门课首次请求之间的错开间隔
	RetryDelay time.Duration // 同一门课两次请求之间的等待
	MaxErrors  int           // 同一门课连续网络/解析错误的容忍次数
}

func defaultSubmitSettings() SubmitSettings {
	return SubmitSettings{Stagger: 100 * time.Millisecond, RetryDelay: 100 * time.Millisecond, MaxErrors: 5}
}

// DataFiles 本地数据文件位置。文件名与旧版保持一致，升级后可直接沿用。
type DataFiles struct {
	Root string
}

func (d DataFiles) Credentials() string { return filepath.Join(d.Root, "data.json") }
func (d DataFiles) Courses() string     { return filepath.Join(d.Root, "preload.json") }

var dataFileNames = []string{"data.json", "preload.json"}

// programDir 可执行文件所在目录。
func programDir() string {
	exe, err := os.Executable()
	if err != nil {
		return "."
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	return filepath.Dir(exe)
}

// userDataDir 系统用户配置目录：Windows %APPDATA%、macOS ~/Library/Application Support、Linux ~/.config。
func userDataDir() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = "."
	}
	return filepath.Join(dir, appDirName)
}

// resolveDataFiles 数据目录优先级：
//  1. 环境变量 LSU_COURSE_HOME；
//  2. 便携模式：指定 --portable，或程序目录下已有数据文件（兼容旧版）；
//  3. 系统用户配置目录。
func resolveDataFiles(portable bool, program, user string) DataFiles {
	if override := os.Getenv("LSU_COURSE_HOME"); override != "" {
		return DataFiles{Root: override}
	}
	if portable {
		return DataFiles{Root: program}
	}
	for _, name := range dataFileNames {
		if st, err := os.Stat(filepath.Join(program, name)); err == nil && st.Mode().IsRegular() {
			return DataFiles{Root: program}
		}
	}
	return DataFiles{Root: user}
}
