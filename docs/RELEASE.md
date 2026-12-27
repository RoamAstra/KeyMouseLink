# 公开前核对 / Before any public release

## 源码 / Source

- [ ] 获得明确公开授权，核准项目名、应用标识、版本、MIT 授权和权利人署名。Confirm approval, name, app ID, version, license and copyright holder.
- [ ] 审核源码、Git 历史、截图和产物，排除个人设备数据、邮箱、链接与密钥。Review history, screenshots, binaries and archives for private information.

## 各平台安装包与稳定版 / Platform packages and stable releases

- [ ] Windows、Apple 芯片 Mac、Linux 各自作为唯一控制端做实机测试，记录平台版本及辅助工具。Test each controller on physical hardware and record versions.
- [ ] 分别验证检测、手选、学习、接口反转、至少 10 次往返、掉线、同步读失败、回跳、休眠恢复和退出。Verify learning, reversal, 10 round trips, disconnects, read failures, rollback, sleep and quit.
- [ ] 从未安装环境验证解压、权限、重复启动、登录自启和清除。Check clean-machine setup, permission failures, second launches, login and removal.
- [ ] 检查依赖版本与许可，签名、公证、系统安全警告及校验和。Review dependencies, notices, signing, notarization, OS warnings and checksums.
- [ ] 在干净源码重新打包，核对双语说明与真实兼容范围。Rebuild from clean source and reconcile both guides with verified hardware coverage.

- [ ] 逐平台确认首次设置、已配置启动不弹窗、图标显示、菜单状态、系统登录与托盘退出。验证无托盘时的设置入口。Check the wizard, quiet launches, visible icons, menu states, login, quit and settings fallback on each OS.
