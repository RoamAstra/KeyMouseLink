# KeyMouseLink · 键鼠联屏

用一个便宜的 USB 切换器实现 KVM 联动效果，一键切换键鼠和显示器输入源。视频直连显示器，无需经过 KVM 转接。单端安装，无需联网，支持 Windows、macOS 和 Linux。

**发布进度**　v0.1.0-beta.4 的完整源码和各平台程序包尚未发布。各平台的 USB 切换与显示器输入源联动仍需实机验证。

## 工作原理

两台电脑分别连接显示器的两个输入口，例如 HDMI 1 和 HDMI 2。键盘和鼠标接到 USB 切换器。按下切换器按钮时，运行 KeyMouseLink 的电脑检测 USB 设备接入或移除，通过 DDC/CI 请求显示器切换输入源。

控制端需要保持开机并处于唤醒状态。显示器需要支持 DDC/CI，并且在显示另一台电脑的画面时仍能接收控制端的切换指令。

## English

Get KVM-style switching with an inexpensive USB switch. One press switches your keyboard, mouse and monitor input together. Both computers send video directly to the monitor without routing it through a KVM. Install on just one computer. Works offline on Windows, macOS and Linux.

The full source and prebuilt packages for v0.1.0-beta.4 are pending publication. Physical USB and monitor switching still needs testing on each platform. The controller must stay awake, and the monitor must accept DDC/CI input changes from the controller even while displaying the other computer.

[MIT License](LICENSE)
