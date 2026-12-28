# 故障排查 / Troubleshooting

| 现象 | 如何检查 |
| --- | --- |
| 找不到显示器 | 打开显示器 DDC/CI，检查直连视频线和显卡驱动，再点重新检测。Mac 需 Apple 芯片及 m1ddc。Linux 需 ddcutil、总线权限及 /sys/class/drm 中可读的 EDID、ddc 链接。 |
| 能读不能切 | 读和写可能有不同限制。先确认代码，检查显示器自动选源。切换前最多读三次，连续失败时不写入。Windows 原生接口、Mac 服务、Linux 总线任一不可用都会影响结果。 |
| 能切走不能回来 | 用显示器实体菜单恢复。检查控制端是否仍在运行和清醒，画面离开后是否仍能枚举显示器和读写 VCP 0x60。若非当前接口被屏蔽，本硬件无法实现单端往返。 |
| 画面黑或 Mac 没亮 | 显示器输入和电脑出画分别确认。尝试轻按 Shift、检查线材或手动唤醒。无法通过一次鼠标无响应判断整机是否睡眠。 |
| 自动学习无候选 | 从控制端开始，按一次等至少 3 秒再按回。确认设备真的会消失。换口后按下方说明核对绑定。枚举异常或采样中断后重建基线。 |
| 检测出多个设备 | 保持其他设备不动，重学或手选。学习只说明设备曾消失又回来，不能判定哪一个一定是键鼠。选择错误可能导致意外切换。 |
| 找不到托盘图标 | Windows 展开通知区域，Mac 查看菜单栏 ⇄。Linux 需要 StatusNotifierItem 托盘宿主。程序运行时可再次启动，或用 --settings 打开设置。 |
| 控制面板关闭或打不开 | 再次启动本程序。确认默认浏览器可用，本机端口 48367 或演示 48368 没被占用。Linux 需要 xdg-open。可从终端使用 --no-open 并在本机打开打印的私密链接。 |
| 登录后没反应 | 检查可执行文件是否移动、登录项是否被系统阻止。取消勾选再启用。本机恢复登录或从休眠恢复时需再次触发稳定的 USB 变化。 |

## English checks

- **No monitor** — check DDC/CI, the direct video path and driver. Rescan. Verify the controller helper and OS access in the compatibility table.
- **Reads but cannot switch** — confirm the code and check automatic input selection on the display. If all three initial reads fail, no write is issued. A successful read alone does not demonstrate write permission.
- **Cannot return** — use the monitor menu. Verify that the controlling host is awake, the display remains discoverable and VCP 0x60 stays readable and writable on the inactive port. Without this, single-host round trips cannot work.
- **Black screen** — check the actual video signal separately. Try Shift or manually wake the target. A mouse failing to wake the picture cannot diagnose system sleep.
- **No match or too many** — start here, switch away for at least three seconds and return. Keep unrelated devices still. See the port change instructions below. Candidates show absence and return only. Confirm the right device to avoid unexpected switches.
- **Missing icon** — check Windows overflow, the Mac ⇄ status item or Linux AppIndicator support. Use `--settings` for direct access.
- **Missing panel** — relaunch, check browser availability, xdg-open on Linux, and local port conflicts. A terminal build can print a private link with `--no-open`. Check login entries after moving the app and toggle the setting off and on again.

## 换了电脑的 USB 口，键鼠能切、画面不动

旧版 v0.1.0 只按原设备位置的哈希匹配。使用该版本时，先把 USB 和画面切回控制端，在「配置」中重选接收器或重新学习，再保存。只要显示器与视频线没变，就无需改动输入源。

- v0.1.1 在同型号中优先认唯一的设备序列号。换口后可沿用已学到的序列号，不会因为端口名改变而主动切屏。不要把拔线换口和正常切换混在一起。长时间拔线与按下切换器都表现为设备离开，建议换线前先暂停联动。
- 无序列号且新口仅有一个同型号候选时，托盘会提示核对 USB。确认键鼠正在控制本机，然后打开「配置」，点「确认绑定新口」。程序会再次检查设备，不改动原来的显示器、输入源或联动开关。
- 若出现无法区分的同型号设备或重复序列号，自动切换会暂停。请暂时断开其他同型号设备，再选择或学习正确的接收器并保存。只剩一个候选、重启或恢复联动都不会自动解除已记录的冲突。没有唯一标识的两台同型号设备先后插在同一口时，软件无法区分它们。
- 旧配置首次与原设备匹配时会自动补充绑定信息。Windows 还可从系统保留的旧实例记录中找回原型号。若换口前没有记录可用，程序不会猜测，需重选或学习一次。枚举失败后，下一次有效采样只建立基线。

## USB works but the monitor stops following after a port change

In v0.1.0, reselect or relearn the receiver and save. Version 0.1.1 preserves display settings and follows a unique serial within the same model. Pause before moving cables because a prolonged unplug looks like a normal switch away.

If the receiver lacks a serial, verify USB is here and use **Settings → Confirm new port** for a single suggestion. For indistinguishable devices or duplicate serials, disconnect the others, select or learn the receiver and save again. A replacement with the same model and no serial on the same port is indistinguishable. Older settings gain identity information on an exact match. Windows may also recover the model from a previously installed instance. If neither is possible, reselect or learn once. A failed enumeration never counts as an unplug.
