---
name: 硬件兼容性 / Hardware compatibility
about: Share a physical test without private identifiers
---
- KeyMouseLink version / 版本
- Controller OS, CPU and helper version / 控制端、架构和辅助工具
- Display model and USB switch type / 显示器型号和切换器类型
- Video ports, adapters and codes / 两端接口、转接及代码
- USB learning and repeated round trips / 学习结果、成功次数与总次数
- Read and write on inactive input / 非当前输入的读写情况
- Sleep, wake and fallback behavior / 休眠、唤醒及回退情况

不要上传序列号、个人标识或控制链接。Omit identifiers and private URLs.

## 双向自检 / Test both ways

| 方向 / Direction | 写入前 / Before | 目标 / Target | 发送结果及次数 / Writes | 回读 / Readback | 看到桌面 / Desktop seen |
| --- | --- | --- | --- | --- | --- |
| 切出 / Away | | | | | 是、否、不确定 / Yes, no, unsure |
| 切回 / Return | | | | | 是、否、不确定 / Yes, no, unsure |

- 手动选源或显示器自动回退 / Manual input selection or automatic fallback
- 是否尝试 Shift、当时 USB 所在端 / Shift attempt and USB location
- 自检状态、超时或恢复方式 / Result, timeout or recovery method
