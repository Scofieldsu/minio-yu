// Package mousetrap 替换 github.com/inconshreveable/mousetrap（见根目录 go.mod 的 replace）。
//
// minio 与 mc 在 init 里用 StartedByExplorer 拦截资源管理器双击并退出，init 先于 main 运行，
// 会挡住启动器（internal/yulauncher）的双击桌面模式，所以这里始终返回 false。
package mousetrap

// StartedByExplorer 始终返回 false。
func StartedByExplorer() bool { return false }
