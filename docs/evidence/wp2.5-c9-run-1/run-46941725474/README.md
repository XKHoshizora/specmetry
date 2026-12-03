# C-9 首次正式取证：run 46941725474（固定对象 C = `64a2951`）

本目录保存负责人 2026-12-03 授权的一次正式运行（review-resolution §212）的原始材料与核对结果。运行之前的登记见 §212，结果见 §213。

## 运行与身份

| 项 | 值 |
|---|---|
| 触发 | 2026-12-02T18:33:19Z（UTC），Claude Code 执行 `git push origin 64a2951d161ac916f32860e7e3296468dc6456b0:refs/heads/evidence/c9-run-1`，没有 `--force`。只推送了这一次，之后没有再推送，也没有删除 |
| 运行 | run 46941725474，`C-9 limited evidence`（`.github/workflows/c9-evidence.yml`），run_number 1，attempt 1，`push`，分支 `evidence/c9-run-1`，head `64a2951d161ac916f32860e7e3296468dc6456b0`；2026-12-02T18:34:04Z ~ 18:35:29Z；**failure（三个作业都是 failure）**；没有重跑 |
| 作业 | ubuntu-latest 143677856720（18:34:08 ~ 18:34:48）；macos-latest 143677856643（18:34:09 ~ 18:35:14）；windows-latest 143677856749（18:34:08 ~ 18:35:28） |
| 身份步骤（三个作业相同） | HEAD = `GITHUB_SHA` = `64a2951d161ac916f32860e7e3296468dc6456b0`（C），工作区干净；树 `44077c3a2a3a6437d95b86cb61239f8d63faa444`（T）；工具模块子树 `755ffc0c2465959fa5528d07b5c079154e8e4feb`；`c9-evidence.yml` 的 blob `a05145b14329b6e58e4ec961d8f151d7ef47e628`；`GITHUB_REF` 为 `refs/heads/evidence/c9-run-1`；`GITHUB_WORKFLOW_REF` 为 `XKHoshizora/specmetry/.github/workflows/c9-evidence.yml@refs/heads/evidence/c9-run-1`；`GITHUB_WORKFLOW_SHA` = C |
| LE-4（`go mod download`） | 三个作业都没有输出。`go.mod` 的 blob `9ab4969f9b2144f2440c56446c7ab696a5dc6dcf`、`go.sum` 的 blob `3a2bc63c20a9aa198e39c4a826e03de1497d3449`，与 C 中的相同；之后工作区干净 |
| 工具链 | go1.27.3，`GOTOOLCHAIN=local`，setup-go 的缓存关闭。<br>Ubuntu：`/opt/hostedtoolcache/go/1.27.3/x64/bin/go`（SHA-256 `5f5eb6d0…0b5b`）。<br>macOS：`/Users/runner/hostedtoolcache/go/1.27.3/arm64/bin/go`（`aa355b07…aafb`）。<br>Windows：`C:\hostedtoolcache\windows\go\1.27.3\x64` 是 junction，目标的 bin 为 `D:\hostedtoolcache\windows\go\1.27.3\x64\bin`；两处 `go.exe` 的 SHA-256 都是 `83B7BA66…999D`。F-1 的步骤把目标的 bin 放到 PATH 最前，Collect 步骤的 `go` 为 `/d/hostedtoolcache/windows/go/1.27.3/x64/bin/go`。<br>三个哈希与第二阶段 run 43906849891 记录的相同 |
| 记录中的运行身份 | `raw.jsonl` 的 `identity/run`：三个作业的 `GITHUB_SHA` 都是 C，`GITHUB_REF`、`GITHUB_WORKFLOW_REF`、`GITHUB_WORKFLOW_SHA` 同上。`RUNNER_OS`／`RUNNER_ARCH` 依次为 Linux／X64、macOS／ARM64、Windows／X64。预算 2m0s，`W` 的偏移 1m50s，清理余量 10s。<br>`identity/T2`：688 字节，SHA-256 `5dfab1fd5637f6990adee91420b93e6dc23122951f55305eb70cc76597bb2ad7`，绑定成立（LC-10） |

## 结论：三个作业都是 2（未完成）

| 项 | ubuntu-latest（linux/amd64、linux/arm64） | macos-latest（darwin/arm64、darwin/amd64） | windows-latest（windows/amd64、windows/arm64） |
|---|---|---|---|
| 暂定结论行 | `provisional 2 incomplete` | 同左 | 同左 |
| 失败项 | 220：J-3 共 216 项（linux/amd64 109、linux/arm64 107），另有“K、S 未评估”4 项 | 222：J-3 共 218 项（darwin/arm64 108、darwin/amd64 110），另有 4 项 | 218：J-3 共 214 项（windows/amd64 108、windows/arm64 106），另有 4 项 |
| 未决项 | 0 | 0 | 0 |
| 终结行 | `end manifest-sha256 3027ad19…cbb7 provisional 2 incomplete` | `end manifest-sha256 76e1540a…2a42 provisional 2 incomplete` | `end manifest-sha256 c5fe2ab5…7ceb7 provisional 2 incomplete` |
| 测试进程 | `--- PASS: TestEvidence (6.78s)`；包为 FAIL，Collect 步骤以退出码 1 结束 | 10.78 s；同左 | 11.74 s；同左 |
| 快照点上距 `D` 的余量 | 113.22 s（120 s 中约用了 6.78 s） | 109.22 s | 108.23 s |
| 收尾记录 | `all_terminal` 为真，`caps` 为空；工具的失败与未决都是 0；写者与诊断任务都已完成，资格都是“及时” | 同左 | 同左 |

