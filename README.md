# KeyMouseLink · 键鼠联屏

[English](README.en.md) · [快速上手](docs/QUICKSTART.md) · [兼容性](docs/COMPATIBILITY.md) · [功能核查](docs/AUDIT.md) · [测试进度](docs/STATUS.md)

用一个便宜的 USB 切换器实现 KVM 联动效果，一键切换键鼠和显示器输入源。视频直连显示器，无需经过 KVM 转接。单端安装，无需联网，支持 Windows、macOS 和 Linux。

**[下载 v0.1.0](https://github.com/RoamAstra/KeyMouseLink/releases/tag/v0.1.0)** · Windows x64、Apple 芯片 Mac、Linux x64 和 ARM64

任选一台受支持的电脑运行程序，另一台无需安装。无需配对或登录账号。程序只观察 USB 设备的到达和移除，不采集键鼠输入内容。

**首次设置一次，日常只按实体按钮。** 初次运行会打开本机浏览器，按三步选接口、学习 USB、确认是否启用。保存后可以关闭标签页。已有有效配置时正常启动和登录启动都静默运行。无需保持浏览器开启。

- Windows 用通知区域图标，Mac 用菜单栏 ⇄，Linux 用支持 StatusNotifierItem 的桌面托盘。
- 从菜单直接暂停、恢复、切至本机或另一台、设置登录自启或退出。选择「配置」才打开设置。「双向自检」先显示说明，需要确认才会测试。
- 找不到图标时，在程序已运行的情况下再次启动即可打开设置。也可使用 `--settings`。Mac 可打开同目录的 Open Panel.command。

[查看首次设置示例](docs/setup-zh.png) · [查看按需设置页](docs/demo-zh.png)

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

## 先试演示

预编译包未经开发者签名或公证。建议先用模拟设备试用。下载源码后，在项目根目录使用 Go 1.23 或更新版本执行 `go run . --demo --wizard`，可直接体验首次设置。

如果使用对应平台的预编译包，请先完整解压。在 Windows 打开 `Demo.cmd`，在 Apple 芯片 Mac 打开 `Demo.command`，在 Linux 执行 `./Demo.sh`。点击「模拟按下 USB 按钮」，等待几秒再点一次。也可点「自动学习」，模拟切走，等 3 秒后切回，确认候选设备。演示不访问硬件，不启用登录项，不保存映射。语言偏好由浏览器保存。

要模拟从空白配置开始，使用 `--demo --wizard`。普通演示也可直接点击「双向自检」，按提示使用两次模拟按钮。自检演示不会操作真实显示器。

## 接入硬件

1. 在显示器菜单开启 DDC/CI。Windows 使用系统接口，Apple 芯片 Mac 安装 `brew install m1ddc`，Linux 安装发行版的 `ddcutil` 并检查 I²C 权限。详见[平台说明](docs/QUICKSTART.md)。
2. 只运行一个控制端。若原有程序仍在使用，请仅试演示。开源版有独立标识、配置、端口和自启项，无法协调另一台电脑或旧程序。
3. 启动主程序后，检查浏览器里的显示器、当前输入和可选源。分别选本机和另一台接口，可互换，可填十进制或带 0x 的十六进制代码。把 USB 切到控制端，学习或手选共享接收器。
4. 保存映射。可先做一次[双向自检](docs/SELFTEST.md)。找到显示器实体选源菜单后，点击「双向自检」并确认开始。按一次 USB 按钮，等约 12 秒，即使黑屏也再按一次。若未恢复，用显示器菜单选回本机。
5. 自检分别记录指令发送、输入回读和用户看到的桌面。测试结束会保持暂停。核对结果后点「恢复联动」。若跳过自检，可直接勾选「启用自动联动」并保存。从托盘菜单或设置页点「退出」可停止程序。

**往返的前提**是控制端保持开机、清醒并运行程序，而且显示器在另一台电脑出画时仍接受控制端读写 VCP 0x60。读通不等于可写。输入源切到 DP 也不能证明 Mac 已经出画。休眠时可能需要轻按 Shift 或手动唤醒。程序不更改电源设置，不能保证唤醒、窗口布局或所有硬件兼容。

## 构建与验证

安装支持本机的 Go 1.23 或更新版本。本版使用 Go 1.26.4。首次构建需下载 go.mod 中固定版本的托盘依赖。设置页随程序嵌入，运行时无需下载资源。

```sh
go test ./...
go vet ./...
go run . --demo
```

在项目根目录运行 `go build -trimpath -o KeyMouseLink .`。Windows 可用 `go build -trimpath -ldflags="-H=windowsgui" -o KeyMouseLink.exe .`。打包、命令行选项和浏览器测试见[构建说明](docs/BUILD.md)。

[隐私和卸载](docs/PRIVACY.md) · [故障排查](docs/TROUBLESHOOTING.md) · [依赖许可](THIRD_PARTY.md) · [贡献](CONTRIBUTING.md) · [公开前核对](docs/RELEASE.md) · [MIT 许可证](LICENSE)
