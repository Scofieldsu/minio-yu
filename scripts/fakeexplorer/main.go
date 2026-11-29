// fakeexplorer 编译成 explorer.exe 后，以子进程运行给定程序，用来在 CI 里模拟资源管理器双击：
// mousetrap.StartedByExplorer 只比较父进程的文件名。
//
//	go build -o <目录>\explorer.exe ./scripts/fakeexplorer
//	<目录>\explorer.exe minio-yu.exe version
package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "用法：explorer.exe <程序> [参数...]")
		os.Exit(2)
	}
	cmd := exec.Command(os.Args[1], os.Args[2:]...)
	// 不接 stdin：被拦截的程序会等待回车，空输入让它立即退出而不是卡住
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			os.Exit(ee.ExitCode())
		}
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
