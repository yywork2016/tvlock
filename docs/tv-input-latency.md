# 遥控器方向键手感：实测与修复（TV 0.3.5）

> 现象（家长反馈）：按遥控器上下左右时，答题页的橙色选中框**切换不灵敏**，有时**延后刷新**（慢半拍），偶尔**完全不刷新**（按了画面不动）。

## 一、先说结论

| 症状 | 根因 | 改法 |
| --- | --- | --- |
| 不灵敏 | 只在 `ACTION_UP` 移动选中框。按住不放时系统只连发 `ACTION_DOWN`（`repeatCount` 递增），抬起前画面完全不动；`ACTION_UP` 只要丢一次（窗口切换、系统面板、遥控器抖动），整次按键白按 | 改在 `ACTION_DOWN` 立即响应，长按连发按 90ms 限速 |
| 慢半拍 | 选项卡片的选中态用了三处 `animate*AsState(120ms)`（填充色、描边色、描边宽度），一次按键连出 **4 帧**，每帧在这台电视上 45~80ms，画面要 200ms 以上才落定 | 去掉补间，选中态直接切值 —— 一次按键 **1 帧** |
| 整页重画 | `QuizScreen` 顶部直接读 `selectedState.value`，任意一次方向键都让整页（含 32sp 题干、页头、页脚）重新组合与布局 | 只在 `OptionCard` 内部读，重组范围收敛到 4 张卡片 |

## 二、实测方法

三条独立的量化手段，缺一条都容易被误判：

```bash
# 1) 按键事件本身的延迟（input -> Activity.dispatchKeyEvent）
adb logcat -s KidsLockKey        # 打 code/action/repeat/lag=xxms
# 2) 每一帧的成本（重组、布局、绘制、GPU 各占多少）
adb shell dumpsys gfxinfo com.kidslock.tv reset
# ...按几次方向键...
adb shell dumpsys gfxinfo com.kidslock.tv
# 3) 画面到底变了没有（不要相信「看起来没变」）
adb exec-out screencap -p > k1.png   # 按一次截一张，比 md5
```

`tools/tv-keyprobe.sh` 把上面三步串成一条命令，跑完直接给「画面变化次数 / 帧数 / 分位数」。

## 三、数据

```
动画版  6 次切换 → Total frames 23   50th 53ms   90th 77ms
去动画  6 次切换 → Total frames  6   50th 38~42ms  90th 44~46ms
```

单帧分解（去动画后，一次按键）：

```
重组 16.2ms / 布局+绘制 0.6ms / 排队 5.3ms / GPU 2.6ms ≈ 39.6ms（屏 60Hz，一帧预算 16.7ms）
```

按键到 `dispatchKeyEvent` 的延迟 `lag=2~12ms`，空闲 20 秒 0 掉帧 —— **输入链路和主线程本身没问题**，问题全在「一次按键要画几帧」。

`LockOverlayService.pollForegroundApp()` 在主线程查 UsageStats，实测 10ms（只记录到一次 `usage_poll_slow 10ms`），已加审计日志监控，不是主因。

## 四、踩过的坑（别再改回去）

1. **只 `composeView.invalidate()` 完全不安排 traversal**：`dumpsys gfxinfo` 里 `Total frames rendered: 0`，截图纹丝不动。要标就得标 `window.decorView`。
2. **不能用 `postDelayed(50)` 补第二帧**：看着更保险，实际等于把画面推迟 50ms 才更新 —— 正好是要修的「慢半拍」。同一 vsync 内的重复 `invalidate` 本来就会被 `ViewRootImpl` 合并，补帧只会制造延迟。
3. **把选中态读取挪进 `drawBehind`（只重跑绘制、不重组）**：帧时间确实降到 22ms，但这台电视上那种帧只画进 RenderNode、不上屏（状态已到 D，截图还是 A）。必须走组合阶段，让 Compose 自己标脏。
4. **待机后截图不可信**：电视会自行 `mWakefulness=Asleep`，之后 `screencap` 返回旧帧甚至黑图，`HWComposer: captureScreen failed for display 0: Unsupported (8)` 反复刷。测试前必须 `svc power stayon true` + 亮屏（POWER 键，`KEYCODE_WAKEUP` 在这台机器上无效），并且用 md5 校验截图新鲜度。
5. **「按了没反应」经常是边界**：选中已在最右（D）时按 RIGHT 本来就不该动。判断前先确认下标能走。

## 五、复测

```bash
DEV=192.168.1.100:5555 ./tools/tv-keyprobe.sh
# 自定义序列
STEPS="RIGHT RIGHT LEFT DOWN UP" ./tools/tv-keyprobe.sh
```

通过标准：每次按键 `画面已变`，`Total frames rendered` ≈ 按键次数（一次按键一帧），90th 分位 ≤ 50ms。

## 六、遗留

- 电视重启后「网络调试（ADB）」不会自动恢复，5555 不监听，需要人到电视上重新打开。0.3.5 的最终形态（`decorView` 单次标脏）编译通过但**未再上机复测**，下次上机先跑一遍 `tv-keyprobe.sh` 确认。
- 小米电视的重组基线就是 16ms（同屏下 32sp 题干文本 + 4 张卡片），做不到 60fps 满帧；要再快只能减少可见变化范围，收益有限，暂不做。
