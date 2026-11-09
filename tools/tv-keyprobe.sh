#!/usr/bin/env bash
# 遥控器方向键手感实测。
#
# 目的：量化「按一次键要画几帧、画多久」，用来判断「焦点切换不灵敏 / 延后刷新」
# 是否修好。通过标准是「一次按键恰好一帧，90 分位 ≤ 50ms」。
#
# 用法：
#   DEV=192.168.1.100:5555 ./tools/tv-keyprobe.sh
#   STEPS="RIGHT LEFT DOWN RIGHT UP LEFT" ./tools/tv-keyprobe.sh
#   QUIET_SECONDS=45 ./tools/tv-keyprobe.sh   # 先让画面静止 45s 再测第一下
#
# ⚠️ 这台小米电视的 screencap 不可信，别拿截图判断 UI 刷没刷新：
#   每次截图都报 `HWComposer: captureScreen failed for display 0: Unsupported (8)`，
#   然后返回上一张旧图。实测连小米电视首页自己的焦点框都截不到变化，
#   所以「截出来的图一样」不等于「画面没刷新」，曾经据此误判过一轮。
#   判据用 dumpsys gfxinfo 的帧数；想确认视觉，人眼是唯一可靠的裁判。

set -u

DEV="${DEV:-192.168.1.100:5555}"
PKG="${PKG:-com.kidslock.tv}"
# 默认序列每一步都保证选中框真的会动（下标 A=0 B=1 C=2 D=3，左右只在行内走）：
#   A -RIGHT-> B -LEFT-> A -DOWN-> C -RIGHT-> D -UP-> B -LEFT-> A
# 写成「RIGHT RIGHT」会有一步卡在行边界、画面本来就不该变，容易误判成不刷新。
STEPS="${STEPS:-RIGHT LEFT DOWN RIGHT UP LEFT}"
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

gfx() { adbs shell dumpsys gfxinfo "$PKG" 2>/dev/null | tr -d '\r'; }

connect
mkdir -p "$OUT"

# 待机时什么都测不出来，先亮屏（POWER 在这台机器上有效，WAKEUP 不生效）并禁止休眠。
state=$(adbs shell dumpsys power | grep -m1 'mWakefulness=' | tr -d '\r')
echo "电源态: $state"
case "$state" in
    *Asleep*|*Dozing*) adbs shell input keyevent 26; sleep 2 ;;
esac
adbs shell svc power stayon true

# 应用必须在答题页，否则按方向键没有意义。
focus=$(adbs shell dumpsys window | grep -m1 'mCurrentFocus' | tr -d '\r')
echo "前台: $focus"
case "$focus" in
    *LockActivity*) ;;
    *) echo "!! 前台不是 $PKG 的 LockActivity，先让它回到答题页再测" >&2; exit 2 ;;
esac

# 静止一段时间再测第一下：孩子坐着不动很久之后按的第一个键最容易丢帧。
if [ "${QUIET_SECONDS:-0}" -gt 0 ]; then
    echo "先让画面静止 ${QUIET_SECONDS}s…"
    sleep "$QUIET_SECONDS"
fi

adbs shell dumpsys gfxinfo "$PKG" reset >/dev/null 2>&1

echo
echo "按键序列: $STEPS   （间隔 ${KEY_GAP_MS}ms）"
i=0
for key in $STEPS; do
    i=$((i + 1))
    adbs shell input keyevent "KEYCODE_DPAD_$key"
    sleep "0.$(printf '%03d' "$KEY_GAP_MS")"
    adbs exec-out screencap -p >"$OUT/k$i.png" 2>/dev/null
done
sleep 1

stats=$(gfx)
rendered=$(echo "$stats" | sed -n 's/^Total frames rendered: \([0-9]*\)/\1/p' | head -1)
p50=$(echo "$stats" | sed -n 's/^50th percentile: \([0-9]*\)ms/\1/p' | head -1)
p90=$(echo "$stats" | sed -n 's/^90th percentile: \([0-9]*\)ms/\1/p' | head -1)
rendered="${rendered:-0}"

echo
echo "期望帧数: $i（一次按键一帧）    实际: $rendered"
echo "--- gfxinfo ---"
echo "$stats" | grep -E 'Total frames rendered|Janky frames|50th percentile|90th percentile' | head -4

echo
if [ "$rendered" -gt $((i * 2)) ]; then
    echo "!! 帧数远超按键数（$rendered > $((i * 2))）：一次按键在画好几帧，"
    echo "   多半是选中态又加了补间动画。目标是「一次按键一帧」。"
elif [ "$rendered" -lt "$i" ]; then
    echo "!! 帧数少于按键数（$rendered < $i）：有按键没触发重绘，"
    echo "   看 logcat -s KidsLockKey 确认选中下标是否真的变了。"
else
    echo "OK：$i 次按键画出 $rendered 帧，一次按键一帧（50th ${p50:-?}ms / 90th ${p90:-?}ms）。"
fi
if [ -n "${p90:-}" ] && [ "$p90" -gt 50 ]; then
    echo "!! 90 分位 ${p90}ms 偏高（目标 ≤ 50ms，这台机器基线约 42ms）。"
fi

echo
echo "基线：去补间动画的版本「一次按键 1 帧、50th 38~42ms、90th 42~46ms」；"
echo "      带 120ms 补间动画的旧版本「一次按键 4 帧、50th 53ms、90th 77ms」。"
echo "截图在 $OUT/k*.png —— 这台机器的 screencap 会返回旧帧，只能当参考。"
