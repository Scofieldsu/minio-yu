# MinIO Yu {{VERSION}}（Linux amd64）

MinIO Yu 是带网页管理界面的文件存储服务，整个服务就是一个程序 `minio-yu`。

## 快速开始

```bash
tar -xzf minio-yu-{{VERSION}}-linux-amd64.tar.gz
cd minio-yu-{{VERSION}}-linux-amd64

# 1. 初始化：设置管理员账号、密码、数据目录和端口（只需一次）
./minio-yu setup --home ~/minio-yu

# 2. 前台运行，Ctrl+C 退出
./minio-yu run --home ~/minio-yu
```

启动后用浏览器打开 `http://<服务器 IP>:9001`（端口以初始化时填写的为准），用管理员账号登录。

`--home` 目录保存配置（`config.env`）、数据（默认 `data/`）和日志（`logs/`）。不写 `--home` 时依次使用环境变量 `YU_HOME`、程序所在目录。

> 网页初始化向导只在本机 `127.0.0.1` 上提供。远程服务器请用上面的 `setup` 命令，或者先建立 SSH 隧道
> （`ssh -L 9001:127.0.0.1:9001 <服务器>`）再在自己电脑的浏览器里打开 `http://127.0.0.1:9001`。

## 作为 systemd 服务运行（开机自启）

```bash
sudo mkdir -p /opt/minio-yu
sudo cp minio-yu /opt/minio-yu/
sudo /opt/minio-yu/minio-yu setup --home /opt/minio-yu
sudo /opt/minio-yu/minio-yu service install --home /opt/minio-yu   # 安装、设为开机自启并启动
```

| 操作 | 命令 |
| --- | --- |
| 查看状态 | `sudo /opt/minio-yu/minio-yu service status --home /opt/minio-yu` |
| 启动 / 停止 / 重启 | `sudo /opt/minio-yu/minio-yu service start\|stop\|restart --home /opt/minio-yu` |
| 关闭 / 开启开机自启 | `sudo /opt/minio-yu/minio-yu service disable\|enable --home /opt/minio-yu` |
| 卸载服务（保留数据） | `sudo /opt/minio-yu/minio-yu service uninstall --home /opt/minio-yu` |
| 查看服务日志 | `journalctl -u minio-yu -f`，或 `/opt/minio-yu/logs/` |

服务安装后，网页「服务管理」页里的启动、停止、重启、开机自启按钮同样可用。

## 重置管理员密码

```bash
sudo /opt/minio-yu/minio-yu passwd --home /opt/minio-yu
sudo /opt/minio-yu/minio-yu service restart --home /opt/minio-yu   # 服务在运行时需要重启生效
```

## 其他

- 查看版本：`./minio-yu version`
- 下载源码后也可以用 `scripts/yu.sh` 打开功能菜单（环境检查、构建、运行、服务管理、日志、备份配置等）。
