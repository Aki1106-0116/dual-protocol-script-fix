#!/usr/bin/env bash
set -Eeuo pipefail

REPO="${DPS_REPO:-Aki1106-0116/dual-protocol-script-fix}"
BIN="/usr/local/bin/dual-protocol-script-fix"
TUI_LINK="/usr/local/bin/tui"
FORCE_SOURCE="${FORCE_SOURCE:-0}"
INSTALL_MIO="${INSTALL_MIO:-0}"
INSTALL_HY2="${INSTALL_HY2:-0}"

MIO_OFFICIAL_URL="https://raw.githubusercontent.com/orgmio/mio/refs/heads/stable/docs/scripts/mio-install.sh"
HY2_OFFICIAL_URL="https://get.hy2.sh/"

log()  { printf '[INFO] %s\n' "$*"; }
ok()   { printf '[ OK ] %s\n' "$*"; }
warn() { printf '[WARN] %s\n' "$*" >&2; }
die()  { printf '[ERR ] %s\n' "$*" >&2; exit 1; }

[[ "${EUID:-$(id -u)}" -eq 0 ]] || die "请以 root 权限运行 install.sh"
command -v curl >/dev/null 2>&1 || die "缺少 curl，请先安装 curl"
command -v systemctl >/dev/null 2>&1 || die "仅支持 systemd 系统"

ARCH="$(uname -m)"
case "$ARCH" in
  x86_64|amd64) GOARCH="amd64" ;;
  aarch64|arm64) GOARCH="arm64" ;;
  *) die "不支持的 CPU 架构: $ARCH" ;;
esac

SCRIPT_DIR=""
if [[ -n "${BASH_SOURCE[0]:-}" && -f "${BASH_SOURCE[0]}" ]]; then
  SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
fi

TEMP_DIR="$(mktemp -d)"
trap 'rm -rf "$TEMP_DIR"' EXIT

install_tui_binary() {
  local candidate="$TEMP_DIR/dual-protocol-script-fix"

  # 1. 本地源码优先（如果安装了 Go）
  if [[ -n "$SCRIPT_DIR" && -f "$SCRIPT_DIR/cmd/dual-protocol-script-fix/main.go" && -f "$SCRIPT_DIR/go.mod" ]] \
    && command -v go >/dev/null 2>&1; then
    log "从本地源码编译 TUI 面板..."
    (cd "$SCRIPT_DIR" && CGO_ENABLED=0 go build -buildvcs=false -trimpath -ldflags "-s -w" -o "$candidate" ./cmd/dual-protocol-script-fix)
    install -m 755 "$candidate" "$BIN"
    ln -sf "$BIN" "$TUI_LINK"
    return 0
  fi

  # 2. 尝试下载 GitHub Release 预编译二进制
  if [[ "$FORCE_SOURCE" != "1" ]]; then
    local url="https://github.com/${REPO}/releases/latest/download/dual-protocol-script-fix-linux-${GOARCH}.tar.gz"
    log "尝试下载预编译版本 (${GOARCH})..."
    if curl -fsSL --retry 2 "$url" -o "$TEMP_DIR/release.tar.gz" \
      && curl -fsSL --retry 2 "${url}.sha256" -o "$TEMP_DIR/release.sha256" \
      && (cd "$TEMP_DIR" && expected="$(awk 'NR==1 {print $1}' release.sha256)" && printf '%s  release.tar.gz\n' "$expected" | sha256sum -c -) \
      && tar xzf "$TEMP_DIR/release.tar.gz" -C "$TEMP_DIR" \
      && [[ -x "$TEMP_DIR/dual-protocol-script-fix" ]]; then
      install -m 755 "$TEMP_DIR/dual-protocol-script-fix" "$BIN"
      ln -sf "$BIN" "$TUI_LINK"
      return 0
    fi
    warn "预编译 Release 不可用，改用源码编译"
  fi

  # 3. 从仓库源码编译
  command -v go >/dev/null 2>&1 || die "未找到 Go 编译器，请先安装 Go 或发布预编译 Release"
  local src_dir="$SCRIPT_DIR"
  if [[ -z "$src_dir" || ! -f "$src_dir/cmd/dual-protocol-script-fix/main.go" ]]; then
    src_dir="$TEMP_DIR/src"
    mkdir -p "$src_dir"
    curl -fsSL --retry 3 "https://github.com/${REPO}/archive/refs/heads/main.tar.gz" -o "$TEMP_DIR/src.tar.gz" \
      || die "下载源码失败: $REPO"
    tar xzf "$TEMP_DIR/src.tar.gz" -C "$src_dir" --strip-components=1
  fi
  log "从源码编译 TUI 面板..."
  (cd "$src_dir" && CGO_ENABLED=0 go build -buildvcs=false -trimpath -ldflags "-s -w" -o "$candidate" ./cmd/dual-protocol-script-fix)
  install -m 755 "$candidate" "$BIN"
  ln -sf "$BIN" "$TUI_LINK"
}

run_official_installer() {
  local name="$1" url="$2"
  local script="$TEMP_DIR/${name}-install.sh"
  log "下载并运行 ${name} 官方安装脚本 (${url})..."
  curl -fsSL "$url" -o "$script"
  bash "$script"
}

install_tui_binary
ok "TUI 面板安装完成: $("$BIN" version)"

if [[ "$INSTALL_MIO" == "1" ]]; then
  run_official_installer "mio" "$MIO_OFFICIAL_URL"
fi

if [[ "$INSTALL_HY2" == "1" ]]; then
  run_official_installer "hysteria2" "$HY2_OFFICIAL_URL"
fi

echo
ok "安装完成！直接运行以下命令打开管理面板："
echo "  tui"
echo
echo "也可以通过面板菜单或以下命令调用官方脚本安装/更新："
echo "  tui install mio"
echo "  tui install hy2"
echo "  tui install all"
