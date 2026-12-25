package main

import (
	"fmt"
	"os"

	"github.com/Aki1106-0116/dual-protocol-script-fix/internal/hy2"
	"github.com/Aki1106-0116/dual-protocol-script-fix/internal/mio"
	"github.com/Aki1106-0116/dual-protocol-script-fix/internal/tui"
)

var version = "dev"

func main() {
	if len(os.Args) < 2 {
		tui.Run()
		return
	}

	switch os.Args[1] {
	case "-version", "--version", "version":
		fmt.Println("dual-protocol-script-fix", version)
	case "status":
		tui.PrintStatus()
	case "info":
		tui.PrintInfo()
	case "install":
		target := "all"
		if len(os.Args) > 2 {
			target = os.Args[2]
		}
		must(runInstall(target))
	case "restart":
		target := "all"
		if len(os.Args) > 2 {
			target = os.Args[2]
		}
		must(runRestart(target))
	case "log", "logs":
		target := "mio"
		if len(os.Args) > 2 {
			target = os.Args[2]
		}
		must(runLogs(target))
	case "uninstall":
		target := "all"
		if len(os.Args) > 2 {
			target = os.Args[2]
		}
		must(runUninstall(target))
	case "-h", "--help", "help":
		printUsage()
	default:
		fmt.Fprintf(os.Stderr, "未知命令: %s\n\n", os.Args[1])
		printUsage()
		os.Exit(1)
	}
}

func runInstall(target string) error {
	switch target {
	case "mio":
		return mio.InstallOrUpdate()
	case "hy2", "hysteria2":
		return hy2.InstallOrUpdate()
	case "all":
		if err := mio.InstallOrUpdate(); err != nil {
			return err
		}
		return hy2.InstallOrUpdate()
	default:
		return fmt.Errorf("未知安装目标: %s（支持 mio / hy2 / all）", target)
	}
}

func runRestart(target string) error {
	switch target {
	case "mio":
		return mio.Restart()
	case "hy2", "hysteria2":
		return hy2.Restart()
	case "all":
		if mio.Installed() {
			if err := mio.Restart(); err != nil {
				return err
			}
		}
		if hy2.Installed() {
			if err := hy2.Restart(); err != nil {
				return err
			}
		}
		return nil
	default:
		return fmt.Errorf("未知重启目标: %s（支持 mio / hy2 / all）", target)
	}
}

func runLogs(target string) error {
	switch target {
	case "mio":
		return mio.Logs(80)
	case "hy2", "hysteria2":
		return hy2.Logs(80)
	default:
		return fmt.Errorf("未知日志目标: %s（支持 mio / hy2）", target)
	}
}

func runUninstall(target string) error {
	switch target {
	case "mio":
		return mio.Uninstall()
	case "hy2", "hysteria2":
		return hy2.Uninstall()
	case "all":
		_ = mio.Uninstall()
		return hy2.Uninstall()
	default:
		return fmt.Errorf("未知卸载目标: %s（支持 mio / hy2 / all）", target)
	}
}

func must(err error) {
	if err != nil {
		fmt.Fprintf(os.Stderr, "错误: %v\n", err)
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println(`用法: tui [命令]

不带参数直接启动交互式 TUI 面板。

可用命令:
  status                    查看 mio 与 Hysteria2 运行状态与版本
  info                      查看 mio 节点信息与 Hysteria2 配置摘要
  install [mio|hy2|all]     通过官方脚本安装/更新
  restart [mio|hy2|all]     重启服务
  log [mio|hy2]             查看服务日志
  uninstall [mio|hy2|all]   卸载对应服务
  version                   显示版本`)
}
