package tui

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/Aki1106-0116/dual-protocol-script-fix/internal/hy2"
	"github.com/Aki1106-0116/dual-protocol-script-fix/internal/mio"
)

func PrintStatus() {
	fmt.Println("================ 服务状态 ================")
	fmt.Printf("mio       : 状态=%-14s 版本=%s\n", mio.Status(), mio.Version())
	fmt.Printf("Hysteria2 : 状态=%-14s 版本=%s\n", hy2.Status(), hy2.Version())
	fmt.Println("==========================================")
}

func PrintInfo() {
	fmt.Println("---------------- mio 节点信息 ----------------")
	if info, err := mio.NodeInfo(); err != nil {
		fmt.Printf("未获取: %v\n", err)
	} else {
		fmt.Println(info)
	}
	fmt.Println()
	fmt.Println("------------- Hysteria2 配置摘要 -------------")
	if info, err := hy2.Summary(); err != nil {
		fmt.Printf("未获取: %v\n", err)
	} else {
		fmt.Println(info)
	}
}

func Run() {
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Println()
		PrintStatus()
		fmt.Println("1) 安装 / 更新 mio（官方脚本）")
		fmt.Println("2) 安装 / 更新 Hysteria2（官方脚本）")
		fmt.Println("3) 查看 mio 节点信息 & Hysteria2 配置摘要")
		fmt.Println("4) 编辑 mio 配置 (/etc/mio/config.toml)")
		fmt.Println("5) 编辑 Hysteria2 配置 (/etc/hysteria/config.yaml)")
		fmt.Println("6) 重启 mio")
		fmt.Println("7) 重启 Hysteria2")
		fmt.Println("8) 重启全部服务")
		fmt.Println("9) 查看 mio 日志")
		fmt.Println("10) 查看 Hysteria2 日志")
		fmt.Println("11) 卸载 mio")
		fmt.Println("12) 卸载 Hysteria2")
		fmt.Println("0) 退出")
		fmt.Print("请选择 [0-12]: ")

		line, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println()
			return
		}
		choice := strings.TrimSpace(line)
		fmt.Println()

		switch choice {
		case "1":
			runAction("安装/更新 mio", mio.InstallOrUpdate)
		case "2":
			runAction("安装/更新 Hysteria2", hy2.InstallOrUpdate)
		case "3":
			PrintInfo()
		case "4":
			if err := mio.EditConfig(); err != nil {
				fmt.Printf("[错误] %v\n", err)
			} else if confirm(reader, "配置已保存，是否立即重启 mio？[Y/n]: ") {
				runAction("重启 mio", mio.Restart)
			}
		case "5":
			if err := hy2.EditConfig(); err != nil {
				fmt.Printf("[错误] %v\n", err)
			} else if confirm(reader, "配置校验通过，是否立即重启 Hysteria2？[Y/n]: ") {
				runAction("重启 Hysteria2", hy2.Restart)
			}
		case "6":
			runAction("重启 mio", mio.Restart)
		case "7":
			runAction("重启 Hysteria2", hy2.Restart)
		case "8":
			if mio.Installed() {
				runAction("重启 mio", mio.Restart)
			}
			if hy2.Installed() {
				runAction("重启 Hysteria2", hy2.Restart)
			}
		case "9":
			_ = mio.Logs(80)
		case "10":
			_ = hy2.Logs(80)
		case "11":
			if confirm(reader, "确认卸载 mio？[y/N]: ") {
				runAction("卸载 mio", mio.Uninstall)
			}
		case "12":
			if confirm(reader, "确认卸载 Hysteria2？[y/N]: ") {
				runAction("卸载 Hysteria2", hy2.Uninstall)
			}
		case "0", "q", "quit", "exit":
			return
		default:
			fmt.Println("无效选项，请重新输入。")
		}
	}
}

func runAction(label string, fn func() error) {
	if err := fn(); err != nil {
		fmt.Printf("[失败] %s: %v\n", label, err)
		return
	}
	fmt.Printf("[完成] %s\n", label)
}

func confirm(reader *bufio.Reader, prompt string) bool {
	fmt.Print(prompt)
	line, err := reader.ReadString('\n')
	if err != nil {
		return false
	}
	ans := strings.ToLower(strings.TrimSpace(line))
	if strings.Contains(prompt, "[Y/n]") {
		return ans == "" || ans == "y" || ans == "yes"
	}
	return ans == "y" || ans == "yes"
}
