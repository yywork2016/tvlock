#!/usr/bin/env bash
# 一键构建 + 安装（在 Mac 上跑，Windows 不能编译 iOS）。
#
#   ./scripts/build_and_install.sh                      # 装到 iOS 模拟器
#   ./scripts/build_and_install.sh --device <UDID>      # 装到已连接的真机
#   ./scripts/build_and_install.sh --device <UDID> --team ABCDE12345
#
# 免费 Apple ID 的签名 7 天过期，重新跑一次本脚本即可续上；
# 付费开发者账号（$99/年）签出来的可以跑 1 年。
set -euo pipefail

cd "$(dirname "$0")/.."

MODE="simulator"
DEVICE=""
TEAM=""
BUNDLE_ID="com.kidslock.parent"

while [[ $# -gt 0 ]]; do
  case "$1" in
    --device) DEVICE="$2"; MODE="device"; shift 2 ;;
    --team) TEAM="$2"; shift 2 ;;
    --bundle-id) BUNDLE_ID="$2"; shift 2 ;;
    --simulator) MODE="simulator"; shift 1 ;;
    -h|--help) sed -n '2,12p' "$0"; exit 0 ;;
    *) echo "未知参数：$1"; exit 1 ;;
  esac
done

command -v xcodebuild >/dev/null 2>&1 || {
  echo "找不到 xcodebuild：需要在 macOS 上装 Xcode（App Store 免费）。"
  exit 1
}

if [[ ! -d ParentApp.xcodeproj ]]; then
  if command -v xcodegen >/dev/null 2>&1; then
    echo "==> 生成 Xcode 工程"
    xcodegen generate
  else
    echo "没有 ParentApp.xcodeproj，也没有 xcodegen。先执行：brew install xcodegen"
    exit 1
  fi
fi

SETTINGS=()
[[ -n "$TEAM" ]] && SETTINGS+=("DEVELOPMENT_TEAM=$TEAM")
[[ -n "$TEAM" ]] && SETTINGS+=("CODE_SIGN_STYLE=Automatic")
SETTINGS+=("PRODUCT_BUNDLE_IDENTIFIER=$BUNDLE_ID")

if [[ "$MODE" == "simulator" ]]; then
  DESTINATION="platform=iOS Simulator,name=iPhone 15"
  echo "==> 构建（模拟器）"
  xcodebuild -project ParentApp.xcodeproj -scheme ParentApp -configuration Debug \
    -destination "$DESTINATION" -derivedDataPath build "${SETTINGS[@]}" build | tail -20

  APP="build/Build/Products/Debug-iphonesimulator/ParentApp.app"
  [[ -d "$APP" ]] || { echo "构建产物不存在：$APP"; exit 1; }

  echo "==> 启动模拟器并安装"
  xcrun simctl boot "iPhone 15" 2>/dev/null || true
  open -a Simulator
  xcrun simctl install booted "$APP"
  xcrun simctl launch booted "$BUNDLE_ID"
  echo "完成：模拟器里已启动「家长端」"
else
  [[ -n "$DEVICE" ]] || { echo "--device 需要传入设备 UDID"; exit 1; }
  echo "==> 构建（真机 $DEVICE）"
  xcodebuild -project ParentApp.xcodeproj -scheme ParentApp -configuration Debug \
    -destination "id=$DEVICE" -derivedDataPath build -allowProvisioningUpdates \
    "${SETTINGS[@]}" build | tail -30

  APP="build/Build/Products/Debug-iphoneos/ParentApp.app"
  [[ -d "$APP" ]] || { echo "构建产物不存在：$APP"; exit 1; }

  echo "==> 安装到真机"
  if xcrun devicectl --version >/dev/null 2>&1; then
    xcrun devicectl device install app --device "$DEVICE" "$APP"
  else
    command -v ios-deploy >/dev/null 2>&1 || { echo "需要 Xcode 15+（devicectl）或 brew install ios-deploy"; exit 1; }
    ios-deploy --bundle "$APP" --id "$DEVICE"
  fi
  echo "完成：手机上已安装「家长端」"
  echo "提示：首次运行需在「设置 → 通用 → VPN与设备管理」里信任开发者证书。"
fi
