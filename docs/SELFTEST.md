# 双向自检 / Test both ways

## 开始之前

把两条视频线各自从电脑直连同一台显示器。键盘和鼠标接普通 USB 切换器，两条 USB 上行线分别接两台电脑。只运行一个控制端，另一台无需操作软件。显示器菜单里开启 DDC/CI，先找到可以手动选回本机的按钮。保持控制机清醒。若已在运行其他控制器，请只试演示。

1. **学习设备**。键鼠和画面先回到控制端。点「自动学习」，按一次实体按钮，等至少 3 秒，再按一次。学习时不切屏。多个候选请核对或点「重新学习」，也可以手选。勾选「显示技术细节」可看设备标识片段和输入代码。
2. **保存映射**。选本机和另一台接口，可反转，也可选两个 HDMI。不要依据操作系统猜接口。保存即可，不必先打开自动联动。
3. **主动开始**。点「双向自检」，确认恢复办法和接口，再点「暂停联动并开始」。程序会保存暂停状态。等到显示「第 1 步」再按 USB 按钮。
4. **按两次完成**。按一次切出，等约 12 秒，记住有无看到另一台桌面。USB 在对端时可轻按 Shift 尝试唤醒，原控制机收不到此时的键盘快捷键。即使屏幕没有亮，也再按一次原按钮切回。无需对端软件或网络连接。
5. **恢复画面**。若第二次按下后仍未回到本机，先确认 USB 已回到本机，再用显示器实体菜单选回本机视频接口。不要反复按按钮。自检限时 90 秒。点击「停止自检」、遇到 USB 枚举异常或控制机休眠中断时停止后续命令。已经送达显示器的指令无法撤回。
6. **核对记录**。分别填写有没有看到两个桌面，以及是否手动选过输入。看不清就选「不确定」。自检结果只保留在本次进程内。需要时先记下结果，再点「恢复联动」。不要让两个控制程序同时运行。

## 如何解读

| 证据 | 说明 |
| --- | --- |
| 写入前 | 回程写入前应当读到另一台的输入。若已经回到本机，可能是显示器自行选源，无法验证非当前接口的写入能力。 |
| 选源指令 | 「已发送」表示系统或辅助工具返回成功。若报错，命令仍有可能到达。单方向最多两次应用层写入。 |
| 输入回读 | 两次间隔读取到目标值才确认。无法可靠读取时标为未知。读不到时不猜测写入，也不因一次回读失败而重发。 |
| 看到桌面 | 由用户填写。程序不采集屏幕、按键或鼠标内容。接收器离开无法证明另一台电脑正在运行。 |

只有两个方向都从预期的另一输入发出成功指令、稳定读回目标、用户确认看到两端桌面且未手动切源时，才确认本次往返。一次成功不能保证持续兼容。演示结果只代表模拟设备。

例如控制端接 HDMI，Mac mini 接 DP。Mac 暂无信号时，显示器可能短暂显示 DP 又跳回 HDMI。程序会延迟复查，只有连续两次确认同一错误输入才允许一次重试。若重复跳回，检查对端视频输出、线材和显示器自动选源设置。程序不更改电源策略。

## English walkthrough

Connect both video cables directly to the monitor and the two USB uplinks to the respective computers. Use one controller. Enable DDC/CI, locate the monitor's physical input menu and keep the controller awake. Use demo only if another controller is running.

1. Start here with both USB and video. **Learn device** watches one round trip without switching the picture. Press away, wait at least three seconds and press back. Confirm the candidate, learn again or select manually. **Technical details** reveals identifiers and codes.
2. Save two distinct input choices. Automatic switching can remain off. Open **Test both ways**, check the fallback instructions and choose **Pause & start**. This saves the paused setting.
3. At Step 1 press the USB switch. Wait about 12 seconds and note whether the other desktop appears. Try Shift while USB is there if needed. The controller cannot receive keyboard shortcuts after USB moves away. **Even if blank, press the same switch again.** No software action on the other computer is needed.
4. If video does not return, bring USB home and select the controller input in the physical monitor menu. Stop the test if necessary. A 90-second deadline, a failed USB sample or a sleep interruption cancels further requests. A command already delivered cannot be recalled.
5. Record whether you saw each desktop and whether you used manual input selection. Choose **Unsure** when needed. Save your notes before resuming. The report is in memory only. Automatic switching stays paused until you explicitly resume it.

Each leg must start on the opposite input, send a successful write and produce two spaced matching reads. Both desktops must be confirmed by the user with no manual source change. A helper's success alone cannot establish video. If the display has already reverted to the controller, the inactive-port write remains unproven. Missing reads are unknown. A sleeping target may briefly show DP before HDMI returns. A repeat write requires two matching mismatches, with at most two application writes per direction. Check the video path and auto-selection if this repeats. A simulation cannot validate physical hardware.
