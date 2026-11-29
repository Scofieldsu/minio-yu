//go:build windows

package process

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// 需要预先编译的子进程：设置 YU_CTRLBREAK_CHILD 指向捕获 os.Interrupt 后写文件的程序。
func TestStopProcessGraceful(t *testing.T) {
	child := os.Getenv("YU_CTRLBREAK_CHILD")
	if child == "" {
		t.Skip("YU_CTRLBREAK_CHILD 未设置")
	}
	if hwnd, _, _ := procGetConsoleWindow.Call(); hwnd == 0 {
		t.Skip("当前进程没有控制台，CTRL_BREAK 无法送达")
	}
	marker := filepath.Join(t.TempDir(), "marker")
	cmd := exec.Command(child, marker)
	setProcAttr(cmd)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	time.Sleep(500 * time.Millisecond)
	stopProcess(cmd.Process)
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		cmd.Process.Kill()
		t.Fatal("进程未在 5 秒内退出")
	}
	if b, _ := os.ReadFile(marker); string(b) != "graceful" {
		t.Fatalf("子进程没有走优雅退出，marker=%q", b)
	}
}
