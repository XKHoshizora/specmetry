# run 47121469533 的 CI 材料：PR #61 最终 HEAD `a6d20af` 的常规 CI

本目录归档 [PR #61](https://github.com/XKHoshizora/specmetry/pull/61) 的旧最终 HEAD `a6d20af09150810bca2d9052e3462e13af6714bd` 上，常规 CI（`ci.yml`）的两次 attempt 中已经取得的原始材料与哈希清单。归档依据是 [review-resolution](../../review-resolution.md) §217。

- **来源**：Claude Code 在本机用 `gh` 读取 GitHub Actions 的 API 与作业日志，先保存在本机的临时目录，之后复制到这里。
- **复制**：除了下面说明的两份脱敏副本，其余文件都与读取时的字节相同，与 `SHA256SUMS.fetched` 中读取当时的哈希一致。
- **没有补造材料**：读不到的日志，记作缺失。

这次 CI 不运行工具模块（`prototype/c9evidence`）。修复的证据是本机验证，见 [wp2.5-c9-b159](../wp2.5-c9-b159/README.md)。

## attempt 1：7/8，Ubuntu 的 dashboard 构建在 setup-go 阶段失联

run 47121469533（`pull_request`，head `a6d20af`），attempt 1，2026-12-03T14:45:07Z 结束，结论 failure，8 个作业中 7 个成功。

- 八个作业都检出合并快照 `ee7e99b5e8a0a43ef2350cc103315f76bb28f2ee`，即 `a6d20af` 合并进 `afaa7ca`。七份可以取得的日志中都有这个 SHA。
- 成功的作业：
  - Web 与 Go lint；
  - 三个平台的 Go tests，各 27 个包 ok，没有 FAIL；
  - macOS 与 Windows 的 Build with dashboard。
- **失败的作业**：Build with dashboard (ubuntu-latest)，作业 144307190305。
  - 检出步骤成功之后，`actions/setup-go` 从 14:00:10Z 起一直处于进行中，作业在 14:45:06Z 以 failure 结束。
  - 下载前端产物、Build、Test embedded dashboard 与 Smoke test 都没有开始。
  - 唯一的注释是托管 runner 与服务器失去联系。
- **缺失的日志**：这个作业的日志读取返回 HTTP 404，没有再次读取，所以这里没有它的日志。它实际检出的提交与安装的 Go 版本不能由日志确认，失联的根因未知。

| 文件 | 内容 |
|---|---|
| `run.json` | attempt 1 的 run 信息（**脱敏副本**，见下） |
| `jobs.json` | attempt 1 的作业与步骤 |
| `job-<id>.log` | 七份成功作业的日志：144306344493（Web）、144306344782（Go tests，Windows）、144306344942（Go lint）、144306344945（Go tests，Ubuntu）、144306345062（Go tests，macOS）、144307190329（dashboard，macOS）、144307190372（dashboard，Windows） |
| `annotations-144307190305.json`、`checkrun-144307190305.json` | 失败作业的注释与 check run |
| `fetch-record.txt` | 读取的经过。记录了日志的 404，也记录了一次因为我的命令少带参数而失败的读取 |
| `SHA256SUMS.fetched` | 读取当时写下的哈希清单，原样保留。PR #61 描述中的“CI receipt 1”列出同样的哈希 |
| `SHA256SUMS` | 本目录中提交的字节的哈希 |

`ciread.py` 由日志派生的 `skips-*.txt` 摘要不是原始材料，没有纳入。

## attempt 2：只重跑失败的作业一次，成功

负责人 2026-12-06 授权只重跑失败的作业一次。2026-12-05T15:06:25Z（UTC）执行了一次 `gh run rerun 47121469533 --job 144307190305 --repo XKHoshizora/specmetry`，退出 0。没有改动 workflow、工具链、缓存、timeout 或代码。

- attempt 2 于 15:07:00Z 结束，结论 success，8/8。
- **实际重跑的只有 Build with dashboard (ubuntu-latest)**，新作业 145718083594，15:06:33Z 至 15:06:59Z。
  - 检出的是同一个合并快照 `ee7e99b`：父提交依次为 `afaa7ca`、`a6d20af`，树 `a3fbfbbc64980a08942196120920496cb3bc5a9d` 与固定的 HEAD 相同。
  - `setup-go` 从 runner 的工具缓存装上 go1.27.4 linux/amd64；下载的 `web-dist` 是 attempt 1 的 Web 作业在同一 run 中上传的产物，摘要一致。
  - Build、`go test -count=1 ./web/` 与 Smoke test 都成功：冒烟测试打印了 commit `ee7e99b…` 与 `dashboard: embedded`，`doctor` 正常运行，数据目录没有被建立。
- **其余七项沿用 attempt 1 的结果，没有实际重跑**：它们在 attempt 2 中有新的作业 ID，开始与结束时间仍是 attempt 1 的时间（2026-12-03）。这七项在 attempt 2 中的日志没有读取。
- **attempt 1 的失败照原样保留**。attempt 2 的成功不覆盖它，也不说明失联的根因已经解决。

| 文件 | 内容 |
|---|---|
| `run.json` | attempt 2 的 run 信息（**脱敏副本**，见下） |
| `jobs-a2.json`、`jobs-a1.json` | 两次 attempt 的作业与步骤。`jobs-a1.json` 与 attempt 1 目录中的 `jobs.json` 字节相同 |
| `merge-commit.json` | 合并快照 `ee7e99b` 的提交信息（父提交与树） |
| `job-145718083594.log` | 重跑作业的日志 |
| `SHA256SUMS.fetched`、`SHA256SUMS` | 同 attempt 1 |

读取的经过：2026-12-05T16:03:22Z 至 16:03:52Z（UTC），只读取一次。依次读取 run 与两次 attempt 的作业清单、合并快照的提交信息、重跑作业的日志，然后写下哈希清单。每一步都正常返回，没有失败的读取。

## 脱敏副本

两份 `run.json` 的 `head_commit` 中有提交作者的邮箱地址。本仓库公开，所以提交的是脱敏副本：只把这个地址（每份 2 处）替换为 `<email>`，其余字节不变。

| 文件 | 原始（读取时） | 提交的副本 |
|---|---|---|
| `attempt-1/run.json` | 13516 字节，`d109085989cdcd638bbce38f2af09157b2bc4a9a8082f3325a44cb9609fc9cf0` | 13482 字节，`7ac7428727c95f088e80f1fb54c4a14d737fbbb45b6656d41d68ede75b0364e8` |
| `attempt-2/run.json` | 13600 字节，`b32b9aa08cb5b8727e24874a172ef386d4ed6f78cfc8a5f1f8508236fab93c9b` | 13566 字节，`f7c5edd937dcfa6203aba993b7355c3aaa508269451d42933522e0ee4f275095` |

原始字节仍保存在本机的临时目录中，没有入库。`SHA256SUMS.fetched` 列出的是原始字节的哈希，`SHA256SUMS` 列出的是提交的字节的哈希。

## 与 Review 160 的关系

[Review 160](../../reviews/codex-review-160.md) 在审查时读到 attempt 1 的 7/8。那是当时的历史观测，报告原文不改。本目录在其后补齐 attempt 2 的结果。

旧 HEAD 上 attempt 2 的成功，不能替代修复 B-159-1-R 之后新最终 HEAD 的常规 CI。
