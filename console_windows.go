//go:build windows

package main

import (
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

var procGetConsoleProcessList = windows.NewLazySystemDLL("kernel32.dll").NewProc("GetConsoleProcessList")

// launchedByDoubleClick 控制台只挂着本进程时，说明是资源管理器双击打开的新窗口。
func launchedByDoubleClick() bool {
	var pids [4]uint32
	n, _, _ := procGetConsoleProcessList.Call(uintptrOf(&pids[0]), uintptr(len(pids)))
	return n == 1
}
