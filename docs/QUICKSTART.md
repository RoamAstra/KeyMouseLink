# 快速上手 / Quick start

## 接线 / Wiring

```text
A ── video ──▶ monitor ◀── video ── B
A ◀── USB ── [ USB switch ] ── USB ──▶ B
                    ▲
              keyboard + mouse
```

A 或 B 任一台可当控制端。USB 切换器要让接收器真的从一台消失，再到另一台枚举。一直模拟键鼠在线的设备可能没有可学习的变化。显示器应允许非当前输入的 DDC/CI。测试前先找到显示器实体选源菜单。

Use either A or B as the controller. The switch needs to disconnect and reconnect a detectable USB device. Switches emulating always-connected peripherals may produce no usable event. Find the physical input menu first.

## 只在控制端安装 / Controller only

| 平台 / Platform | 启动 / Launch | 准备 / Prerequisite |
| --- | --- | --- |
| Windows x64 | KeyMouseLink.exe | 无辅助工具 / No helper |
| Apple silicon | KeyMouseLink.app | Homebrew · `brew install m1ddc`，按 1.3.4 接口开发 / targets 1.3.4 |
| Linux x64, arm64 | `./Start.sh`（后台 / detached）或 `./KeyMouseLink`（前台 / foreground） | Debian/Ubuntu · `sudo apt install ddcutil`，其他发行版使用对应软件包 / use your distro's package |

预编译包未做开发者签名或公证。若系统拦截，先核对来源和校验值，或从源码自行构建，不需要关闭系统安全机制。程序本身使用普通用户权限运行。Linux 的 I²C 授权按发行版的 ddcutil/udev 文档配置，勿将总线开放给所有用户。Mac 可执行 `m1ddc display list all`，Linux 可执行 `ddcutil detect --brief` 仅做检测。不要公开原始输出。

No developer signature or notarization is supplied. Verify provenance and hashes or build from source if blocked. Keep OS security protections enabled. Run as a normal user. Follow distro ddcutil/udev guidance for I²C permissions. Never grant everyone bus access. Use the commands above for read-only detection and keep raw output private.

## 首次启动与日常使用 / Launch and everyday use

首次打开主程序时，浏览器只显示三步设置向导。选好视频接口，点「下一步」，学习或手选 USB，再点「下一步」。确认只有一个控制端才勾选「启用自动联动」。选择「仅保存」会保持暂停。保存后即可关闭标签页，程序在后台运行。启用联动时无需每天打开设置。

The first launch shows a local wizard. Choose two inputs, learn or pick a USB device, then review. Enable only one controller. **Save only** leaves it paused. Close the browser tab when done. Normal launches with a saved configuration do not open a browser.

| 入口 / Entry | 操作 / Actions |
| --- | --- |
| Windows 通知区域，macOS 菜单栏 ⇄，Linux 桌面托盘 | 查看状态、暂停或恢复、手动切到任一接口、切换登录自启、退出 / status, pause, resume, switch either way, start at login and quit |
| 配置 / Settings | 按需打开本地设置工具，重新学习或反转接口 / open local settings to relearn or swap inputs |
| 双向自检 / Test both ways | 打开恢复指引，需主动确认才开始 / open the recovery guide, then explicitly start |

在 Windows 可检查折叠的托盘图标。Linux 需桌面提供 StatusNotifierItem 或 AppIndicator 支持，GNOME 可能需要对应扩展。若桌面不显示图标，程序仍能联动。再次启动正在运行的程序，或用 `--settings` 打开设置页。Mac 可用 Open Panel.command。登录项指向当前文件路径，请先将程序放在稳定目录。

Windows may place the icon in the overflow area. Linux needs a desktop StatusNotifierItem or AppIndicator host. Some GNOME environments require an extension. Switching works without a visible icon. Launch the running app again, use `--settings` or use Open Panel.command on Mac.

## 配置与验收 / Setup and checks

「显示技术细节」会显示设备标识片段和接口代码。Mac 上的 m1ddc 无法列出可选接口，请对照显示器菜单手选。 / Technical details shows shortened identifiers and codes. On Mac, match inputs to the monitor menu manually because m1ddc cannot list them.

1. 把键鼠切到控制端，显示器也手动切到本机。启动程序，点击「重新检测」。画面上的输入值来自最近一次读取，外部手动切换后需要刷新。 / Start with USB and video here. Rescan after changing the input outside the app. The panel shows the last reading.
2. 选择本机和另一台接口。下拉列表中 ✓ 表示能力串列出该代码，其他是常见参考值。支持双 HDMI 或双 DP。常见的 HDMI 1、HDMI 2 为 0x11、0x12，DP 1、DP 2 为 0x0F、0x10。代码因显示器而异，USB-C 视频可能报告 DP。选择「自定义代码」可填 1–255。 / Pick two distinct inputs, including HDMI 1 and HDMI 2 or DP 1 and DP 2. A check mark indicates a reported code. Other options are suggestions. USB-C may appear as DP. Custom code accepts 1–255.
3. 点击「自动学习」，按 USB 实体按钮切走，至少等 3 秒，再按回，不要同时拔插其他设备。60 秒内完成往返。多个候选中选一个稳定的接收器，也可直接手选。若用独立键盘和鼠标，任选随按钮一起切换的一个。 / Learn by toggling away for at least 3 seconds and returning within 60 seconds. Leave other devices alone. Choose one stable receiver from the matches or select it manually.
4. 保存后可做[双向自检](SELFTEST.md)。按一次，等约 12 秒再按回。若不回切，用实体菜单恢复，检查[故障排查](TROUBLESHOOTING.md)。自检后手动恢复联动。 / Save and optionally [test both ways](SELFTEST.md). Toggle away, wait about 12 seconds and return. Recover using the monitor menu if needed. Resume manually after testing.
5. 「暂停」和「恢复」保存联动开关。暂停时仍可手动选源。手动切走前确保能用实体菜单恢复。学习期间不允许手动写入。 / Pause and Resume persist the automatic setting. Manual commands remain available while paused. Keep a physical fallback. Learning disables input commands.
6. 将解压目录放在稳定位置再勾选「登录时启动」。该项即时生效，登录后静默运行。关闭网页不会退出。再次启动打开面板，Mac 可用同目录的 Open Panel.command。 / Keep the extracted folder in a stable location. Start at login changes the entry immediately and runs silently on subsequent logins. Relaunch to reopen the panel, using Open Panel.command on Mac if necessary. Closing the tab leaves the controller running.
