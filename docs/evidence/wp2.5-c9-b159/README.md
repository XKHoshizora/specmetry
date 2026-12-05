# B-159-1 定向修复的本机验证

登记见 review-resolution §215 与[工具实现记录](../../wp2.5-c9-evidence-tool.md) §14（写代码之前提交，`655cc28`），结果见同一节之后的各小节。

这些都是本机的离线验证，不是正式取证，也不追认 run 46941725474 有效。没有运行正式入口、采集器或夹具的真实调用，也没有触发 `c9-tool-test.yml` 或 `c9-evidence.yml`。

| 项 | 值 |
|---|---|
| 工具链 | go1.27.3 windows/amd64（模块缓存中的 `toolchain@v0.0.1-go1.27.3.windows-amd64`），`go.exe` 的 SHA-256 `83b7ba66215e696414fa49462d0db2da4f4cf15c7bebd42f0b189fa04866999d`，与第二阶段本机验证 6 相同 |
| 环境 | `GOTOOLCHAIN=local GOPROXY=off GOWORK=off GOFLAGS=` |
| 每份日志的头部 | 命令、工具链、HEAD、树、工具模块子树、运行前后工作区的变更数与起止时间 |
| 尾部 | `## exit <退出码>` |

## local-1：回归先行的代码点

代码点 `0da01fec796a9cc2ba77f2b4cf4257f8681ced1d`，树 `958cfbd805ba14404326aa9a9fa6e922e8e941f1`，工具模块子树 `45ddbc2be31012e8ec0c777a70cebf12ada89170`。只加了 R-A（`internal/controls/regress159_test.go`），生产代码与 `afaa7ca` 相同。

| 文件 | 命令 | 结果 |
|---|---|---|
| `windows-r159-before.log` | `go test -count=1 -v -run TestR159 ./internal/controls/` | 退出 1；7 个测试函数（8 个用例，H1、H2 在同一个函数中）都失败 |

- 每个用例的失败都与 §14.3 中“修复之前的预测”一致：
  - A、B1 ~ B4 都成立；
  - 差异都在 B5 的 step 5：`c9fix/s` 的 3 条原有 J-3，N1 ~ N6 另有各自的边；
  - S、K 未评估。
- H2 的分类核对在旧实现上已经成立：`c_cgo.go` 只在 production-cgo1 中编入。H2 的失败只来自这个文件的那条 J-3。
- 在提交这个代码点之前，同一份测试内容在本机试跑过一次，用来确认夹具能走通。试跑的结果与这里相同，之后测试没有改动。

## local-2：修复的代码点

代码点 `a36ff747b6062b03ad51528b7d5a76614edc44f9`，树 `82529d5fc52b74d96b545ce89e01b8c0a7b829a3`，工具模块子树 `e1fd351960295f41509dd7bae5de9a5a2e4d38bc`。

| 文件 | 命令 | 结果 |
|---|---|---|
| `windows-targeted.log` | `go test -count=1 -v -run 'TestR159\|TestStep5' ./internal/controls/ ./internal/cond/` | 退出 0；R-A 的 7 个与 R-B 的 3 个测试函数（12 个子测试）都 PASS |
| `windows-unit.log` | `go test -count=1 -v ./...`（Windows 原生） | 退出 0。PASS：顶层 247 条、子测试 313 条；0 条 FAIL。6 条 SKIP 与本机验证 6 相同：5 个只在 Linux 或 Unix 上运行的测试，以及 `TestTakeNegatives/symbolic_link`（本机没有创建符号链接的权限） |
| `windows-static.log` | 三个 GOOS × 三种标签集合（无、`c9evidence_run`、`c9evidence_realcall`）的 `go vet`，`gofmt -l`，`go mod verify`，正式入口只编译 | 每一步都退出 0；`gofmt -l` 没有输出 |
| `wsl-linux.log` | 交叉编译的 linux/amd64 测试二进制在 WSL（内核 6.18.33.2-microsoft-standard-WSL2）中逐包运行；只有伪工具、接缝与构造的快照 | 14 个包都退出 0。PASS：顶层 252 条、子测试 314 条；没有 FAIL 或 SKIP。顶层测试的集合与 Windows 相同 |

