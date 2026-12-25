# dual-protocol-script-fix

用于管理 **mio** 与 **Hysteria2** 官方程序的轻量级终端 TUI 面板。

- 仅使用官方安装方式，不魔改二进制或系统服务：
  - **mio**：`https://raw.githubusercontent.com/orgmio/mio/refs/heads/stable/docs/scripts/mio-install.sh`（服务 `mio`，配置 `/etc/mio/config.toml`）
  - **Hysteria2**：`https://get.hy2.sh/`（服务 `hysteria-server`，配置 `/etc/hysteria/config.yaml`）
- 无 WebUI、无后台常驻进程、无 Xray/REALITY 依赖。

## 安装

```bash
bash <(curl -fsSL https://raw.githubusercontent.com/Aki1106-0116/dual-protocol-script-fix/main/install.sh)
```

本地源码安装：

```bash
sudo bash install.sh
```

安装面板的同时顺便运行官方脚本安装 mio / Hysteria2：

```bash
INSTALL_MIO=1 INSTALL_HY2=1 sudo bash install.sh
```

## 使用

```bash
tui                      # 启动交互式 TUI 面板
tui status               # 查看 mio 与 Hysteria2 状态和版本
tui info                 # 查看 mio 节点信息与 Hysteria2 配置摘要
tui install mio|hy2|all  # 调用官方脚本安装或更新
tui restart mio|hy2|all  # 重启服务
tui log mio|hy2          # 查看日志
tui uninstall mio|hy2|all
```

## 目录结构

```text
.
├── cmd/dual-protocol-script-fix/   # CLI 入口
├── internal/
│   ├── mio/                        # mio 官方安装与管理
│   ├── hy2/                        # Hysteria2 官方安装与管理
│   ├── systemd/                    # systemctl / journalctl / 交互式脚本封装
│   └── tui/                        # 交互式终端菜单
├── install.sh                      # 面板安装脚本
└── .github/workflows/release.yaml  # CI 测试与发布
```
