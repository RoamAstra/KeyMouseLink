# 兼容性矩阵 / Compatibility

| 控制端 / Controller | USB | DDC/CI | 能力 / Limits | 验证情况 / Evidence |
| --- | --- | --- | --- | --- |
| Windows x64 | CFGMGR32 present USB IDs | DXVA2 | 0x60 + capabilities，单物理屏映射 / one physical panel per handle | Cross-built, parser tests |
| macOS Apple silicon | ioreg IOUSB | m1ddc | 0x60，手填可选源。优先唯一 EDID 序列，缺少时尝试系统 UUID / manual codes, unique serial preferred, UUID fallback | Cross-built, parser tests |
| Linux x64 | sysfs | ddcutil | 0x60 + capabilities，需要 DRM ddc 链接与 EDID / requires DRM ddc link and EDID | Built and ran demo, sysfs fixtures, browser and race tests |
| Linux arm64 | sysfs | ddcutil | 同 Linux x64 / same constraints | Cross-built |
| Intel Mac | — | m1ddc 不支持 / unsupported | 可作另一台主机 / can be the other host | No controller build |

**本版三端均未进行实机 USB 和 DDC 往返验收。** 没有系统版本全覆盖测试。控制端之外的电脑无需安装任何组件。扩展坞、转接头、显卡驱动、显示器深度睡眠、自动选源及热插拔策略均可能影响结果。Mac 的 UUID 回退依赖系统仍列出显示器。Linux 总线换号或 EDID 消失、Windows 显示器在系统中离线时会拒绝寻址。

No real two-way hardware acceptance has been performed on this release. Docks, adapters, drivers, sleep, source auto-selection and hotplug behavior matter. A Mac UUID requires continued visibility. Missing EDID or bus changes on Linux and vanished monitors on Windows can prevent control. Recheck after reconnecting.

## 记录一次实测 / Record a run

按[双向自检说明](SELFTEST.md)操作，逐方向记录写入前接口、发送结果、回读输入和实际桌面。注明是否手动选源、是否按过 Shift。选择「不确定」优于猜测。请删除原始设备路径和序列号。

Follow the [test guide](SELFTEST.md). Record the initial input, command outcome, readback and visible desktop separately in each direction. Note manual recovery and any wake attempt. Redact device paths and serial numbers.
