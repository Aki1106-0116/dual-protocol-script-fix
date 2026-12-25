package hy2

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/Aki1106-0116/dual-protocol-script-fix/internal/systemd"
	"gopkg.in/yaml.v3"
)

const (
	InstallScriptURL = "https://get.hy2.sh/"
	BinaryPath       = "/usr/local/bin/hysteria"
	ConfigPath       = "/etc/hysteria/config.yaml"
	ServiceName      = "hysteria-server"
)

func Installed() bool {
	if _, err := os.Stat(BinaryPath); err == nil {
		return true
	}
	_, err := exec.LookPath("hysteria")
	return err == nil
}

func Version() string {
	bin := BinaryPath
	if _, err := os.Stat(bin); err != nil {
		found, err := exec.LookPath("hysteria")
		if err != nil {
			return "未安装"
		}
		bin = found
	}
	out, err := exec.Command(bin, "version").Output()
	if err != nil {
		return "已安装（版本未知）"
	}
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "Version:") {
			return strings.TrimSpace(strings.TrimPrefix(line, "Version:"))
		}
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	if len(lines) > 0 && lines[0] != "" {
		return lines[0]
	}
	return "已安装"
}

func Status() string {
	if !Installed() {
		return "not-installed"
	}
	return systemd.Status(ServiceName)
}

func InstallOrUpdate() error {
	return systemd.RunRemoteScript(InstallScriptURL)
}

func ValidateConfig(data []byte) error {
	var doc map[string]any
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return fmt.Errorf("YAML 语法无效: %w", err)
	}
	if len(doc) == 0 {
		return errors.New("配置文件为空")
	}
	if doc["listen"] == nil {
		return errors.New("缺少 listen 字段")
	}
	if doc["auth"] == nil {
		return errors.New("缺少 auth 字段")
	}
	return nil
}

func Summary() (string, error) {
	data, err := os.ReadFile(ConfigPath)
	if err != nil {
		return "", fmt.Errorf("读取 %s 失败: %w", ConfigPath, err)
	}
	var doc map[string]any
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return "", fmt.Errorf("解析 %s 失败: %w", ConfigPath, err)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "配置文件: %s\n", ConfigPath)
	if v, ok := doc["listen"]; ok {
		fmt.Fprintf(&b, "监听地址: %v\n", v)
	}
	if acme, ok := doc["acme"].(map[string]any); ok {
		if domains, ok := acme["domains"]; ok {
			fmt.Fprintf(&b, "ACME 域名: %v\n", domains)
		}
	}
	if tlsCfg, ok := doc["tls"].(map[string]any); ok {
		if cert, ok := tlsCfg["cert"]; ok {
			fmt.Fprintf(&b, "TLS 证书: %v\n", cert)
		}
	}
	if auth, ok := doc["auth"].(map[string]any); ok {
		if t, ok := auth["type"]; ok {
			fmt.Fprintf(&b, "认证方式: %v\n", t)
		}
	}
	return strings.TrimSpace(b.String()), nil
}

func EditConfig() error {
	if _, err := os.Stat(ConfigPath); err != nil {
		return fmt.Errorf("配置文件不存在: %s（请先通过官方脚本安装或手动创建）", ConfigPath)
	}
	if err := systemd.OpenEditor(ConfigPath); err != nil {
		return err
	}
	data, err := os.ReadFile(ConfigPath)
	if err != nil {
		return err
	}
	return ValidateConfig(data)
}

func Start() error         { return systemd.Start(ServiceName) }
func Stop() error          { return systemd.Stop(ServiceName) }
func Restart() error       { return systemd.Restart(ServiceName) }
func Logs(lines int) error { return systemd.Logs(ServiceName, lines) }
func FollowLogs() error    { return systemd.FollowLogs(ServiceName) }

func Uninstall() error {
	return systemd.RunRemoteScript(InstallScriptURL, "--remove")
}
