package mio

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/Aki1106-0116/dual-protocol-script-fix/internal/systemd"
)

const (
	InstallScriptURL = "https://raw.githubusercontent.com/orgmio/mio/refs/heads/stable/docs/scripts/mio-install.sh"
	BinaryPath       = "/usr/bin/mio"
	ConfigPath       = "/etc/mio/config.toml"
	InfoPath         = "/etc/mio/node-info.txt"
	ServiceName      = "mio"
)

func Installed() bool {
	_, err := os.Stat(BinaryPath)
	return err == nil
}

func Version() string {
	if !Installed() {
		return "未安装"
	}
	out, err := exec.Command(BinaryPath, "version", "-n").Output()
	if err != nil {
		out, err = exec.Command(BinaryPath, "version").Output()
		if err != nil {
			return "已安装（版本未知）"
		}
	}
	return strings.TrimSpace(string(out))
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

func NodeInfo() (string, error) {
	if !Installed() {
		return "", fmt.Errorf("mio 尚未安装")
	}
	if out, err := exec.Command(BinaryPath, "node-info", "--details").CombinedOutput(); err == nil {
		text := strings.TrimSpace(string(out))
		if text != "" {
			return text, nil
		}
	}
	data, err := os.ReadFile(InfoPath)
	if err != nil {
		return "", fmt.Errorf("无法读取 mio 节点信息（%s）: %w", InfoPath, err)
	}
	return strings.TrimSpace(string(data)), nil
}

func EditConfig() error {
	if _, err := os.Stat(ConfigPath); err != nil {
		return fmt.Errorf("配置文件不存在: %s", ConfigPath)
	}
	return systemd.OpenEditor(ConfigPath)
}

func Start() error         { return systemd.Start(ServiceName) }
func Stop() error          { return systemd.Stop(ServiceName) }
func Restart() error       { return systemd.Restart(ServiceName) }
func Logs(lines int) error { return systemd.Logs(ServiceName, lines) }
func FollowLogs() error    { return systemd.FollowLogs(ServiceName) }

func Uninstall() error {
	_ = systemd.DisableNow(ServiceName)
	for _, path := range []string{
		"/etc/systemd/system/mio.service",
		BinaryPath,
	} {
		_ = os.Remove(path)
	}
	_ = os.RemoveAll("/etc/mio")
	_ = systemd.DaemonReload()
	return nil
}
