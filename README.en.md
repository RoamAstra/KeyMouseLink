# KeyMouseLink

[中文](README.md) · [Quick start](docs/QUICKSTART.md) · [Compatibility](docs/COMPATIBILITY.md)

When two computers share one monitor, an inexpensive USB switch can give you KVM-style switching. One press switches your keyboard, mouse and monitor input together. Both computers send video directly to the monitor without routing it through a KVM. Install on just one computer. Works offline on Windows, macOS and Linux.

**[Download v0.1.1](https://github.com/RoamAstra/KeyMouseLink/releases/tag/v0.1.1)** · Windows x64, Apple silicon, Linux x64 and ARM64

**Upgrading from v0.1.0** — Quit the old app and extract the entire new package into the same location. If possible, start the new version with the receiver on its original USB port and switched to this computer so it can learn the device identity. If you already moved it and it is not recognized, reselect or relearn it once. You can keep your monitor inputs.

Run KeyMouseLink on either supported host. The other computer needs no app, special driver or script. No pairing or account is required. USB detection does not capture keystrokes or pointer activity.

**Set up once, then just press the hardware switch.** The first launch opens a three-step local wizard for video inputs, USB learning and confirmation. Close the tab after saving. Once configured, the app starts silently, including at login.

Use the Windows notification area, the Mac ⇄ menu bar item or a Linux StatusNotifierItem host to pause, resume, switch either way, change Start at login or quit. Settings opens the local utility. Test both ways opens instructions and requires confirmation. If the icon is unavailable, relaunch while running or pass `--settings`. On Mac use Open Panel.command.

## How it works

Connect both computers to separate monitor inputs such as HDMI 1 and HDMI 2. Plug the keyboard and mouse into the USB switch. When the controller detects that the selected USB device has disconnected or reconnected, it requests the corresponding monitor input via DDC/CI.

## Test coverage

Linux x64 tests covered simulated setup, dual HDMI, two-way switching and D-Bus menu actions. Windows x64, Apple silicon and Linux ARM64 were cross-compiled only. The packages have no developer signature or notarization.

## Try the simulator

Physical USB and monitor round trips still need testing on all platforms. To try the wizard from source, run `go run . --demo --wizard` in the project root with Go 1.23 or later.

If using a prebuilt package, extract the whole archive. Run `Demo.cmd` on Windows, `Demo.command` on Apple silicon or `./Demo.sh` on Linux. Press **Press USB switch**, wait for confirmation, then press again. To try discovery, choose **Learn device**, toggle away, wait three seconds and toggle back. Verify the suggested device. Demo uses virtual devices, keeps mappings in memory and cannot change login items. Your browser stores the language preference.

Use `--demo --wizard` to start with empty settings. Choose **Test both ways** in regular demo and use the simulated button twice to preview the report.

## Set up a real link

1. Enable DDC/CI on the display. Windows uses built-in APIs. Apple silicon requires `brew install m1ddc`. Linux requires the distro's `ddcutil` and access to the display's I²C bus. See [setup](docs/QUICKSTART.md).
2. Use just one active controller. Stick to demo while any previous controller is running. This edition uses an independent application ID, settings, local ports and login entry. It cannot coordinate with other computers or legacy applications.
3. Launch KeyMouseLink and check the detected monitor and last input in the local browser panel. Choose the local and remote sources, swap if needed, or enter decimal or 0x-prefixed hexadecimal values. Start with USB attached here. Learn the shared receiver or select it manually.
4. Save the mapping and locate the physical monitor menu. Optionally [test both ways](docs/SELFTEST.md). Start the test, press the USB switch, wait about 12 seconds and press again even if the display is blank. Select the controller input manually if necessary.
5. Compare the commands, readbacks and visible desktops. The test leaves automatic switching paused. Choose **Resume** when ready. To skip the test, enable automatic switching and save. Use **Quit** to stop the program.

**For round trips**, the controller must be awake and running. The inactive video port must still allow reading and writing VCP 0x60. Read access alone proves little about writes. A confirmed DP input does not establish that a Mac has produced video. Wake the target manually or try Shift. No power settings are changed. Wake-up, window layout and hardware compatibility cannot be guaranteed.

Pause switching before moving the USB cable. A unique serial lets the app recognize the receiver on another port. If there is no reliable serial, follow the [port change instructions](docs/TROUBLESHOOTING.md) to confirm the new port or relearn the receiver.

## Build

Use Go 1.23 or newer. This release uses Go 1.26.4 with embedded assets. The first build downloads the pinned tray dependencies from go.mod.

```sh
go test ./...
go vet ./...
go run . --demo
go build -trimpath -o KeyMouseLink .
```

For a Windows GUI build use `go build -trimpath -ldflags="-H=windowsgui" -o KeyMouseLink.exe .`.

[Build and test](docs/BUILD.md) · [Privacy and removal](docs/PRIVACY.md) · [Troubleshooting](docs/TROUBLESHOOTING.md) · [Notices](THIRD_PARTY.md) · [Contribute](CONTRIBUTING.md) · [Pre-release checks](docs/RELEASE.md) · [MIT license](LICENSE)
