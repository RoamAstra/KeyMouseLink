# 构建、测试与架构 / Build, tests and architecture

在源码根目录执行。Go 1.23+，本版使用 1.26.4。打包脚本另需 Python 3.9+。不依赖 Node、C 编译器或 GUI SDK。竞态检查需要支持的本机工具链和 C 编译器。 / Run at the source root. The optional race detector needs a supported host and C compiler.

```sh
go mod download
go test ./...
go vet ./...
go test -race ./...
go build -trimpath -o KeyMouseLink .
./KeyMouseLink --demo
```

Windows PowerShell 可用 `go build -trimpath -ldflags="-H=windowsgui" -o KeyMouseLink.exe .` 和 `.\KeyMouseLink.exe --demo`。需要终端输出时省略 GUI 链接参数。 / Omit the GUI linker flag for console output on Windows.

| 选项 / Flag | 行为 / Behavior |
| --- | --- |
| --demo | 内存模拟 / simulated hardware, separate port |
| --demo --wizard | 演示首次设置，无需硬件 / start demo with an empty configuration |
| --settings | 已配置时仍打开设置页 / open settings even on a configured system |
| --no-open | 在终端打印私密控制链接 / print private URL instead of opening a browser |
| --background | 静默启动 / silent login launch |
| --version | 版本 / print version |

```sh
python3 scripts/package.py linux-amd64
python3 scripts/package.py windows-amd64 darwin-arm64 linux-amd64 linux-arm64
python3 scripts/package.py
```

指定平台可直接从源代码压缩包构建。无参数时另从干净 Git 仓库的 HEAD 归档源码。输出在 dist/，每次仅为本次生成的文件写 SHA256SUMS.txt。脚本不会上传。 / Select binary targets when building from an unpacked source ZIP. The no-argument command also archives HEAD and requires a clean Git checkout. Checksums cover the current invocation. No publishing step exists.

可选浏览器回归需要 Python Playwright 和 Chromium。 / Optional browser regression uses Python Playwright with Chromium on PATH or its bundled browser.

```sh
python3 -m pip install playwright
python3 -m playwright install chromium
python3 scripts/ui_test.py ./KeyMouseLink
python3 scripts/wizard_test.py ./KeyMouseLink
# Linux, with dbus-run-session and gdbus
dbus-run-session -- python3 scripts/tray_test.py ./KeyMouseLink
```

The Linux tray test runs against the exported D-Bus menu with a temporary home, a simulated monitor and a mock URL opener. A private bus normally has no desktop watcher, so a registration warning is expected. Check the icon visually on an actual desktop separately.

## Implementation map

- `tray.go` maps the current controller state to actions. Windows and Linux use `tray_desktop.go` with fyne.io/systray. Mac uses AppKit on the main thread in `tray_darwin.go`. The menu reads in-memory status only. Commands reuse the controller. Closing a tab leaves the local service running.

- `controller.go` samples USB every 300 ms. The first good sample after launch, saving, resuming, an enumeration error or a gap over two seconds sets the baseline. A change requires three consecutive samples for arrival or five for removal. The first opposing observation cancels pending work. An in-flight system call may already have reached the monitor.
- `model.go` tracks devices present at the start of a 60-second lesson. A stable disappearance and return count as a candidate. A short settling period allows related devices to reappear.
- `switch.go` serializes through the controller's single DDC queue. If the configured monitor was missing at startup, retry discovery once on demand and require the saved identity. Allow up to three pre-reads, never writing on an unknown value. Skip a matching input. Within eight seconds of a previous write, check a matching input again after three seconds and require a repeated mismatch before changing it. After writing, wait 1.5 seconds, or 3 seconds after a positive match. Allow six reads per attempt. Only two consecutive identical, valid mismatches permit a second write. The limit is two application-level writes per request. Driver transport behavior is outside this limit.
- `native_*.go` and `parsing.go` isolate system APIs and CLI output parsing. `main.go` embeds ui/ and restricts state and command requests to the authenticated local session. `simulation.go` never calls a native adapter.
