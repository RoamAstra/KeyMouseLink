# Dependencies and notices / 依赖及许可

KeyMouseLink uses Go's standard library and system interfaces. Packaged binaries include the Go license in GO-LICENSE.txt. The binaries link the platform-specific modules below. No web fonts, external JavaScript, DDC helpers or third-party KVM implementations are bundled. Browser smoke tests optionally use Python Playwright and Chromium on the development machine.

| Controller | Interface checked | Distribution |
| --- | --- | --- |
| Windows | [CM_Get_Device_ID_ListW](https://learn.microsoft.com/windows/win32/api/cfgmgr32/nf-cfgmgr32-cm_get_device_id_listw), [monitor configuration](https://learn.microsoft.com/windows/win32/monitor/monitor-configuration) | Windows system DLLs only |
| Apple silicon | [m1ddc v1.3.4 syntax](https://github.com/waydabber/m1ddc/blob/v1.3.4/README.md), [MIT](https://github.com/waydabber/m1ddc/blob/v1.3.4/LICENSE), [Homebrew formula](https://formulae.brew.sh/formula/m1ddc) | Separate executable. Homebrew formula reports no runtime formula dependencies. Building upstream from source requires Apple's command line tools. Uses Apple-specific display services. |
| Linux | [ddcutil CLI](https://www.ddcutil.com/command_getvcp/), [setvcp](https://www.ddcutil.com/command_setvcp/), [capabilities](https://www.ddcutil.com/command_capabilities/), [GPL-2.0-or-later](https://github.com/rockowitz/ddcutil/blob/master/src/app_ddcutil/main.c) | Separate executable. Use distro packages for shared libraries and udev rules. Requires working i2c-dev and access to the monitor bus. |

Only the controlling computer needs a helper. The application invokes a local executable with fixed operations, without a shell. Re-evaluate notices, source distribution obligations and supported syntax before bundling or replacing any helper.

程序不打包第三方 DDC 工具。仅控制端按需单独安装。以上核对的是接口文档、上游源码声明和软件包信息，实际兼容性仍需真机检验。SimpleKVM 和 haimgel/display-switch 仅作为同类产品背景，本项目独立实现。

## Native menu dependencies / 托盘依赖

| Module | Use | License |
| --- | --- | --- |
| fyne.io/systray v1.12.2 | Windows and Linux tray | [Apache-2.0](licenses/systray.txt) |
| github.com/godbus/dbus/v5 v5.2.2 | Linux session bus | [BSD](licenses/godbus.txt) |
| github.com/ebitengine/purego v0.10.1 | Apple AppKit and Objective-C runtime bindings | [Apache-2.0](licenses/purego.txt), Go-derived parts under the Go license |
| golang.org/x/sys v0.27.0 | OS bindings | [BSD](licenses/x-sys.txt) |

The source bundle pins module versions in go.mod and records checksums in go.sum. Packages include the upstream license texts in licenses/. No separate tray runtime installation is needed. Linux desktop support for StatusNotifierItem varies.
