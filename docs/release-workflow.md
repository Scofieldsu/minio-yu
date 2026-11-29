# MinIO Yu 发布流程

## 构建要求

### 本地编译

**Windows 用户**（推荐）：
- Go 1.24+
- launcher 在 Windows 上**无需 CGO**，直接 `go build` 即可

**macOS 用户**：
- Go 1.24+ + Xcode（launcher 的 systray 需要 Cocoa.framework，依赖 CGO）

**Linux 用户**：
- Go 1.24+ + `libayatana-appindicator3-dev`（launcher 的 systray 依赖 GTK）
  ```bash
  # Ubuntu/Debian
  sudo apt install libayatana-appindicator3-dev
  ```

### 交叉编译

**MinIO 服务端**: 纯 Go，`CGO_ENABLED=0` 交叉编译到任意平台

**Launcher**:
- Windows: `CGO_ENABLED=0` 交叉编译（systray 是纯 Go 实现）
- macOS: 仅支持原生编译（需要 Cocoa）
- Linux: 仅支持原生编译（需要 GTK）

## 本地构建

```bash
# 1. Windows 本机编译（最简单）
cd C:\path\to\minio-yu
bash scripts/build-release.sh v1.0.0

# 输出:
# dist/v1.0.0/minio-yu-v1.0.0-windows-amd64.zip
#   ├── minio.exe           (MinIO 服务端)
#   ├── minio-yu.exe        (Launcher)
#   └── README.txt

# 2. macOS 本机编译
cd /path/to/minio-yu
bash scripts/build-release.sh v1.0.0

# 输出:
# dist/v1.0.0/minio-yu-v1.0.0-darwin-{amd64,arm64}.tar.gz

# 3. 仅编译 launcher（快速测试）
cd launcher
go build -ldflags "-s -w -X main.version=dev" -o minio-yu.exe .
```

## CI/CD 流程

GitHub Actions 自动构建 (`.github/workflows/release.yml`):
- 推送 `v*` tag 时触发
- 三个 runner 分别编译 Windows/macOS/Linux launcher（原生编译）
- MinIO 服务端在各 runner 上交叉编译全平台
- 最终汇总到一个 Draft Release，手动审查后 Publish

## 版本号规范

遵循 Semantic Versioning:
- `v1.0.0`: 正式版
- `v1.0.0-beta.1`: Beta 版
- `v1.0.0-rc.1`: Release Candidate
- `dev-abc1234`: 开发版（脚本自动生成自 git commit）

## 发布清单

- [ ] 更新 `CHANGELOG.md`
- [ ] 确认所有测试通过
- [ ] 本地执行 `build-release.sh` 验证构建
- [ ] 打 tag: `git tag v1.0.0 && git push origin v1.0.0`
- [ ] 触发 CI 构建
- [ ] 验证发布包
- [ ] 编写 Release Notes
- [ ] 发布 GitHub Release

## 手动发布步骤

```bash
# 1. 更新版本号
export VERSION=v1.0.0

# 2. 构建所有平台
bash scripts/build-release.sh $VERSION

# 3. 创建 GitHub Release
gh release create $VERSION \
  --title "MinIO Yu $VERSION" \
  --notes-file docs/release-notes/$VERSION.md \
  dist/$VERSION/*.zip \
  dist/$VERSION/*.tar.gz

# 4. 验证下载链接
gh release view $VERSION
```

## 疑难解答

### CGO 依赖问题
```
# launcher/tray/tray.go 依赖 systray，各平台依赖:
# - Windows: user32.dll (系统库，CGO_ENABLED=0 即可)
# - macOS: Cocoa.framework (需要 Xcode，仅原生编译)
# - Linux: libappindicator3/libayatana-appindicator3 (GTK)
```

### macOS 交叉编译失败
```
# 错误: ld: framework not found Cocoa
# 解决: 只能在 macOS 上原生编译，或跳过 launcher
```

## 测试发布包

```bash
# Windows
unzip minio-yu-v1.0.0-windows-amd64.zip
cd minio-yu-v1.0.0-windows-amd64
./minio-yu.exe --help
./minio-yu.exe run  # Ctrl+C 停止

# macOS
tar xzf minio-yu-v1.0.0-darwin-amd64.tar.gz
cd minio-yu-v1.0.0-darwin-amd64
./minio-yu --help
./minio-yu run

# 验证检查项:
# - 二进制可执行
# - 生成 config.env
# - 启动 minio 子进程
# - 管理器 UI 可访问 (http://localhost:9002)
# - 日志正常滚动
```

## 更新文档

发布后更新:
- README.md 中的下载链接
- docs/installation.md 中的版本号
- docs/CHANGELOG.md 新增版本记录
