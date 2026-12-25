package systemd

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

func Status(service string) string {
	out, err := exec.Command("systemctl", "is-active", service).Output()
	state := strings.TrimSpace(string(out))
	if state != "" {
		return state
	}
	if err != nil {
		return "unknown"
	}
	return "inactive"
}

func Start(service string) error {
	return run("systemctl", "start", service)
}

func Stop(service string) error {
	return run("systemctl", "stop", service)
}

func Restart(service string) error {
	return run("systemctl", "restart", service)
}

func EnableNow(service string) error {
	return run("systemctl", "enable", "--now", service)
}

func DisableNow(service string) error {
	return run("systemctl", "disable", "--now", service)
}

func DaemonReload() error {
	return run("systemctl", "daemon-reload")
}

func Logs(service string, lines int) error {
	if lines <= 0 {
		lines = 50
	}
	return RunInteractive("journalctl", "-u", service, "-n", strconv.Itoa(lines), "--no-pager")
}

func FollowLogs(service string) error {
	return RunInteractive("journalctl", "-u", service, "-f")
}

func RunInteractive(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func RunRemoteScript(url string, args ...string) error {
	tmp, err := os.CreateTemp("", "dps-official-install-*.sh")
	if err != nil {
		return fmt.Errorf("创建临时脚本失败: %w", err)
	}
	path := tmp.Name()
	_ = tmp.Close()
	defer os.Remove(path)

	if err := RunInteractive("curl", "-fsSL", url, "-o", path); err != nil {
		return fmt.Errorf("下载官方脚本失败 (%s): %w", url, err)
	}
	cmdArgs := append([]string{path}, args...)
	return RunInteractive("bash", cmdArgs...)
}

func OpenEditor(path string) error {
	editor := strings.TrimSpace(os.Getenv("EDITOR"))
	if editor == "" {
		for _, candidate := range []string{"nano", "vim", "vi"} {
			if _, err := exec.LookPath(candidate); err == nil {
				editor = candidate
				break
			}
		}
	}
	if editor == "" {
		return fmt.Errorf("未找到可用编辑器（请设置 EDITOR 或安装 nano/vi）")
	}
	return RunInteractive(editor, path)
}

func run(name string, args ...string) error {
	out, err := exec.Command(name, args...).CombinedOutput()
	if err != nil {
		msg := strings.TrimSpace(string(out))
		if msg != "" {
			return fmt.Errorf("%s %s: %w: %s", name, strings.Join(args, " "), err, msg)
		}
		return fmt.Errorf("%s %s: %w", name, strings.Join(args, " "), err)
	}
	return nil
}