- **检查**：六个配置的结果相同。
  - A1-a ~ A5、B1（六个键）、B2（十个字段）、B3、B4 全部成立。
  - **B5 失败**，只有 J-3，都出在 step 5。
  - S（第三方的对象扫描）与 K（与候选的对照）没有进入，原因是“stage B has a failed or unevaluated check”。
- **本次没有发现，也没有与候选比较**：既不能说与候选一致，也不能说不一致。
- **J-3 的内容**：全部是 step 5 的 “import outside standard library and x/sys”。
  - 导入方：标准库的 `crypto/ecdsa`、`crypto/hpke`、`crypto/tls`、`crypto/x509`、`net`、`net/http`、`net/http/internal/http2`、`net/http/internal/httpcommon`，以及 `vendor/golang.org/x/...` 下的包。
  - 被导入的是源码中写的 15 个路径：
    - `golang.org/x/crypto/` 下的 `cryptobyte`、`cryptobyte/asn1`、`chacha20`、`chacha20poly1305`、`internal/alias`、`internal/poly1305`；
    - `golang.org/x/net/` 下的 `dns/dnsmessage`、`http/httpguts`、`http/httpproxy`、`http2/hpack`、`idna`；
    - `golang.org/x/text/` 下的 `secure/bidirule`、`transform`、`unicode/bidi`、`unicode/norm`。
  - 它们是 Go 标准库放在 `GOROOT/src/vendor/` 下的包。
- **观察（未经审查，没有修复）**：
  - 工具的 step 5（`prototype/c9evidence/internal/cond/steps.go` 第 210 ~ 232 行）以源码中解析出的原始导入字符串（`cond.go` 第 184 行）判定，判定之前没有经过导入方的 `ImportMap`。
  - 实施计划 §12.10 第 5 步允许“标准库（含 `vendor/` 下的路径）”。同节导入器的一条写明，源码中的路径先经该包的 `ImportMap` 映射，例如标准库中的 `golang.org/x/net/...` 映射到 `vendor/golang.org/x/net/...`。
  - 本次第 3 种调用的原样输出（linux/amd64，标准输出的 SHA-256 `24d34ce6270af539923a1d0c90ac8fc693253d8dd61043a882b38e89e9266276`）中，`crypto/tls` 的 `ImportMap` 把 `golang.org/x/crypto/cryptobyte` 映射到 `vendor/golang.org/x/crypto/cryptobyte`。
  - step 5 的单元测试只覆盖真正的非标准导入 `example.com/x`。第二阶段的真实调用只作用于夹具模块，它的闭包没有这类导入。所以这一分支在本次之前没有被真实输入走到。
  - 这是工具的缺陷还是计划写法的歧义，以及是否按 §7.1 第 1 级的“工具自身的缺陷使结果不能解释”降为无效，交独立审查与负责人决定。本记录按工具的结论行与 §7.1 的读法记为 2。

## 调用、对照与清理

- **实际调用**：每个作业 6 次（三种调用 × 两个配置），共 18 次。
  - 每次的四个准入都成立，`Start` 与 `Wait` 都返回，退出码 0，没有信号，没有到期。
  - 没有终止请求：请求状态都是 `none`。请求方式在 Linux 上为 pidfd，darwin 上为 none，Windows 上为 kill。
  - 故障与未知都为空，`Cmd` 与进程都被持有。
  - 第 3 种调用的耗时（按配置顺序）：linux 0.26 s、0.09 s；darwin 1.80 s、0.19 s；windows 1.06 s、0.29 s。
- **对照**：每个作业 118 个实例。
  - Ubuntu：118 个全部命中。
  - macOS、Windows：各 109 个命中、9 个不适用。不适用的是 LC-9 中只在 Linux 上存在的 pidfd 变体（§12.14 第 8 条），与第二阶段的适用表相同。
  - 没有准备错误、清理错误或晚到。
- **清理未知**：没有。
  - 没有调用到期，所以“darwin 上到期不发请求”与“Linux 上 pidfd 不可用或尚未发布时不发请求”都没有发生。
  - 三份日志的最后一行都是 runner 的常规输出 “Cleaning up orphan processes”，其后没有列出进程。这只是 runner 的输出，不是已确认清理的证据，也不证明没有后代；FR-3 的限定前提不变。
