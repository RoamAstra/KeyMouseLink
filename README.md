# KeyMouseLink · 键鼠联屏

用一个便宜的 USB 切换器实现 KVM 联动效果，一键切换键鼠和显示器输入源。视频直连显示器，无需经过 KVM 转接。单端安装，无需联网，支持 Windows、macOS 和 Linux。

**发布进度**　首个开源版本计划为 v0.1.0。完整源码和各平台程序包尚未发布。

## 工作原理

两台电脑分别连接显示器的两个输入口，例如 HDMI 1 和 HDMI 2。键盘和鼠标接到 USB 切换器。按下切换器按钮时，运行 KeyMouseLink 的电脑检测 USB 设备接入或移除，通过 DDC/CI 请求显示器切换输入源。

控制端需要保持开机并处于唤醒状态。显示器需要支持 DDC/CI，并且在显示另一台电脑的画面时仍能接收控制端的切换指令。

## 测试范围

| 控制端 | 已完成的验证 |
| --- | --- |
| Windows x64 | 已交叉编译，尚未在 Windows 上运行本开源版 |
| macOS（Apple 芯片） | 已交叉编译，尚未在 Mac 上运行本开源版 |
| Linux x64 | 已用模拟设备验证首次设置、双 HDMI 切换和双向自检，并测试了 D-Bus 托盘菜单操作 |
| Linux ARM64 | 已交叉编译，尚未在 ARM64 设备上运行本开源版 |

以上是发布前的验证记录。开源版在各平台上能否用实体 USB 切换器带动显示器来回切换，仍需实机验证。

## English

Get KVM-style switching with an inexpensive USB switch. One press switches your keyboard, mouse and monitor input together. Both computers send video directly to the monitor without routing it through a KVM. Install on just one computer. Works offline on Windows, macOS and Linux.

The first planned release is v0.1.0. The full source and prebuilt packages are pending publication. Tests on Linux x64 covered simulated switching, setup and D-Bus menu actions. Windows x64, Apple silicon and Linux ARM64 builds were cross-compiled only. Physical USB and monitor switching still needs testing on all platforms.

The controller must stay awake, and the monitor must accept DDC/CI input changes from the controller even while displaying the other computer.

[MIT License](LICENSE)
