# 测试进度 / Test status

**KeyMouseLink Community v0.1.1**

首次启动使用三步向导，保存有效配置后静默运行。托盘或菜单栏可暂停联动、切换输入、打开设置或启动[双向自检](SELFTEST.md)。从源码运行 `go run . --demo --wizard` 可模拟首次设置，无需连接硬件。

## 已验证

- Linux x64 使用模拟设备和浏览器测试中英文设置、双 HDMI、USB 学习、手动切换、自动联动、接口反转和双向自检。
- 在独立的 Linux D-Bus 会话中测试托盘菜单操作，在临时目录中测试登录项。图标显示需要另行确认。
- 模拟测试覆盖 Windows、macOS 和 Linux 的 USB 设备信息解析、跨口识别、无序列号时确认新口、同型号冲突和旧配置迁移。
- Go 测试覆盖采样异常、限次重试、回跳、取消、配置保存及本机访问控制。复现步骤见[构建说明](BUILD.md)。

## 待验证

Windows x64、Apple 芯片 Mac 和 Linux arm64 仅完成交叉编译。各平台仍需实测托盘、登录启动、USB 设备和显示器的往返切换。尤其要确认显示器在另一台电脑出画时仍接受控制端的读写请求。见[兼容性](COMPATIBILITY.md)和[测试清单](RELEASE.md)。

The wizard, simulated switching and D-Bus menu actions were tested on Linux x64. Simulated USB tests cover port changes, duplicate devices and migration from older settings. Windows x64, Apple silicon and Linux arm64 were cross-compiled. Native icons, login behavior and physical USB and monitor switching still need verification on each platform. See the [build guide](BUILD.md) to reproduce the tests.
