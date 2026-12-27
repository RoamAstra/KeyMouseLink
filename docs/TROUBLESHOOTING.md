# 故障排查 / Troubleshooting

| 现象 | 如何检查 |
| --- | --- |
| 找不到显示器 | 打开显示器 DDC/CI，检查直连视频线和显卡驱动，再点重新检测。Mac 需 Apple 芯片及 m1ddc。Linux 需 ddcutil、总线权限及 /sys/class/drm 中可读的 EDID、ddc 链接。 |
| 能读不能切 | 读和写可能有不同限制。先确认代码，检查显示器自动选源。切换前最多读三次，连续失败时不写入。Windows 原生接口、Mac 服务、Linux 总线任一不可用都会影响结果。 |
| 能切走不能回来 | 用显示器实体菜单恢复。检查控制端是否仍在运行和清醒，画面离开后是否仍能枚举显示器和读写 VCP 0x60。若非当前接口被屏蔽，本硬件无法实现单端往返。 |
| 画面黑或 Mac 没亮 | 显示器输入和电脑出画分别确认。尝试轻按 Shift、检查线材或手动唤醒。无法通过一次鼠标无响应判断整机是否睡眠。 |
| 自动学习无候选 | 从控制端开始，按一次等至少 3 秒再按回。确认设备真的会消失。换了 USB 口、接收器、显示器或总线，请重新选择。枚举异常或采样中断后重建基线。 |
| 检测出多个设备 | 保持其他设备不动，重学或手选。学习只说明设备曾消失又回来，不能判定哪一个一定是键鼠。选择错误可能导致意外切换。 |
| 找不到托盘图标 | Windows 展开通知区域，Mac 查看菜单栏 ⇄。Linux 需要 StatusNotifierItem 托盘宿主。程序运行时可再次启动，或用 --settings 打开设置。 |
| 控制面板关闭或打不开 | 再次启动本程序。确认默认浏览器可用，本机端口 48367 或演示 48368 没被占用。Linux 需要 xdg-open。可从终端使用 --no-open 并在本机打开打印的私密链接。 |
| 登录后没反应 | 检查可执行文件是否移动、登录项是否被系统阻止。取消勾选再启用。本机恢复登录或从休眠恢复时需再次触发稳定的 USB 变化。 |

## English checks

- **No monitor** — check DDC/CI, the direct video path and driver. Rescan. Verify the controller helper and OS access in the compatibility table.
- **Reads but cannot switch** — confirm the code and check automatic input selection on the display. If all three initial reads fail, no write is issued. A successful read alone does not demonstrate write permission.
- **Cannot return** — use the monitor menu. Verify that the controlling host is awake, the display remains discoverable and VCP 0x60 stays readable and writable on the inactive port. Without this, single-host round trips cannot work.
- **Black screen** — check the actual video signal separately. Try Shift or manually wake the target. A mouse failing to wake the picture cannot diagnose system sleep.
- **No match or too many** — start here, switch away for at least three seconds and return. Keep unrelated devices still. Relearn after port changes. Candidates show absence and return only. Confirm the right device to avoid unexpected switches.
- **Missing icon** — check Windows overflow, the Mac ⇄ status item or Linux AppIndicator support. Use `--settings` for direct access.
- **Missing panel** — relaunch, check browser availability, xdg-open on Linux, and local port conflicts. A terminal build can print a private link with `--no-open`. Check login entries after moving the app and toggle the setting off and on again.
