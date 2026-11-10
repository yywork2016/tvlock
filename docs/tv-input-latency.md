# 遥控器方向键手感：实测与修复（TV 0.3.5）

> 现象（家长反馈）：按遥控器上下左右时，答题页的橙色选中框**切换不灵敏**，有时**延后刷新**（慢半拍），偶尔**完全不刷新**（按了画面不动）。

## 一、先说结论

| 症状 | 根因 | 改法 |
| --- | --- | --- |
| 不灵敏 | 只在 `ACTION_UP` 移动选中框。按住不放时系统只连发 `ACTION_DOWN`（`repeatCount` 递增），抬起前画面完全不动；`ACTION_UP` 只要丢一次（窗口切换、系统面板、遥控器抖动），整次按键白按 | 改在 `ACTION_DOWN` 立即响应，长按连发按 90ms 限速 |
| 慢半拍 | 选项卡片的选中态用了三处 `animate*AsState(120ms)`（填充色、描边色、描边宽度），一次按键连出 **4 帧**，每帧在这台电视上 45~80ms，画面要 200ms 以上才落定 | 去掉补间，选中态直接切值 —— 一次按键 **1 帧** |
| 整页重画 | `QuizScreen` 顶部直接读 `selectedState.value`，任意一次方向键都让整页（含 32sp 题干、页头、页脚）重新组合与布局 | 只在 `OptionCard` 内部读，重组范围收敛到 4 张卡片 |

修完实机验收（0.3.5 / versionCode 17）：**一次按键恰好一帧、40ms，家长确认「跟手，一按就动」**。

## 二、⚠️ 别用截图判断「刷没刷新」

这台小米电视的 `screencap` 会**返回旧帧**，日志里每次都刷
`HWComposer: captureScreen failed for display 0: Unsupported (8)`。

它骗过我整整一轮：按键后连拍 6 张，md5 完全一样，看着像「画面纹丝不动」；
gfxinfo 又显示「6 次按键 6 帧」，两个证据互相打架。

真相反过来了 —— 实测**连小米电视首页自己的方向键焦点框都截不到变化**
（按两次右键，三张截图 md5 一致）。所以「截出来的图一样」**不等于**「画面没刷新」。
最后判定的办法是问人：家长在电视前按几下，回「跟手，一按就动」。

结论：**判据只用 gfxinfo 帧数；视觉一律靠人眼。**

## 三、怎么量

```bash
# 1) 按键事件本身的延迟（input -> Activity.dispatchKeyEvent）
adb logcat -s KidsLockKey        # 打 code/action/repeat/lag=xxms
# 2) 按键画了几帧、每帧多久 —— 这是唯一可信的量化指标
adb shell dumpsys gfxinfo com.kidslock.tv reset
# ...按几次方向键...
adb shell dumpsys gfxinfo com.kidslock.tv
#    看 Total frames rendered 是否等于按键次数；50th/90th 看单帧成本
```

一条命令跑完用 `tools/tv-keyprobe.sh`（判据是帧数，截图只顺带存一份当参考）：

```bash
DEV=192.168.1.100:5555 ./tools/tv-keyprobe.sh
QUIET_SECONDS=45 DEV=192.168.1.100:5555 ./tools/tv-keyprobe.sh  # 先静止 45 秒再测第一下
```

## 四、数据

```
动画版  6 次切换 → Total frames 23   50th 53ms   90th 77ms
去动画  6 次切换 → Total frames  6   50th 38~42ms  90th 42~46ms
静止 45 秒后第 1 次按键 → 1 帧 40ms（没有补帧、没有排队）
```

单帧分解（去动画后，一次按键）：

```
重组 16.2ms / 布局+绘制 0.6ms / 排队 5.3ms / GPU 2.6ms ≈ 39.6ms（屏 60Hz，一帧预算 16.7ms）
```

组合日志证明重组范围收敛到位：一次方向键只重跑 4 张卡片、耗时 8~10ms
（`compose i=0 sel=false` / `i=2 sel=true`），题干和页头页脚不动。

按键到 `dispatchKeyEvent` 的延迟 `lag=2~12ms`，空闲 20 秒 0 掉帧 —— **输入链路和主线程本身没问题**，问题全在「一次按键要画几帧」。

`LockOverlayService.pollForegroundApp()` 在主线程查 UsageStats，实测 9~13ms，已按 >8ms 记 `usage_poll_slow` 审计，不是主因。

## 五、踩过的坑（别再改回去）

1. **不要在按键里手动 `invalidate()`**。曾经为了「防丢帧」在 `ACTION_DOWN` 里补一刀
   `window.decorView.invalidate()`：按键发生在组合之前，这一刀先把当前帧占了（画的是旧内容），
   8~10ms 后 Compose 重组完成、视图真正变脏时，`ViewRootImpl` 已在这个 traversal 里，
   新的 invalidate 被合并 —— 下一帧永远不来。实测加了和没加**帧数完全一样**（都是 6 帧），
   但概念上它在抢帧，所以删掉，只让 Compose 自己标脏。
