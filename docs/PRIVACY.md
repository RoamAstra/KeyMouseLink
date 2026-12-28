# 隐私、运行位置与移除 / Privacy and removal

只读取 USB 设备枚举信息、显示器标识和 DDC/CI 输入信息。没有按键钩子、鼠标轨迹采集、屏幕采集、遥测、账号或联网配对。程序不调整系统电源策略。界面资源全部内嵌。

The program inspects USB presence, monitor identity and DDC input state. It does not capture keystrokes, pointer events or screen contents, change power policy, collect telemetry or require an account. UI assets are local.

| OS | 用户配置根目录 / User config root | 可选登录项 / Optional login entry |
| --- | --- | --- |
| Windows | %AppData% | HKCU\Software\Microsoft\Windows\CurrentVersion\Run → KeyMouseLinkCommunity |
| macOS | ~/Library/Application Support | ~/Library/LaunchAgents/org.keymouselink.community.plist |
| Linux | $XDG_CONFIG_HOME，默认 ~/.config | autostart/org.keymouselink.community.desktop under that root |

- 配置根目录下的 `org.keymouselink.community/config.json` 保存截断的设备及显示器标识哈希、接口数字与联动开关。哈希可关联同一设备，不视为匿名数据。枚举期间系统工具可能返回序列号、设备路径和其他属性。Mac 调用 m1ddc 时可能在进程参数中出现显示器序列号。设备名会在本机面板中展示。
- 服务只绑定 127.0.0.1，真实和演示分别占用 48367 与 48368，并用端口限制本机重复启动。随机令牌写入同目录 session 或 session-demo 文件，正常退出移除。浏览器首次从地址片段取得令牌，保存在标签页会话中，语言存于本机浏览器。崩溃后可能残留会话文件，下次启动替换。不要分享启动 URL、命令行、配置或原始诊断输出。
- 退出前关闭「登录时启动」，点击退出。移除解压目录与独立配置目录，按需清除两个本机站点的数据。若已移动程序，请核对上表中本版专属登录项。只在不再被其他软件需要时单独卸载辅助工具。

The app stores hashed IDs, source codes and the enabled flag in the app-specific directory above. Hashes are linkable. Device labels appear locally. Tool output may include identifiers and the Mac helper may receive a serial number on its command line. Treat these as private.

The local panel binds only to loopback, using port 48367 for real control and 48368 for simulation. A random per-run token is stored in a session file and browser session storage. The launch URL contains the token in its fragment. Never share it. Language preference is browser-local. Normal quit removes the session file. Disable Start at login before quitting, then remove the extracted folder, dedicated configuration directory and optionally the local site data. Only remove separate helpers if unused elsewhere.

自检报告中的桌面可见性由用户填写。程序不截屏，结果只保留在本地进程内，暂停状态随配置保存。 / Desktop observations are entered by the user. No screenshot is taken. The report remains in process memory. Only the paused setting is persisted with the configuration.

真实模式会把语言偏好（zh 或 en）存入同目录的 language 文件，供托盘和设置工具共用。浏览器关闭后，设置服务仍只在本机回环地址监听。Linux 托盘通过当前桌面会话的 D-Bus 展示菜单和接收菜单操作。

Real mode stores zh or en in the language file next to configuration. The loopback service remains available after closing the tab. Linux exports its tray menu and receives menu actions on the local desktop session bus.

v0.1.1 换口识别会保存型号和可用序列号的截断哈希及需要重新确认的状态，不写入原始 USB 路径和序列号。Windows 迁移旧配置时可读取已安装但不在线的 USB 实例列表，仅用与原哈希完全相符的父设备补充绑定信息。历史实例不参与在线判断。

Version 0.1.1 stores truncated hashes of the USB model and usable serial, plus any pending confirmation flag. Windows can check installed USB instances during migration, including disconnected ones. Only an exact parent ID hash match supplies metadata. Presence is determined from currently connected devices only.