**脱敏副本**：`local-2/windows-unit.log` 是脱敏副本，不是原始字节。
- 它有两行来自 `TestControlsWithoutTypeCheck` 与 `TestTakeNegatives/symbolic_link` 的符号链接权限提示，其中出现本机用户目录，共 3 处。
- 这 3 处的 `C:\Users\<本机用户名>\` 替换为 `C:\Users\<user>\`，其余字节不变。
- 原始日志：66278 字节，SHA-256 `353821bc79ce69b90ca5e369504406c254f3cb0e92f36944edd5b7215d7bfa56`；只保存在本机的临时目录中，不提交。
- 提交的副本：66281 字节，SHA-256 `2b4927d70c2dca3859c8ed27948779091173e550577fdc03b592adbd8d4c8355`。
- 其余四份日志没有本机用户的路径，按原样提交（出现的 `XKHoshizora` 是公开的模块路径）。

**重跑的记录**（如实记录，都发生在 `a36ff74` 上，没有改动被测代码）：
- **静态检查**：第一次运行的每一步都成功，但脚本把 `|| rc=1` 之后的 `$?` 写成了每一步的退出码，逐步的退出码行不准确。修正脚本之后重跑，归档的是第二次。
- **WSL**：一共运行了四次，归档的是第四次。
  - 第一次：设置 `MSYS_NO_PATHCONV=1` 之后，交叉编译的输出路径没有转换，14 个测试二进制被写进了误建的目录 `prototype/c9evidence/c/`。这个目录被 `.gitignore` 忽略，已经删除。之后的复制全部失败，没有任何测试运行。
  - 第二次：脚本用 heredoc 写成，反斜杠被减半，输出被写成了同一个文件。同样没有测试运行。
  - 第三次：14 个包都退出 0。但 WSL 的 stdout 与 stderr 经两个句柄写入同一份日志，stderr 的一段覆盖了之前的字节，`TestAdmissionRefusedAtFile` 的 PASS 行因此不完整，那份日志被丢弃。
  - 第四次：在 Linux 一侧把 stderr 合并进 stdout 之后重跑，`go/types` 的 panic 提示回到了 `TestStripBodiesCounterExamples` 之下，与第二阶段的日志相同。

## offline：真实输出上的映射条目（补充，不经过 B5）

`offline/mapped_edges.py` 只读 run 46941725474 已提交的三个 ZIP。
- 它先按运行目录的 `SHA256SUMS` 核对每个 ZIP，再按每条记录的 `stdout_sha256` 核对第 1、3 种调用的输出。
- 然后对六个配置包表中的全部 `ImportMap` 条目，逐条核对 §14.2 第 2 条的六项。

| 文件 | 结果 |
|---|---|
| `offline/mapped_edges.log` | 退出 0；全部 0 条失败 |

逐配置的条目数：

| 配置 | `ImportMap` 条目 |
|---|---|
| linux/amd64、darwin/amd64、windows/amd64 | 各 30 条：x/crypto 12、x/net 11、x/text 6、x/sys 1 |
| linux/arm64、darwin/arm64、windows/arm64 | 各 29 条：没有 x/sys |

- 三个 amd64 配置中的那 1 条 x/sys，是 `vendor/golang.org/x/crypto/chacha20poly1305` 对 `golang.org/x/sys/cpu` 的导入，映射到 `vendor/golang.org/x/sys/cpu`。修复之前，它的原拼写按 x/sys 的直接允许项通过；修复之后，它按映射核对，同样成立。
- 这只说明这次真实输出中的解析关系满足修复所要求的身份核对。它不经过 B5 或条件检查，不涉及哪些文件在生产变体中编入，不是新的正式取证，也不追认那次运行有效。

`SHA256SUMS` 是每个目录中文件的 SHA-256，对提交的字节计算。

## local-3：B-159-1-R 回归先行的代码点（Review 160；登记见 review-resolution §217 与工具实现记录 §15）

以下两节在 2026-12-06 追加，以上各节不变。

代码点 `794fea81cdabc4b311500a4a5155df71f6228e2f`，树 `0352d1546927bec47ad6b6e627d61417cb9cdb6d`，工具模块子树 `af6b358db46f143b27a89555bae68f1e490df9fc`。只改了测试：R-A′、R-B′、`r159Compare` 与比较器的对照。生产代码与 `a6d20af` 相同。

| 文件 | 命令 | 结果 |
|---|---|---|
| `windows-r160-before.log` | `go test -count=1 -v -run 'TestR159\|TestR160\|TestStep5' ./internal/controls/ ./internal/cond/` | 退出 1。只有 `TestR160XSysCombined` 与 R-B′ 的三个子测试失败，其余都 PASS |

- 结果与 §15.3 中“修复之前的预测”一致：
  - R-A′ 只缺同一条边的 3 条诊断（第 2、3 项与“目标没有列出”），没有多出的行；
  - R-B′ 的每条边都只有第 1 项；
  - 既有的 R-A 改用严格比较器之后仍全部通过，比较器的对照也通过。
- 在提交这个代码点之前，同一份测试内容在本机试跑过一次，用来确认夹具能走通。结果与这里相同，之后测试没有改动。

## local-4：B-159-1-R 修复的代码点

代码点 `bc5e37d34162fa65e4ff6a97ed70f23fbb395569`，树 `90e89bbc27cff8aac5673a282e768f19b1c766a0`，工具模块子树 `1855c2f12e8e1f42ff5bd7bf7dcf2444f44e485b`。

| 文件 | 命令 | 结果 |
|---|---|---|
| `windows-targeted.log` | 与 local-3 相同的定向测试 | 退出 0；12 个顶层测试与 15 个子测试都 PASS |
| `windows-unit.log` | `go test -count=1 -v ./...`（Windows 原生） | 退出 0。PASS：顶层 249 条、子测试 316 条；0 条 FAIL；6 条 SKIP 与 local-2 相同 |
| `windows-static.log` | 与 local-2 相同的静态检查 | 每一步都退出 0；`gofmt -l` 没有输出 |
| `wsl-linux.log` | 交叉编译的 linux/amd64 测试二进制在 WSL（内核 6.18.33.2-microsoft-standard-WSL2）中逐包运行 | 14 个包都退出 0。PASS：顶层 254 条、子测试 317 条；没有 FAIL 或 SKIP。顶层测试的集合与 Windows 相同 |

- 与 local-2 相比：
  - 顶层多了 `TestR160XSysCombined` 与 `TestR160CompareStrict`；
  - 子测试多了 R-B′ 的 3 个；
  - 其余顶层测试的集合相同。
- 每一项都只运行了一次，没有重跑。WSL 的脚本沿用 local-2 第四次的写法，只改了临时目录的名字。

**脱敏副本**（规则与 local-2 相同：`C:\Users\<本机用户名>\` 替换为 `C:\Users\<user>\`，其余字节不变；原始日志只保存在本机的临时目录中，不提交）：

| 文件 | 替换 | 原始 | 提交的副本 |
|---|---|---|---|
| `local-3/windows-r160-before.log` | 6 处（R-B′ 预期中目标目录的临时路径） | 10504 字节，`8f71a95cdf501d8446db8cf0021af1314065faf64d5f2d80aff15420184dc12d` | 10510 字节，`e3877daf1b801ce32e177c50ff6a2986dc05123aa1adc195243e15338416e8ac` |
| `local-4/windows-unit.log` | 3 处（与 local-2 相同的两行符号链接权限提示） | 66790 字节，`07cfc93abe27cda2af2c7044237d08dab7eed10878b7144db8c5bcd882d0e8b7` | 66793 字节，`c09d148b47d8648b14b16250d8d0605ef162a5ea7b979bdfe922509af44363b5` |

local-4 的其余三份日志没有本机用户的路径，按原样提交。

修复之前，旧 HEAD `a6d20af` 上常规 CI 的材料，见 [wp2.5-c9-b159-ci](../wp2.5-c9-b159-ci/README.md)。