- **额外下载（FR-1）**：三份日志中没有 `go: downloading`，也没有其他含 “downloading” 的行。

## 关联与完整性的核对（计划 §6.3、§6.5）

- **§6.3，成立**：
  - 三个作业的 HEAD = `GITHUB_SHA` = C，树 = T；
  - 记录中的 `GITHUB_SHA` = C；
  - `GITHUB_WORKFLOW_SHA` = C，`GITHUB_WORKFLOW_REF` 指向 `evidence/c9-run-1` 上的 `c9-evidence.yml`。
- **§6.5，成立**：
  - 每个作业的日志恰有一条终结行；
  - manifest 的 SHA-256 等于终结行与 `manifest` 行中的值；
  - ZIP 中恰是四个记录文件与 `manifest.txt`，没有多余的文件；
  - 每个记录文件的字节数与 SHA-256，同时等于 manifest 与日志 `record` 行中的值。
- 两项核对都成立，不降低结论；结论仍是 2。
- **artifact**：三个 ZIP 的字节数与 SHA-256 等于 `artifacts.json` 的 `size_in_bytes` 与 `digest`，也等于上传步骤打印的 “SHA256 digest of uploaded artifact”。三个 artifact 都关联 `64a2951`，过期时间为 2027-03-02T18:34:04Z。

## 收取方法

- 运行结束之后，在本机以 gh 2.105.0 调用 GitHub API。输出直接写入新的空目录，不解析，也不改写：
  - `repos/XKHoshizora/specmetry/actions/runs/46941725474` → `run.json`；
  - `…/runs/46941725474/jobs?per_page=100&filter=all` → `jobs.json`；
  - `…/runs/46941725474/artifacts?per_page=100` → `artifacts.json`；
  - `…/actions/jobs/<id>/logs` → `job-<runner>.log`；
  - `…/actions/artifacts/<id>/zip` → `<artifact 名>.zip`。
- 第一次收取在第一份日志处停止：gh 拒绝输出含终端转义序列的响应。第二次对全部调用加上 `--allow-escape-sequences`，写入另一个新的空目录；这个开关只允许原样输出，不改变字节。本目录的文件都来自第二次；两次取得的三份元数据逐字节相同。
- 每个 ZIP 都在新的空目录中解包（检查了成员路径与 CRC），成员的 SHA-256 见 `ARTIFACTS.sha256`。解包出的成员不另外提交，它们都在 ZIP 中。
- Windows 的日志有 596 处 CRLF，ZIP 是二进制。本目录的 `.gitattributes`（`* -text`）使仓库中的字节等于下载的字节；提交之后已逐个核对 blob 的字节。

## 文件

原始材料（GitHub API 交付的原样字节）：

| 文件 | 字节 | SHA-256 |
|---|---|---|
| `run.json` | 12703 | `3c6fa94f737f172de3294f39334ec62d509363276cc28f6bcfb1bac032c72d43` |
| `jobs.json` | 8366 | `061d63df838334f0a7b8c91bbc3a7137eb2c30f261afebee30e14c671a68d937` |
| `artifacts.json` | 2182 | `c7b922cfe58a082f1254b90638b7f65026d8daac7e0e83350ac425ec01b8a069` |
| `job-ubuntu.log` | 77941 | `fa3b282f2ae806e9b3bad8ee1c00ae37536362ad6167156ac92868e0dce2010e` |
| `job-macos.log` | 79420 | `3789931624c561db599ea48980c16d77211e927d9d6c2fe49a025a25f51b8219` |
| `job-windows.log` | 82561 | `b9f548887e6cde0b60a261f52940a0da139e774b4fd91540448255ad59b536ad` |
| `c9evidence-records-ubuntu-latest.zip` | 1691493 | `4bbb485dc332a948617450502133f2cb4f72577c07707109c92214f2fd1c794f` |
| `c9evidence-records-macos-latest.zip` | 1715411 | `6541576f87043e9cd9b3e58727a5b37c0fbde3921b428593e3b137b30ac63897` |
| `c9evidence-records-windows-latest.zip` | 1670578 | `719b91407a93bc03e59c8cd6f44ec9db77036fbb14cac87b2b234bcad912bec8` |

ZIP 的成员（解包之后）：

| artifact | `raw.jsonl` | `derived.jsonl` | `controls.jsonl` | `closeout.jsonl` | `manifest.txt` |
|---|---|---|---|---|---|
| ubuntu-latest | 4165856 | 5019854 | 438823 | 40531 | 343 |
| macos-latest | 4422341 | 5075817 | 391839 | 41049 | 343 |
| windows-latest | 4239815 | 4776055 | 393537 | 40669 | 343 |

（单位为字节；SHA-256 见 `ARTIFACTS.sha256`。）

以下文件由 Claude Code 编写，不是原始材料：`README.md`、`ARTIFACTS.sha256`、`SHA256SUMS`、`.gitattributes`。`SHA256SUMS` 列出本目录中除它自己以外的全部文件的 SHA-256。
