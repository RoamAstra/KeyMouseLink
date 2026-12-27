# 贡献 / Contributing

先用 `go test ./...` 和 `go vet ./...`，再按 docs/BUILD.md 做相应平台和浏览器测试。提交一个可复现的变化，注明测试平台、控制端、模拟或真机。反馈使用 .github/ISSUE_TEMPLATE 中的模板。请勿粘贴真实设备路径、序列号、用户名、网络地址或控制链接。保持单端控制、默认不抢屏、学习时禁止写入及可取消的有限重试。硬件若缺少能力，请明确标注。

Run tests and vet, then the relevant platform and browser checks in docs/BUILD.md. Describe one reproducible change, the controller and which checks were simulated or physical. Use the issue templates and redact identifiers and control URLs. Preserve single-host control, baseline-only startup, read-only learning and bounded cancellable retries. Document hardware limitations. Do not import code without checking licensing and attribution.