2. **不要用 `postDelayed(50)` 补帧**：那等于把画面推迟 50ms 才更新，正好是要修的「慢半拍」。
3. **只标 `ComposeView` 时** `dumpsys gfxinfo` 里 `Total frames rendered: 0`，画面不动（要标就标 `decorView`）。
4. **待机后什么都测不了**：电视会自行 `mWakefulness=Asleep`，此后截图全黑或旧帧。测试前必须
   `svc power stayon true` + 亮屏（POWER 键，`KEYCODE_WAKEUP` 在这台机器上无效）。
5. **「按了没反应」经常是边界**：选中已在最右（D）时按 RIGHT 本来就不该动。判断前先确认下标能走。
6. **把选中态读取挪到 `drawBehind`（不重组、只重绘）**：当时帧时间降到 22ms，但截图显示状态到 D
   画面还是 A，据此判过「不上屏」。**这个结论建立在不可信的截图上，存疑**；现在不需要这个方案，
   未再验证。

## 六、复测标准

- `Total frames rendered` **等于**按键次数（一次按键一帧）
- 90 分位 ≤ 50ms（这台机器基线约 42ms）
- 静止 45 秒后的第一次按键同样是一帧
- 人眼确认：按一下选中框立刻跳

## 七、测试环境上的两个坑

- **`locked=false` 会把应用"藏起来"**：应用若处于观看期（`locked=false` + 剩余时长 > 0），
  启动后会立刻 `moveTaskToBack` 退到后台，接着被小米的
  `MitvWindowManager: com.kidslock.tv has system window, so kill it` 杀掉，
  表现为「`am start` 报 ok，但 2 秒后前台又变回电视首页、进程也没了」。
  测试前把 `locked` 改回 `true`、`remaining_seconds` 改回 0（`run-as` 改 prefs，先停 guard/wake）。
- 电视重启后「网络调试（ADB）」不会自动恢复，5555 不监听，需要人到电视上重新打开。

## 八、观看期「按一次跳两格」（0.3.8）

现象：答对解锁、回到小米首页/影视列表后，遥控器上下左右按一次焦点跳两格。

### 先排除掉的部分

- 当时 `com.kidslock.tv` 在后台，`dumpsys window windows` 里没有任何 kidslock 窗口，
  `dumpsys input` 的焦点也不在它上面——应用没在收键。
- 用 `input keyevent 22`（RIGHT）连发三次，再用 `uiautomator dump` 读 `focused="true"` 节点：
  `[274,291][649,942]` → `[661,291][1051,942]` → `[1063,291][1453,942]`，
  步长 387/402px，**一次注入只移动一格**。说明 tvhome 自身对单个事件的焦点移动是正常的，
  「跳两格」只能是**一次按压产生了两个按键事件**。

### 找到的干扰源

观看期我们的无障碍服务仍然带着 `flagRequestFilterKeyEvents`：

```xml
android:accessibilityFlags="flagDefault|flagRequestFilterKeyEvents"
```

这个 flag 让系统**每派发一个按键都先跨进程问一遍本服务**。本服务跟主应用一起在后台，
小米会周期性冻结进程，这一步就可能把按键拖慢甚至触发超时重投；用户这边看到的是
「按了没反应」，手再补一下——落到电视界面上就是焦点跳两格。

### 修法

按相位动态增删这个 flag（`AccessibilityService.setServiceInfo`，XML 里已声明
`canRequestFilterKeyEvents`，不需要重新绑定服务）：

- `LockPhase.enforcesLock` 为 true（锁屏页）：**加上**过滤，才有能力吞返回键、感知 HOME；
- 观看期 / 静默期：**去掉**过滤，把关卡还给系统自己，输入链路完全不经过本应用。

代码：`LockAccessibilityService.setKeyFilterEnabled()` + `LockOverlayService.syncSurfaces()`
里的相位分支；`onServiceConnected` 也会按当前相位纠一次（系统重绑后 flags 会回到 XML 默认值）。

### 实机验证（2026-11-10，服务端时段临时改成 08:18–08:20，测完恢复 17:00–20:00）

| 时刻 | 现象 | 日志 |
|---|---|---|
| 08:18 | 答题页弹起 | `KidsLockSchedule: schedule start alarm fired`、`Displayed LockActivity`、`KidsLockA11y: 开启按键过滤` |
| 08:19 | 方向键正常、返回键被吞（前台仍是 LockActivity） | `KidsLockKey: code=20/22 action=0/1 lag=3–13ms` |
| 08:20 | 退回 tvhome | `KidsLockA11y: 关闭按键过滤` |

### 如果还复现

电视上已挂着底层按键记录（`getevent -lt /dev/input/event3 > /data/local/tmp/keys.txt`）：

```bash
adb shell wc -l /data/local/tmp/keys.txt
adb shell tail -20 /data/local/tmp/keys.txt
```

- 一次按压只有一组 `KEY_DPAD_* value 1/0` → 事件层没问题，是系统按键重复（按住超过 500ms
  就会重复，50ms 一次），轻按即可；
- 一次按压出现两组 `value 1`（`value 2` 是自动重复）→ 遥控器/蓝牙双发，换电池或重新配对。
