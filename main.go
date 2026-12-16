// lsu-course 丽水学院正方教务系统自动选课。
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"time"
)

var version = "dev"

func usage() {
	fmt.Fprintf(flag.CommandLine.Output(), `丽水学院自动选课 %s

用法:
  lsu-course [选项]

选项:
  --stagger 秒       各门课首次请求之间的错开间隔（默认 0.1）
  --retry-delay 秒   同一门课两次请求之间的间隔（默认 0.1，提交前也可在程序里修改）
  --portable         便携模式：数据保存在程序所在目录
  --data-dir 目录    自定义数据目录（也可用环境变量 LSU_COURSE_HOME）
  -V, --version      显示版本号

数据目录（未指定时）: %s
`, version, resolveDataFiles(false, programDir(), userDataDir()).Root)
}

func main() {
	os.Exit(run())
}

func run() int {
	defaults := defaultSubmitSettings()
	var (
		stagger     = flag.Float64("stagger", defaults.Stagger.Seconds(), "")
		retryDelay  = flag.Float64("retry-delay", defaults.RetryDelay.Seconds(), "")
		portable    = flag.Bool("portable", false, "")
		dataDir     = flag.String("data-dir", "", "")
		showVersion bool
	)
	flag.BoolVar(&showVersion, "V", false, "")
	flag.BoolVar(&showVersion, "version", false, "")
	flag.Usage = usage
	flag.Parse()

	if showVersion {
		fmt.Println("lsu-course", version)
		return 0
	}
	if *stagger < 0 || *retryDelay < 0 {
		fmt.Fprintln(os.Stderr, "间隔不能为负数")
		return 2
	}

	initTerminal()
	files := resolveDataFiles(*portable, programDir(), userDataDir())
	if *dataDir != "" {
		files = DataFiles{Root: *dataDir}
	}
	settings := defaults
	settings.Stagger = time.Duration(*stagger * float64(time.Second))
	settings.RetryDelay = time.Duration(*retryDelay * float64(time.Second))

	code, err := NewApp(files, settings).Run(context.Background())
	switch {
	case errors.Is(err, errQuit):
		fmt.Println()
		fmt.Println(paint("已退出。", sDim))
		code = 130
	case err != nil:
		fail("%v", err)
		code = 1
	}
	pauseIfDoubleClicked()
	return code
}

// pauseIfDoubleClicked Windows 双击运行时窗口会在退出后立即关闭，留一个回车让用户看清结果。
func pauseIfDoubleClicked() {
	if launchedByDoubleClick() {
		fmt.Print("按回车关闭窗口。")
		_, _ = readLine()
	}
}
