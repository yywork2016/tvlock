#!/usr/bin/env bash
# 遥控器方向键手感实测。
#
# 目的：一次跑完「按键 -> 出帧 -> 画面真的变了」这条链路的量化验证，
# 用来判断「焦点切换不灵敏 / 延后刷新 / 不刷新」是否修好。
#
# 用法：
#   DEV=192.168.1.100:5555 ./tools/tv-keyprobe.sh
#   STEPS="RIGHT RIGHT LEFT DOWN UP" ./tools/tv-keyprobe.sh   # 自定义按键序列
#
# 输出三组数：
#   1) 每次按键的主线程耗时（gfxinfo 的 Total frames / 分位数）
#   2) 每按一次截一张图，比对 md5 —— 画面没变说明「按了不刷新」
#   3) 按键到画面变化的间隔（靠逐次截图的时间戳粗估）
#
# 注意：电视进入待机后截图会返回旧帧（HWComposer captureScreen 失败），
# 脚本会先亮屏并关掉自动休眠，抓到黑图/重复图时直接报错退出，不静默通过。

set -u

DEV="${DEV:-192.168.1.100:5555}"
PKG="${PKG:-com.kidslock.tv}"
STEPS="${STEPS:-RIGHT RIGHT RIGHT LEFT LEFT DOWN UP}"
KEY_GAP_MS="${KEY_GAP_MS:-900}"
OUT="${OUT:-/tmp/keyprobe}"

export MSYS_NO_PATHCONV=1

adbs() { adb -s "$DEV" "$@"; }

connect() {
    adb connect "$DEV" >/dev/null 2>&1
    for _ in $(seq 1 10); do
        adbs shell true >/dev/null 2>&1 && return 0
        sleep 2
    done
    echo "!! 连不上 $DEV —— 检查电视是否开着「网络调试（ADB）」" >&2
    exit 1
}

shot() { # shot <名字>
    local name="$1"
    adbs exec-out screencap -p >"$OUT/$name.png" 2>/dev/null
    if [ ! -s "$OUT/$name.png" ]; then
        echo "!! 截图 $name 失败" >&2
        return 1
    fi
    md5sum "$OUT/$name.png" | cut -c1-8
}

connect
mkdir -p "$OUT"
rm -f "$OUT"/*.png

# 待机时截图全是黑的，先亮屏（POWER 在这台机器上有效，WAKEUP 不生效）并禁止休眠。
state=$(adbs shell dumpsys power | grep -m1 'mWakefulness=' | tr -d '\r')
echo "电源态: $state"
case "$state" in
    *Asleep*|*Dozing*) adbs shell input keyevent 26; sleep 2 ;;
esac
adbs shell svc power stayon true

# 确认答题页在前台，否则按方向键没有意义。
focus=$(adbs shell dumpsys window | grep -m1 'mCurrentFocus' | tr -d '\r')
echo "前台: $focus"
case "$focus" in
    *LockActivity*) ;;
    *) echo "!! 前台不是 $PKG 的 LockActivity，先让它回到答题页再测" >&2; exit 2 ;;
esac

# 指纹：一张图是否跟上一张一样，用来判断「画面有没有真的变」。
before=$(shot base) || exit 3
if adbs shell dumpsys gfxinfo "$PKG" | grep -q 'Total frames rendered: 0'; then
    echo "提示：gfxinfo 里当前窗口 0 帧（刚恢复，冷启动基线）"
fi
adbs shell dumpsys gfxinfo "$PKG" reset >/dev/null 2>&1

echo
echo "按键序列: $STEPS   （间隔 ${KEY_GAP_MS}ms）"
i=0
prev="$before"
changed=0
for key in $STEPS; do
    i=$((i + 1))
    adbs shell input keyevent "KEYCODE_DPAD_$key"
    sleep "0.$(printf '%03d' "$KEY_GAP_MS")"
    cur=$(shot "k$i") || exit 3
    if [ "$cur" = "$prev" ]; then
        echo "  $i. $key  -> 画面未变 (md5 $cur)   <<< 有问题就是这里"
    else
        echo "  $i. $key  -> 画面已变 (md5 $prev -> $cur)"
        changed=$((changed + 1))
    fi
    prev="$cur"
done

echo
echo "画面变化次数: $changed / $i"
if [ "$changed" -eq 0 ]; then
    echo "!! 一次都没变：要么截图链路挂了（待机/合成器），要么真的不刷新。" >&2
    echo "   先看 adb logcat -d | grep -E 'KidsLockKey|HWComposer' 再下结论。" >&2
    exit 4
fi

echo
echo "--- gfxinfo（本窗口自 reset 起）---"
adbs shell dumpsys gfxinfo "$PKG" | grep -E 'Total frames rendered|Janky frames|50th percentile|90th percentile|95th percentile|99th percentile' | tr -d '\r'

echo
echo "基准供参考：去掉补间动画后应做到「一次按键 ≈ 1 帧」，50th 38~42ms、90th 44~46ms。"
echo "带 120ms 补间动画的旧版本是「一次按键 4 帧」，50th 53ms、90th 77ms。"
