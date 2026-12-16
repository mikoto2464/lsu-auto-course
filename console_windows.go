//go:build windows

package main

import (
	"os"
	"unsafe"

	"golang.org/x/sys/windows"
)

// enableVirtualTerminal 开启 Windows 控制台的 ANSI 转义支持（颜色、光标移动）。
func enableVirtualTerminal() bool {
	h := windows.Handle(windows.Stdout)
	var mode uint32
	if err := windows.GetConsoleMode(h, &mode); err != nil {
		return false
	}
	if mode&windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING != 0 {
		return true
	}
	return windows.SetConsoleMode(h, mode|windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING) == nil
}

var (
	kernel32                  = windows.NewLazySystemDLL("kernel32.dll")
	procGetConsoleProcessList = kernel32.NewProc("GetConsoleProcessList")
	procGetConsoleOutputCP    = kernel32.NewProc("GetConsoleOutputCP")
)

// launchedByDoubleClick 控制台只挂着本进程时，说明是资源管理器双击打开的新窗口。
func launchedByDoubleClick() bool {
	var pids [4]uint32
	n, _, _ := procGetConsoleProcessList.Call(uintptr(unsafe.Pointer(&pids[0])), uintptr(len(pids)))
	return n == 1
}

// legacyConsole 旧版控制台（conhost）在中日韩代码页下会把制表符等“宽度不定”的字符按双宽显示，
// 表格会错位，此时改用 ASCII 字符。Windows Terminal、VS Code 等现代终端不受影响。
func legacyConsole() bool {
	if os.Getenv("WT_SESSION") != "" || os.Getenv("TERM_PROGRAM") != "" || os.Getenv("ConEmuANSI") == "ON" {
		return false
	}
	cp, _, _ := procGetConsoleOutputCP.Call()
	switch cp {
	case 932, 936, 949, 950:
		return true
	}
	return false
}
