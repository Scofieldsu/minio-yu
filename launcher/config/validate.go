package config

import (
	"fmt"
	"net"
)

// Validate 验证配置合法性，返回错误列表。线程安全。
func (c *Config) Validate() []error {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.validateLocked()
}

func (c *Config) validateLocked() []error {
	var errs []error
	if u := c.getLocked(KeyRootUser); u == "" {
		errs = append(errs, fmt.Errorf("%s 为空", KeyRootUser))
	} else if len(u) < 3 {
		errs = append(errs, fmt.Errorf("%s 至少 3 位", KeyRootUser))
	}
	if p := c.getLocked(KeyRootPassword); p == "" {
		errs = append(errs, fmt.Errorf("%s 为空", KeyRootPassword))
	} else if len(p) < 8 {
		errs = append(errs, fmt.Errorf("%s 至少 8 位", KeyRootPassword))
	}
	if err := validateAddress(c.getLocked(KeyAPIAddress)); err != nil {
		errs = append(errs, fmt.Errorf("%s: %w", KeyAPIAddress, err))
	}
	if err := validateAddress(c.getLocked(KeyConsoleAddress)); err != nil {
		errs = append(errs, fmt.Errorf("%s: %w", KeyConsoleAddress, err))
	}
	if err := validateAddress(c.getLocked(KeyManagerAddress)); err != nil {
		errs = append(errs, fmt.Errorf("%s: %w", KeyManagerAddress, err))
	}
	if c.getLocked(KeyAPIAddress) == c.getLocked(KeyConsoleAddress) {
		errs = append(errs, fmt.Errorf("API 与控制台地址不能相同"))
	}
	v := c.getLocked(KeyVolumes)
	if v == "" {
		errs = append(errs, fmt.Errorf("%s 为空", KeyVolumes))
	}
	return errs
}

func validateAddress(addr string) error {
	if addr == "" {
		return fmt.Errorf("地址为空")
	}
	_, port, err := net.SplitHostPort(addr)
	if err != nil {
		return fmt.Errorf("格式错误（需要 host:port）: %w", err)
	}
	if port == "" || port == "0" {
		return fmt.Errorf("端口为空或为 0")
	}
	return nil
}
