package config

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"os"
)

// CreateDefault 创建默认配置文件，生成随机密码。成功时返回密码。
func CreateDefault(path string) (password string, err error) {
	if _, err = os.Stat(path); err == nil {
		return "", fmt.Errorf("config file already exists: %s", path)
	}
	pwd, err := generatePassword(16)
	if err != nil {
		return "", fmt.Errorf("generate password: %w", err)
	}
	content := fmt.Sprintf(`# MinIO Yu Console 配置文件 (首次运行自动生成)
# 修改后重启服务生效

# === 管理员账号 ===
%s=%s
%s=%s

# === MinIO 服务地址 ===
%s=%s
%s=%s
%s=%s

# === Web 管理器（配置界面）===
%s=%s

# === 可选配置 ===
# MINIO_REGION_NAME=us-east-1
# %s=false
`,
		KeyRootUser, Defaults[KeyRootUser],
		KeyRootPassword, pwd,
		KeyAPIAddress, Defaults[KeyAPIAddress],
		KeyConsoleAddress, Defaults[KeyConsoleAddress],
		KeyVolumes, Defaults[KeyVolumes],
		KeyManagerAddress, Defaults[KeyManagerAddress],
		KeyAutoRestart,
	)
	if err = os.WriteFile(path, []byte(content), 0600); err != nil {
		return "", fmt.Errorf("write config: %w", err)
	}
	return pwd, nil
}

func generatePassword(length int) (string, error) {
	if length < 8 {
		length = 16
	}
	b := make([]byte, length)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	s := base64.URLEncoding.EncodeToString(b)
	if len(s) > length {
		s = s[:length]
	}
	return s, nil
}
