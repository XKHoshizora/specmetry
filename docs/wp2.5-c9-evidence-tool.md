# WP2.5 第三批：C-9 限定取证工具第一阶段的实现记录

> 状态：**第一阶段实现记录（test-only 的独立模块；不合并，不进行正式取证）**（2026-11-14，review-resolution §190）。审查 147 为技术 NO-GO（B-147-1 ~ 4）；定向修复在 PR #56 内进行（§191），待修复之后由 Review 148 复审。审查 148 关闭 B-147-2、B-147-3，B-147-1 尚余 R-a／R-b／R-c（R-a 与 B-147-4 共用），只授权这三个接点的定向修复（§192）；修复见 §9（已修复，待 Review 149 复审）。第一阶段旧测试 `TestWriterExpiresMidway` 的最小修正另经 §193 授权，见 §9.7，与 §192 的修复一起待 Review 149 复审。审查 149 关闭 R-a、R-b 与 B-147-4，认可该测试修正，B-147-1 只余 R-c/P，只授权它的修复（§194）；修复见 §10（R-c/P 已修复，待 Review 150 独立复审）。审查 150 认定 R-c/P、R-c 与 B-147-1 在受审的第一阶段范围内关闭，第一阶段技术 GO，负责人条件授权以 merge commit 合并 PR #56（§195；上文“不合并”是 §190 时的状态）；N-150-1 的覆盖描述已在 §10.2 更正，测试收尾留作后续事项，见 §10.6。真实调用、正式取证与第三批的生产实施仍未授权。PR #56 已合并为 `cd44f67`（§196）；N-150-1 在独立分支上处理，见 §11（待独立复审）；审查 151 为 NO-GO（B-151-1，测试侧），只授权测试侧的修复（§197）；修复见 §12（B-151-1 已修复，N-150-1 与 N-151-1 已处理，待 Review 152 独立复审）。审查 152 关闭 B-151-1，N-151-1 完成，N-150-1 在原 37 项／49 个实例的限定范围内关闭；新增的到期对照有独立的阻塞 B-152-1，只授权它的测试侧修复与 N-152-1 的精化（§198）；修复见 §13（B-152-1 已修复，N-152-1 已精化，待 Review 153 独立复审）。审查 153 认定 B-152-1 关闭、N-152-1 完成，B-151-1、N-151-1 与限定范围的 N-150-1 保持关闭，PR #57 技术 GO；负责人条件授权以 merge commit 合并 PR #57（§199；上文“待 Review 153 独立复审”是 §198 时的状态），见 §13.7。之后：PR #57 已合并为 `09e81ee`；第二阶段的限定实施与测试获授权，记录见 [第二阶段记录](wp2.5-c9-evidence-phase2.md)（§200）；本文第一阶段的内容不变。第二阶段已实施（§201）：LC-9 由占位改为 20 个变体；第一阶段的 `internal/collect/guard.go` 增加 `LookPath` 原始结果的记录（规则不变），`internal/chain/walkthrough_test.go` 的 `manifestCloseLate` 补上一项测试前提，`TestJobPhase1IsInvalid` 改为 `TestJobEveryControl`；见第二阶段记录 §9.2。按审查 154、155 的修复同样不改第一阶段的内容（§202 ~ §206；第二阶段记录 §10 ~ §12）。之后，首次正式取证的准备在 `c9-evidence.yml` 中加入 Windows 的 PATH 安排（F-1）与身份的打印，见 §2.8 末尾（§207；按 Review 157 精化，§208、§209；按 Review 158 收尾，§210、§211）。Review 159 确认 step 5 的包身份问题 B-159-1 为工具实现缺陷；定向修复的登记见 §14（review-resolution §214、§215），写代码之前提交。修复已实施，回归先行与预测一致，本机验证全部通过，结果见 §14.6 ~ §14.11（§216）；已修复，待独立复审。Review 160 为修复技术 NO-GO：B-159-1 的主因已修复，残余阻塞 B-159-1-R（非标准库导入方截断同一条边的其余核对）尚未关闭，N-160-1 非阻塞；B-159-1-R 与 N-160-1 的定向修复登记见 §15（§217），写代码之前提交。修复已实施，回归先行与预测一致，本机验证全部通过，结果见 §15.6 ~ §15.10（§218）；B-159-1-R 已修复，待 Review 161 独立复审。
>
> - 依据：[限定取证计划](wp2.5-c9-limited-evidence-plan.md)（PR #55 合并为 `9137279`），[G-4 方法记录](wp2.5-c9-exception-identity-method.md)，[实施计划](wp2.5-implementation-plan.md) §12.9 ~ §12.14，[决策稿](wp2.5-c9-dependency-exception-draft.md) §2.3、§2.7。
> - 本文写定计划 §8.1 要求在实现中固定、在固定实现的审查中核对的事项，并逐项列出没有实现、没有执行与依赖 E-10 (ii) 的部分。
> - **E-10 (ii) 没有确认：真实调用都停止。** 工具中只有进程内的假调用者，以及一个不启动任何进程的停止调用者。本文中的任何测试结果都不是正式 LC 对照的运行证据，也不是真实输入上的取证结果。
> - 不宣布任何 G 项满足，不批准例外清单，不开始第三批的生产实施。路径 1、T-1、L-b1a 保持；H-1 未采纳，原链接方法继续停止。

## 1. 范围

| 计划中的部分（§4.3） | 本阶段 | 位置 |
|---|---|---|
| 输入解析：go.sum（I-1）、第 1 种调用的 JSON、上下文文本 v1、第 3 种调用的 JSON 流（§3.1 ~ §3.4 的第 1 ~ 4 步） | 实现 | `internal/decode` |
| T2 的常量与绑定（LC-10）、三种调用的参数与工具设定的环境 | 实现 | `internal/spec` |
| 路径与版本的守卫 A1-a、A1-c（§12.14 第 1 条） | 实现（读取不执行候选） | `internal/collect/guard.go` |
| 阶段 A、B 的检查，闭包，I-2、I-3 | 实现 | `internal/collect` |
| I-4（Hash1）、受控读取 I-5 与 `ReadDir` 视图 | 实现 | `internal/modsnap` |
| 条件差异检查第 1 ~ 5 步（含 `web/embed.go` 的四项核对） | 实现 | `internal/cond` |
| 装载与类型检查（§12.10 装载第 1 ~ 9 步）、词法预筛、对象引用扫描、X1 / X4 与信号实参的诊断、I-6 (d)、I-7、表的自检 | 实现 | `internal/typecheck` |
| 与静态候选的对照 K、LQ-6 的观察包 | 实现 | `internal/collect/b5.go` |
| 原始记录、派生记录、记录链（写者、诊断任务、截止复核、到期锁存、截止资格、父端的最后消费）、manifest | 实现 | `internal/collect/record.go`、`internal/chain` |
| 三个证据域、外层的判定、四种结论与退出状态 | 实现 | `internal/controls`、`internal/verdict`、`internal/job` |
| 对照 LC-2 ~ LC-8 的夹具与完整预期；LC-1、LC-10 | 实现 | `internal/controls`、`internal/job` |
| 集成接线：`TestMain`、唯一的测试函数、收尾 | 实现 | `internal/job`、`run`（带构建标签） |
| workflow | 只编写，供审查 | `.github/workflows/c9-evidence.yml` |
| §12.14 第 3 ~ 13 条的工具控制协议（管道、回收、pidfd、终止） | **不实现**（真实调用停止） | — |
| LC-9（伪工具） | **不实现**；记为“适用而未执行”，即不命中 | `internal/controls/lc5.go` 的 `LC9` |
| B′、规范表示、批准登记、C 的匹配；仓库代码的规则 | 不实现（LE-9） | — |

## 2. 计划 §8.1 的事项

### 2.1 模块、依赖、导入闭包与工具链（LE-2）

- 模块 `github.com/XKHoshizora/specmetry/prototype/c9evidence`，`go 1.27`，**没有** `toolchain` 行。
- `require golang.org/x/mod v0.42.0`，没有其他 `require`。
- `go.sum` 恰好两行，都是根模块 `go.sum` 中已有的行（第 42、43 行）：
  - `golang.org/x/mod v0.42.0 h1:ICeL3t2L30ljSPHHxDnR4fqVcBt/zR2zJAb9juavmQg=`
  - `golang.org/x/mod v0.42.0/go.mod h1:u5fzIrRInkL8MaO1cbRkUHT64v303YIT5KEqpNr7jRs=`
- `go.sum` 由固定工具链的 `go mod tidy`（`GOPROXY=off`，只用本机缓存）生成。没有出现新的模块或新的行。
- 实际的导入闭包：标准库，加上 `golang.org/x/mod/sumdb/dirhash`（以固定工具链对工具模块自身执行 `go list -deps` 取得，没有对 R 调用）。
- `golang.org/x/sys` v0.49.0 已获采纳（LE-2），但它只用于 §12.14 的 pidfd。本阶段没有控制协议，所以不导入它，`go.mod` 中也没有它。
- `Hash1` 只消费已经读取的内存字节（`internal/modsnap/hash1.go`）：I-4 先逐个打开、读到 EOF、关闭并保存真实的关闭结果，然后才以名字列表调用 `dirhash.Hash1`，它的打开函数只交出内存中的字节。
- 工具链：本地以负责人决定下载的 go1.27.3 编译与测试（§190 的工具链补充决定；`bin/go.exe` 的 SHA-256 `83b7ba66…999d`），一律以 `GOTOOLCHAIN=local GOPROXY=off GOWORK=off GOFLAGS=` 直接执行这一份 `go.exe`。

### 2.2 R 与工具目录的接线（§4.2）

- R 由 workflow 以环境变量 `C9EVIDENCE_R` 显式给出（`${{ github.workspace }}`）。工具要求它是**整洁的绝对路径**，不从测试的工作目录推断；否则 R 域只记“没有给出 R”，结论不能是 3 或 4（`internal/job/job.go` 的 `runR`）。
- 对 R 的核对：
  - A4 读 `R/go.sum` 与 `R/go.mod`，都是一次读入，保留真实的关闭结果；`go.mod` 只记录身份；
  - A5 对 `R/vendor`、`R/go.work` 做 `Lstat`；
  - B3 要求主模块包的 `Module.Path` 等于 `github.com/XKHoshizora/specmetry`、`Module.Dir` 等于 R（按 `filepath.Clean` 之后的字符串比较，不区分大小写的放宽与符号链接的解析都不做）。
- 三种调用的 `CallSpec`：
  - 可执行文件是 A1-a 核对过的候选的绝对路径；
  - 参数是 `spec.Args` 的原样数组，T2 是其中一个元素；
  - `Cmd.Dir` 为 R；
  - 工具设定的环境只有七个变量：`GOOS`、`GOARCH`、`CGO_ENABLED=0`、`GOFLAGS=`、`GOWORK=off`、`GOTOOLCHAIN=local`、`GOPROXY=off`，原始记录只记它们。
- 记录目录由 `C9EVIDENCE_RECORDS` 给出（`${{ runner.temp }}/c9evidence-records`），运行之前不存在，由写者以 `Mkdir` 建立。
- 独立模块只负责工具自己的构建与测试；它的单元测试从不以 R 运行采集。

### 2.3 实际的消费者（N-143-1）

- `cond.NewContext` 对每个条件与来源只构造**一个** `build.Context`：同一个值既交给 `MatchFile`，也生成派生记录 `ContextRecord`（`GOOS`、`GOARCH`、`CgoEnabled`、`BuildTags`、`ToolTags`、`ReleaseTags`、`Compiler` 与第 2 种调用标准输出的 SHA-256）。
- `OpenFile` 与 `ReadDir` 都由受控读取提供，不回退到 `os.Open` 或 `os.ReadDir`。标准库与仓库的目录没有内容核对，由记录读取的 `Plain` 提供，`OpenFile` 只接受该目录的直接文件。
- 对标签敏感的夹具：`internal/cond/cond_test.go` 的 `TestThirdPartyAndStd`。带 `//go:build amd64.v2` 的文件在宿主默认的 `ToolTags` 下与在含 `amd64.v2` 的 `ToolTags` 下分类不同，第 1 步的一致性核对能发现这一差异。它只是单元测试，不是正式对照；要不要把它加入 LC-6，交固定实现的审查决定（不改变正式对照的数量）。
- 这些都不认证 cmd/go 的视图（G4-Q10 不变）。

### 2.4 Unix 上参数传递的固定源码路径（§1.2 第 2 项）

**没有核对**。真实调用者没有实现，参数不会到达任何进程。Windows 与 Unix 上 T2 作为一个参数的传递，都留待真实调用者的实现与审查。

### 2.5 对照的夹具、完整预期与适用表

完整预期写在工具的代码中，与被测代码分开。规范的行是 `<检查> <状态>`，以及每条失败一行的 `<检查> fail <J> <项> <类型> <来源>[#序号] @ <站点>`，次数由相同的行数表示（按 Review 147 的 B-147-4 加入站点）。站点中的夹具临时目录写作 `<fx>`、本配置写作 `<cfg>`，其余原样；只有失败的细节文字不参加比较。规范行由结构化的被测实例生成，不过滤任何失败；被测实例本身另外完整保存（§7.4）。外层只在被测实例进入终态之后判定，规则见 `internal/controls/controls.go` 的 `Judge`：

- 有进入记录，结果与完整预期逐行相同，外层的准备与清理都成功 → **命中**；
- 没有进入记录、结果有任何不同（包括多出的真实错误）、准备失败，或适用而没有执行 → **不命中**；
- 实例没有进入终态，或外层的清理失败或未知 → **未决**；
- 适用表中预先写定的平台 → **不适用**。

| 对照 | 变体 | 夹具与预期的来源 |
|---|---|---|
| LC-2 | 改一个字节；多一个文件；含一个符号链接 | 夹具模块 `example.com/lc2`。go.sum 的 h1，与两个改动内容应得的 h1，都在工具之外按 Hash1 的定义独立计算（`lc23.go` 的常量）。预期分别为 J-4（并记下应得的 h1）、J-4、J-2（不计算 h1） |
| LC-3 | 名字不在 M 中；重新读取得到不同的字节；句柄不是普通文件；真实 `Close` 成功之后注入 | J-4、J-4、J-2，以及 J-1（来源为注入 #1，另记“注入单独保存 #1”）。真实 `Close` 失败时不注入（V-29；单元测试另有反向的用例） |
| LC-4 | 77 个字节变体（`decode.LC4Variants`） | 每个变体写定成功（附逐字段的解码值）或失败（J-3、错误种类与解码器停下的位置 `At` 作为站点）；变体清单见 `internal/decode/variants.go` |
| LC-5 | 计划 §5.3 的八个用例 | 夹具 R_f 与 Q；Q 的 h1 独立计算。投影按 §5.3 的表逐项生成，并比较三种调用的次数、“第 3 种调用失败时没有来自它的派生记录”，以及实例记录的来源链能否解析（`provenance ok`，§7.4）（`lc5.go`） |
| LC-6 | 健康；加入带 `exec.Command(...).Run()` 的 `!nowebui` 文件；加入 `//go:build cgo` 的文件 | 夹具主模块 `example.com/lc6`，例外清单为空集；后两项只在第 2 步失败（J-3，“生产变体专有的文件不在例外清单中”） |
| LC-7 | 对象扫描 | 夹具包加上自写的标准库存根（不读取真实的 GOROOT）。五种写法各一个发现，行与列在工具之外由文本检索独立计算；接口派发没有发现；信号实参的分类按 GOOS 写定（linux 上 `syscall.Signal(0x11)` 是“常量 SIGCHLD”，darwin、windows 上是“其他常量”） |
| LC-8 | `W` 之后开始工作单元；`W` 之后才发布的成功结果 | 前者：准入拒绝（J-1，来源为预算），配置的全部检查未评估；后者：第 3 种调用以退出 0 结束而发布在 `W` 之后 → A3 为 J-1，B、S、K 未评估 |
| LC-9 | 控制协议（伪工具） | **未实现**：适用而未执行，即不命中 |

- **适用表**：全部对照在三个平台上都是“适用”，没有写“不适用”的平台。LC-2 的符号链接变体在 Windows 上同样适用：不能创建链接是准备失败，判为不命中（计划 §5.6 第 4 项），不改写为不适用。本机（Windows，没有创建符号链接的权限）上这一变体就是这样；GitHub 的 Windows runner 能否创建，没有取证。
- **LC-1**（R 记录上的正对照）：在 R 的每个配置中，B4 应检查的每个闭包模块（`Result.Modules`，不论快照是否产生）都算出了 h1，即为命中；h1 与 go.sum 不等是 R 的 J-4，不算不命中；闭包未知、有模块没有算出 h1，或结果在 `W` 之后才发布时为未决，并逐项列出（按 Review 147 的 N-147-1 修正，§7.5）。这是对计划 LC-1 一行的实现解释，**提请审查**。
- **LC-10**：`TestMain` 开始时核对 T2 的 688 字节与 SHA-256，写入原始记录 `identity/T2`；不符为第 1 级。

### 2.6 三个域的登记与持有；被测实例的到期点（§5.4）

- **R**：每个配置一个 `collect.Result`，持有检查的登记表、调用记录、I-4 的快照与受控读取，直到进程结束。预算的准入拒绝按配置归入 R 的失败。
- **F**：每个变体一个被测实例，带自己的检查登记表与记录。需要时钟的实例（LC-5、LC-8）使用自己的假时钟，由它给出到期点，不占用包的 `D`。作业在内存中持有每个变体的判定与结构化的实例（`FRecord`），并把它们连同发布的时刻与及时资格写入 `controls.jsonl`（§7.4）。
- **O**：外层的每一次准备与清理都在开始之前经外层登记表准入（准备以 `W` 为截止，清理以 `D` 为截止；Review 148 的 R-c，§9.3；准备与修改的每一个外部文件调用各自准入，Review 149 的 R-c/P，§10）：准入的操作登记为 pending，在锁外执行，最后发布真实的结果；被拒绝的操作登记为 refused，什么也不启动。外层创建的目录由作业持有，直到清理确认移除。快照点等待全部操作进入终态。

### 2.7 记录与收尾（§6.4）

- **文件**：`raw.jsonl`、`derived.jsonl`、`controls.jsonl`、`closeout.jsonl`，加上 `manifest.txt`。
  - 每个记录文件的第一行是 `{"c9evidence":"<名字>","version":1}`；
  - 记录项是一个 JSON 对象一行，UTF-8、LF；
  - `manifest.txt` 每个记录文件一行 `<名字> <字节数> <SHA-256>`，按名字排序。
- **记录项**：
  - 原始记录有：工具链（守卫的值）、每次调用（参数数组、工具设定的环境、工作目录、两路输出与它们的 SHA-256、退出状态、时刻、控制的失败与注入）、`R/go.sum` 与 `R/go.mod` 的身份、每个模块的 M（名字、字节数、SHA-256、关闭结果）与 h1、T2 的绑定、运行的身份（`GITHUB_SHA`、`GITHUB_REF`、`GITHUB_WORKFLOW_REF`、`GITHUB_WORKFLOW_SHA`、`RUNNER_OS`、`RUNNER_ARCH`）。
  - 派生记录有：闭包、交给 `MatchFile` 的 `Context`、受控读取的消费记录、发现与诊断、与候选的对照、每个配置全部检查的结果与进入记录。
  - 派生记录写明父记录的名称与 SHA-256，只追加：闭包绑定第 3 种调用；`Context` 绑定第 2 种调用；消费记录绑定第 3 种调用与本配置的全部 I-4；发现绑定消费记录与第 3 种调用；对照绑定发现；配置的检查记录绑定以上全部与仓库文件、工具链。由工作任务的最后一个单元以 `collect.VerifyProvenance` 核对，收尾只消费它发布的结果与覆盖范围（Review 148 的 R-a，§9.1）；缺失或错误的关联是工具缺陷（第 1 级），不因 manifest 完整而得到有效结论（Review 147 的 B-147-4，§7.4）。
  - 记录不含第三方源码的字节。
- **封口**：父端在快照点、在同一次锁下，追加收尾记录项（暂定结论与原因）并封口；写者只写到封口为止，封口之后到达的记录项留在内存中（`chain.Log`）。写者与诊断任务自己的发布（字节数、哈希、资格、终态）不是记录项。
- **诊断行**：都以 `c9evidence: ` 开头，依次为：
  1. `provisional <n> <名字>`；
  2. 失败与未决的计数和逐条；
  3. 写者成功时：每个文件的 `record <名字> <字节数> <SHA-256>`、`manifest manifest.txt <字节数> <SHA-256>`，最后是终结行 `end manifest-sha256 <SHA-256> provisional <n> <名字>`；
  4. 写者失败时：它发布的错误，没有终结行。
- **截止**：写者与诊断任务在每一次建立、写入或关闭之前，都在外层登记表的锁下复核截止；资格在发布的同一次锁下确定（锁存未置且时刻早于 `D` 为及时，否则为晚到并置锁存）；父端的最后消费按第 5 步的唯一顺序 (a)/(b)/(c) 处理（`internal/chain/closeout.go`）。
- **由记录链自身降低暂定结论**（只降不升，原因记在收尾记录项的 `caps` 中，并作为失败行写出）：
  - 降为 1：`m.Run` 非零、日志或登记表的缺陷；
  - 降为 2：快照点上仍有记录没有进入终态、有外层操作没有成功（被拒绝准入的也算，§9.3）、写者已经发布错误或非成功的终态。
- **退出状态**：最终结论为 3 或 4 时为 0，否则为 1（LE-10）。`TestMain` 只以收尾的返回值调用 `os.Exit`。配置本身不完整（例如没有给出记录目录）时以 2 退出，这时没有任何证据。

### 2.8 workflow（§6.3、§9.1）

`.github/workflows/c9-evidence.yml`：

- **触发**：只在推送 `evidence/c9-run-1` 时运行，没有 `pull_request`、`workflow_dispatch` 或 `schedule`；不设 `paths` 过滤。
- **基本设置**：`permissions: contents: read`；`concurrency` 按分支分组，不取消进行中的运行；三个 runner 的矩阵，`fail-fast: false`；`timeout-minutes: 20` 只是外层兜底。
- **步骤**：
  1. 检出（`actions/checkout@v7.0.1`）；
  2. `actions/setup-go@v7.0.0`，`go-version: 1.27.3`，`cache: false`；作业环境 `GOTOOLCHAIN=local`；
  3. 核对 HEAD 等于 `GITHUB_SHA`、工作区干净，打印 HEAD、树、`GITHUB_WORKFLOW_REF`、`GITHUB_WORKFLOW_SHA` 与 `go version`；
  4. LE-4 的 `go mod download`，打印 `go.mod`、`go.sum` 的 blob，并再次核对工作区干净；
  5. 在 `prototype/c9evidence` 运行 `go test -tags c9evidence_run -count=1 -v ./run/`，以 `C9EVIDENCE_R`、`C9EVIDENCE_RECORDS` 传入 R 与记录目录；
  6. `if: always()` 上传记录目录（`actions/upload-artifact@v7.0.2`，保存 90 天）。
- 运行分支不存在，本阶段不建立也不推送它。常规 `ci.yml` 没有改动。根模块的 `./...` 不包含这个模块，所以常规 CI 不运行它的测试。
- **之后的变化**（review-resolution §207、§209、§211；首次正式取证的准备，PR #59；Review 158 为限定技术 GO）。上面第 1 ~ 6 步是第一阶段的写法；之后：
  - 身份步骤另外打印工具模块的子树、workflow 的 blob、`GITHUB_REF`，以及 PATH 上的 `go` 与它的 SHA-256。身份、LE-4 与 Collect 中的每个读取都在 `echo` 之外取得并检查（Review 157 的 N-157-2）：查询非零即步骤失败；身份、路径与 blob 还须非空；工作区状态只在 `git status` 查询成功且输出为空时才表示干净（Review 158 的 N-158-3）。这只规定检查的顺序，不是步骤日志的原子提交：之后的失败（例如 `go version` 或哈希）之前已打印的行仍留在日志中，步骤照样失败；
  - LE-4 之后新增只在 Windows 上运行的 PATH 安排（F-1）：junction 的目标的 `bin` 放到 PATH 最前；目标须唯一、非空，并且是完整的绝对路径（`IsPathFullyQualified`，Review 157 的 N-157-1），两份 `go.exe` 的 SHA-256 须相同，否则步骤失败。哈希相同只说明两次读到的字节相同，不证明安装的来源或 GOROOT 的其余内容；
  - Collect 在 `go test` 之前打印 PATH 上的 `go` 与 `go version`；
  - 头部注释改为第二阶段之后的状态。触发、权限、矩阵、外层期限、LE-4 与 artifact 都不变。

## 3. 实现中的解释与选择（提请审查）

| # | 事项 | 实现的处理 |
|---|---|---|
| 1 | I-4 中名字含 LF 的类别（方法记录只写“即失败”） | 记 J-2（来源异常），这一模块不计算 h1 |
| 2 | 条件差异检查第 4 步中生产变体专有文件导入 `"C"` | 不计为“非标准库的导入”；这样的文件已在第 2 步失败 |
| 3 | `//go:build` 出现在已闭合的 `/* */` 之后 | 与固定的 `go/build` `parseFileHeader` 一致：写在**下一行**时仍然接受；与块注释写在**同一行**（`/* x */ //go:build a`）时只是该注释行的余下部分，不接受（按 Review 147 §4 第 3 项精化；`cond`、`typecheck` 两处各有用例） |
| 4 | I-7 的约束行 | 保留该行原样的字节，只去掉行尾的 LF 与 CR（`go/build` 内部比较的是去掉首尾空白的行） |
| 5 | I-6 (c)：候选是否都经判断 | 分类时记下交给 `MatchFile` 的每个候选（`Judged`），与 H 记录中该目录的候选逐项比较；被文件名规则排除的候选由 `MatchFile` 自己判断，不另读文件头 |
| 6 | B4 中有的模块因 I-2 / I-3 不成立而没有评估 | 任一模块失败即 B4 失败；否则有未评估的模块即 B4 未评估 |
| 7 | `R/go.mod` 的读取错误 | 记入 A4 的 J-1（与 `go.sum` 同为 R 的输入读取） |
| 8 | K 的结果 | 比较已进行即 K 成立；与候选是否一致另记为 `consistent` 与差异清单，结论 3 由它推出（不一致不是 J 类） |
| 9 | LQ-6 | 发现位于候选之外的包，或闭包中出现决策稿 §2.7 列出的包（`spec.WatchPackages`），都记为差异 |
| 10 | 类型检查的工具链版本 | 以完整的 `GOVERSION`（`go1.27.3`）比较模块的语言版本是否高于工具链，与 cmd/go 的做法相同 |
| 11 | 前提不成立的包 | 它与所有（传递地）导入它的包都不交给类型检查，记为未评估，不记为导入失败（`collect/tcadapter.go`） |
| 12 | 表中对象在它的行没有列出的平台上被引用 | 扫描失败（J-3），不丢弃这一引用 |
| 13 | 泛型类型的方法作为调用方 | 写作 `(*pkg.T).M`，不带类型实参；对表中对象与全部候选，与 `FullName` 相同 |
| 14 | 第 3 种调用输出零字节或只有空白 | 解码失败（J-3），不当作“没有包” |
| 15 | 最后一次写入在 `D` 之后才发布 | 诊断任务的终态仍是“完成”，但资格为晚到，最终结论为 2（§6.6 情形 4）；还有写入要做时则走到期出口（情形 5） |
| 16 | LC-1 的判定 | 见 §2.5；按 Review 147 的 N-147-1 改为以应检查的模块集合判定（§7.5） |

## 4. 测试与结果（第一阶段提交 `84c7718` 时；按 Review 147 修复之后的结果见 §7.7，按 Review 148 修复之后的结果见 §9.6）

- **命令**（在 `prototype/c9evidence`）：`GOTOOLCHAIN=local GOPROXY=off GOWORK=off GOFLAGS= <go1.27.3 的 go.exe> test -count=1 -v ./...`；另有 `vet ./...`、`vet -tags c9evidence_run ./...`、对 linux、darwin、windows 三个 GOOS（amd64 与 arm64）的交叉 `vet`、`test -tags c9evidence_run -c ./run/`（只编译正式入口）、`gofmt -l`、`mod verify`。
- **结果**（2026-11-14，Windows 本机，go1.27.3 windows/amd64）：
  - 12 个包中 11 个有测试，全部 ok；顶层测试 128 个通过、0 个失败，子测试 268 个通过。
  - 跳过 1 个：`TestTakeNegatives/symbolic_link`，本机没有创建符号链接的权限。
  - vet、交叉 vet 与 gofmt 都干净，正式入口可以编译，`mod verify` 为 all modules verified。
- **各包的覆盖要点**：
  - `decode`：77 个 LC-4 变体与各种严格解码的拒绝；
  - `chain`：§6.6 的七个情形与五种状态表的每一行、半构造、各种写入与关闭的失败、封口之后持续追加、恰好在 `D` 的资格为晚到、晚到的成功不恢复结论；
  - `typecheck`：LC-7 的形式、`unsafe`、`"C"`、`ImportMap`、环、类型错误、语言版本、裁剪函数体、I-6 (d)、I-7、准入、表的自检；
  - `modsnap`：Hash1 与独立计算的 h1 相同、I-4 与受控读取的负向用例、真实关闭错误不被注入掩盖；
  - `cond`：五步与例外的四项核对、对标签敏感的分类；
  - `controls`：LC-2 ~ LC-8 的全部变体判为命中（符号链接一项在本机按设计判为不命中），LC-9 为不命中；
  - `job`：健康时最终结论为 4、退出 0，manifest 与终结行一致；包含 LC-9 时为无效；停止调用者时为未完成；没有 R、`m.Run` 非零、两个域没有运行、T2 不符，各按预期判定。
- **这些都不是**：正式的 LC 对照运行；真实输入上的取证；在 Linux 或 macOS 上的运行（只在 Windows 本机运行过，另两种 GOOS 只做了交叉 `vet`）；`-race` 的检查（本机不可用）。

## 5. 没有实现、没有执行，或依赖 E-10 (ii) 的部分

| 事项 | 状态 | 前提 |
|---|---|---|
| 真实调用者与 §12.14 第 3 ~ 13 条的控制协议（登记先于运行、描述符的责任、唯一的回收者、到期与终止、pidfd 的状态机、成功的判据、`D` 的出口中与工具子进程有关的部分） | 没有实现。停止调用者对每次调用都发布“真实调用已停止（E-10 (ii) 未确认）”，记 J-1 | E-10 (ii) 的确认；实现时导入 `golang.org/x/sys` v0.49.0 |
| LC-9 与平台控制（Linux 的 pidfd、Windows 的进程句柄、darwin 不发终止） | 没有实现，也没有执行；每次正式运行都因此为“无效” | LE-5 ① 伪工具的授权，以及上一项 |
| T2 作为一个参数传到 `go`（Windows 的命令行拼接与拆分，Unix 的参数数组） | 没有核对，也没有运行 | 真实调用者 |
| 真实输入的兼容性：CI 上 `go env`、`go list` 的实际输出与省略，真实模块缓存的内容与类型，真实 GOROOT 的标准库装载与类型检查，三个平台的路径表示（I-3） | 没有执行。解码与核对只经字节夹具与假调用者验证 | 运行的授权（以 E-10 (ii) 为前提）；LE-5 ② 夹具上真实 `go` 调用的授权 |
| 120 秒预算、耗时与内存（LQ-8、G4-Q7） | 没有测量 | 运行 |
| LC-1 在真实记录上的正对照；LC-2 的符号链接在 GitHub runner 上能否创建 | 没有执行 | 运行 |
| 记录目录、artifact 与 §6.5 的完整条件在三个 runner 上的表现；`GITHUB_SHA` 与授权写定的 C、T 的核对 | 没有执行 | 运行 |
| `-race` 下的数据竞争检查 | 没有执行（本机不可用） | Linux 上的运行或另行安排 |

## 6. 下一阶段最少须决定的事项

1. **E-10 (ii)**：是否对实际的三种调用确认“不产生后代”的限定前提，以及是否接受“清理未知即失败（未完成）、如实报告、不作补救”与工具进程可能残留的代价（计划 §10.2）。不确认时，真实调用者与控制协议都不能实现到可以运行。
2. **LE-5 ① 与 ②**：是否允许伪工具（测试二进制的再执行，用于 LC-9 与控制协议的测试），以及是否允许在夹具上进行真实的 `go` 调用（以第 1 项为前提）。
3. 在前两项之后，是否授权实现 §12.14 的控制协议（它须导入 `golang.org/x/sys`）。
4. 本实现记录与固定代码点的独立审查，包括第 3 节列出的解释，以及对标签敏感的夹具是否加入 LC-6。
5. N2 的两项（LE-4 与 G4-Q9 的模块缓存准备；声明的范围），以及运行的授权（写定 C 与 T），都在之后。

## 7. 按 Review 147 的定向修复（§191；Review 148：B-147-2、B-147-3 关闭，B-147-1 尚余三个接点，见 §9）

Review 147 对第一阶段实现为技术 NO-GO（B-147-1 ~ 4）。负责人只授权在 PR #56 内做这四项的定向修复与适用回归，以及 N-147-1 ~ 3 与两处措辞的精化（review-resolution §191）。以下只说明修了什么、由哪些回归覆盖、跑出了什么；阻塞是否关闭由 Review 148 裁定。Review 148 的裁定登记在 review-resolution §192；本节保留修复当时的记录（只按 §192 第 6 项做了措辞的精化），之后的修改见 §9。

### 7.1 B-147-1：父端脱离未返回的分析

- **位置**：`internal/job/job.go` 的 `RunDomains`、`runWork`、`WorkRecord`、`publishVariant`、`runR` 与 `copyState`。
- **修改**：
  - 测试函数调用的 `RunDomains` 先在作业的锁下登记工作任务（`WorkRecord`，状态 registered），再启动它；工作任务在自己的 goroutine 中依次运行 F 域与 R 域。
  - 父端（测试 goroutine）只等工作任务发布“完成”，或时钟到 `W`，取先到的一个。`W` 先到时，父端记下“放弃等待”并返回，所以 `m.Run` 会返回，既有的收尾与 `D` 出口都可以到达。解析器与 `types.Checker` 不被中断，预算不延长，也不依赖 `go test` 或 workflow 的外层超时。
  - 到期之后：工作任务之后的每个单元都被准入拒绝（`W` 之后不准入）；未完成的单元、输入与晚到的结果由作业继续持有，直到进程结束。
  - 每个 F、R 结果在发布的那一次锁下确定及时资格：早于 `W` 而且父端仍在等待，才是及时的。已准入不等于及时：在 `W` 之前准入、在 `W` 之后才发布的结果是晚到的。晚到的命中按未决处理，晚到的配置结果另记一条 J-1（“在 `W` 或之后发布”）；晚到的成功不恢复有效性，真实错误照样保存。
  - 收尾的快照点把未完成的工作任务当作未进入终态（记录链因此把暂定结论降为 2），并写明放弃等待时正在进行的单元。
- **回归**（都经过 `RunDomains` → `Finish` 的实际接线；进程内假调用者、可控时钟与受控阻塞；每个等待都有自己的有界失败出口，阻塞由 `t.Cleanup` 释放；不启动 helper 子进程）：
  - `TestB1471ParentLeavesAStuckAnalysisAtW`：类型检查已准入而一直不返回，时钟到 `W` 时 `RunDomains` 返回，`Finish` 给出非 3、4 的结论。
  - `TestB1471LastUnitCompletesAfterW`：最后一个分析单元在 `W` 之后才返回健康的结果，配置结果记为晚到，结论不是 3 或 4。
  - `TestB1471HealthyTimely`：全部及时完成，结论为 4，工作任务与每个配置都是及时的。
  - `TestB1471RealErrorAfterTheParentStopped`：父端在 `W` 结束等待并作出结论（不是 3 或 4）之后，工作任务才发布真实错误；这个错误作为不及时的结果保留在 R 的记录中，工作任务记为放弃等待、不及时。
  - `TestB1471DExitReachable`：分析与诊断输出都卡住，`Finish` 仍在 `D` 经到期出口返回。

### 7.2 B-147-2：manifest 的持续持有

- **位置**：`internal/chain/writer.go` 的 `Holding`、`writeManifest`、`closeAll`、`markCloseStarted`、`closedHolding`、`Held`。
- **修改**：
  - `Create` 一返回句柄，写者就持有这个对象（任务状态中的 `manifest`），并发布 `Holding{Holder: "writer"}`。
  - 发布的持有状态分开四件事：持有者、`Close` 是否启动、`Close` 的真实结果、是否确认释放（`Close` 返回 nil 才算）。
  - 正常路径只关闭一次；到期出口不启动 `Close`，句柄仍由写者持有；`Close` 出错时释放未知，不重复关闭，对象仍由写者持有。GC 与进程退出都不算确认释放。
  - 记录文件原来在 `Close` 出错之后会把句柄置空，按同一原则改为继续持有，并发布同样的持有状态。这是与 manifest 同一类的缺陷，修改范围只在写者之内。
- **回归**（沿真实的写者路径，以假文件系统阻塞或注入）：
  - `TestB1472ManifestCreateThenExpiry`：`Create` 在 `D` 之后返回，之后的决策点走到期出口；不写入，不关闭；对象由写者持有，`Create` 的结果（晚到）保留。
  - `TestB1472ManifestWriteThenExpiry`：`Write` 在 `D` 之后返回；不关闭；对象由写者持有，晚到的写入结果保留。
  - `TestB1472ManifestCloseFails`：`Close` 失败，恰好调用一次；释放未知，对象仍由写者持有，真实错误保留。
  - `TestB1472RecordCloseFailsKeepsTheHandle`：一个记录文件的 `Close` 失败，只有它仍被持有，其余文件确认释放。
  - `TestB1472NormalCloseReleases`：正常关闭一次，确认释放，写者不再持有任何句柄。

### 7.3 B-147-3：完整保存已经发生的错误

- **读取**：`internal/collect/guard.go` 的 `readClosed` 改为 `ReadWhole`，返回结构化的 `ReadResult`，分别保留打开、读取与真实 `Close` 的结果。两个实际的调用者都消费全部结果：守卫（`VERSION` 与候选可执行文件）把每个错误各记一条；A4（`R/go.sum`、`R/go.mod`）把每个错误各记一条 J-1，读取错误不再遮住关闭错误。
- **类型检查的提前出口**：`internal/typecheck/typecheck.go` 的 `markBudgetKeeping`。准入在包或文件处被拒绝时，先把这个包已经观察到的错误（导入环、语言版本、读取、解析、包名、约束行）保存为对应检查的结果，只把没有执行的检查标为“未评估：预算”。预算失败仍是报告中独立的 `Budget` 结果，不覆盖此前的真实失败；主分类的优先级不变。
- **回归**：
  - `TestB1473ReadAndCloseErrorsBothKeptByA4`、`TestB1473ReadAndCloseErrorsBothKeptByTheGuard`：读取与关闭同时失败，两个错误都在。
  - `TestB1473ParseErrorKeptWhenTheNextFileIsRefused`：a.go 有语法错误，处理 b.go 之前到期，`Load` 保留 a.go 的解析错误。
  - `TestB1473ConstraintErrorKeptWhenTheNextFileIsRefused`：a.go 有两条 `//go:build`，`Header` 保留这一错误。
  - `TestB1473VersionErrorKeptWhenAFileIsRefused`：已知的语言版本错误之后到期，`Load` 保留它。
  - `TestB1473BudgetOnlyHealthyControl`：健康的包在 b.go 之前到期，只有预算失败，各检查都是未评估。

### 7.4 B-147-4：来源链与结构化的对照记录

- **来源链**：
  - `collect.Result.Refs` 保存本配置的原始记录引用（仓库文件、工具链、三种调用、每个模块的 I-4）与派生记录的引用。
  - 每条派生记录绑定实际的父记录（§2.7）。
  - `collect.VerifyProvenance` 按追加的顺序核对：每条记录的引用等于它这一行的 SHA-256；每条派生记录至少有一个父项，每个父项都能解析为更早出现、SHA-256 相同的记录；父项属于同一个配置；各类派生记录都绑定了必要的父项。作业在收尾时对 R 的记录调用它（Review 148 的 R-a 之后改为工作任务的最后一个单元，收尾只消费发布的结果，见 §9.1），任何问题都是工具缺陷（第 1 级），manifest 完整也不能使结论有效。LC-5 的八个用例与 LC-8 的“W 之后的结果”实例也调用它，结果作为 `provenance ok` 一行进入完整预期（LC-8 的“W 之后的单元”在准入处被拒绝，它的完整预期不含这一行）。
- **F 域的结构化记录**：
  - `controls.Outcome` 携带 `Instance`：完整的检查结果（每条失败的站点、类型、来源、注入序号与细节）、进入记录、假调用者的调用、实例自己的记录行、准入拒绝，以及被测代码的其他原始结果（例如 I-4 的文件清单、受控读取的消费与注入、解码的输出、条件检查的各步、类型检查的完整输出）。
  - 规范行由它生成，保留站点；每条失败一行，不过滤。
  - 作业持有每个变体的 `FRecord`（判定、完整的 `Outcome` 与实例、发布的时刻与资格），并写入 `controls.jsonl`。
- **回归**：
  - `TestVerifyProvenanceHealthy`、`TestVerifyProvenanceRejects`：健康的来源链没有问题；父项缺失、摘要错误、引用另一个配置的记录、绑定了错误的调用、以更晚的记录为父项、行与引用不符，都被拒绝。
  - `TestB1474DerivedRecordsNameResolvableParents`：健康作业的 `derived.jsonl` 中，每条派生记录的父项都能逐项解析。
  - `TestB1474BrokenProvenanceIsInvalid`：加入一条没有父项的派生记录，作业的结论为无效。（Review 148 之后，这条记录是在核验之后追加的，按“核验之后追加的记录”记为缺陷，见 §9.1。）
  - `TestB1474OnlyTheSiteDiffersIsAMiss`：LC-4 的 `list.malformed` 与 `list.second-malformed` 同为 J-3、`call3-list`、`syntax`，只有解码器停下的位置不同（`$[0]`、`$[1]`）；以对方的期望判定为不命中，以自己的期望判定为命中。两条预期独立写在测试中。
  - `TestB1474SameClassAtTheWrongSiteIsAMiss`：以 LC5-19b 的期望判定 LC5-20a 的实例（同为 B1 的 J-2 不符），判为不命中。两者的检查（`B1/GOWORK`、`B1/GOFLAGS`）与站点都不同，所以它不能单独说明站点参加比较；只有站点不同的情形由上一项覆盖。
  - `TestB1474ExtraRealFailureIsNotFiltered`：夹具多出一个真实失败（同一检查、同一类别），它作为单独的一行出现，判为不命中。
  - `TestB1474InstanceKeepsWholeResults`、`TestB1474FRecordsKeepInstances`、`TestB1474ControlRecordsKeepSites`：实例保留真实的站点、细节、来源与注入序号，以及调用与记录；经过作业的接线之后仍然保留，并写入 `controls.jsonl`。
- **没有做的**：不保存源码全文，不增加新的密码学认证。快照之后才到达的记录，沿用原计划的保存边界：内存中持有，不保证写入记录文件。

### 7.5 非阻塞的精化

- **N-147-1**：`collect.Result.Modules` 记下 B4 应快照的每个闭包模块；LC-1 逐项核对它们是否都算出了 h1，并列出每个没有算出的模块（`TestN1471LC1UsesTheModulesToCheck`）。
- **N-147-2**：`TestN1472TargetTagsReachTheConsumer` 经真实的采集路径（假调用者）验证目标标签进入实际的消费者。主包有一个只由第 2 种调用的 `ToolTags` 才能满足的文件，三种组合的完整预期独立写定：标签存在且文件列出时成立；标签不在而文件列出时第 1 步失败；标签不在、文件也没有列出时成立。同时核对条件检查记录下来的 `Context` 带着第 2 种调用的标签。它只是单元或集成夹具，不扩大正式的 LC 清单。
- **N-147-3**：原始记录 `identity/run` 改为写入实际的 start、`W`、`D`，以及 `W`、`D` 相对 start 的偏移（`1m50s`、`2m0s`），与预算和收尾使用的值相同（`TestN1473WRecord`）。
- **第 3 项的措辞**：见 §3 第 3 项；`cond` 与 `typecheck` 各有同一行、下一行两种情形的用例。

### 7.6 修复之前的回归结果（如实记录）

| 日志（草稿目录 `s191/logs/`） | 被测代码 | 结果 |
|---|---|---|
| `pre-fix-regressions.log`（4515 字节，SHA-256 `089c92e3c6bafdfdb519edd20c644a495b1a4f388339e8f48732ae55b86024a9`） | HEAD `b44203e`（树 `04b64c8`），工作区只多出三个未跟踪的回归文件 | 8 项失败、1 项通过：类型检查的三项保留错误的回归失败，健康对照通过；A4 与守卫的两项失败；作业层的三项失败（其中 B-147-1 一项当时没有进入类型检查，见下行）。B-147-1 一项结束时，TempDir 的 `RemoveAll` 报 sharing violation（`closeout.jsonl` 仍被占用），那次夹具的收尾不是全部成功 |
| `pre-fix-B1471.log`（2114 字节，SHA-256 `99209fedcab6f129ccbce8a3256838fc87fc98e61def9f5c2ce24ddf136756f1`） | 同上，另加测试夹具的时钟修正（`controls.FixtureRepo` 接收作业的时钟） | 失败：分析卡住时 `RunDomains` 没有在 `W` 返回（10 秒有界出口触发之后释放阻塞）。结束时同样有 TempDir 的 sharing violation，那次夹具的收尾不是全部成功 |
| `pre-fix-site-only.log`（1237 字节，SHA-256 `5d5d8a6e1c463a8c9412497e9e38724d38a8569807e5111170b66468364a48f6`） | 第一阶段提交 `84c7718` 的工具模块（子树 `c26eb00c…`），以 `git archive` 导出到草稿目录，另加一个探针测试（SHA-256 `7b41aa71…d7d8`）；不在仓库的工作区中运行 | 失败：两个变体的预期都是 `decode fail J-3 call3-list syntax real`，交叉判定为命中（修复之前站点不参加比较） |

- 第一次运行时，B-147-1 的回归失败在“分析没有进入类型检查”：夹具调用者用的是真实时钟，作业用的是假时钟，调用被判为在 `W` 之后发布，停在 A1-b。这是测试夹具的缺陷，修正之后单独重跑，才按预期失败在缺陷本身。
- B-147-2 的回归与来源核验器的测试在修复之前**不能编译**：当时没有可以观察的持有状态，也没有核验器。它们只有修复之后的结果。
- 修复过程中，记录链的一项新回归在全量运行中失败过一次：它要求出口必须是到期出口 (b)，而时钟越过 `D` 之后，父端也可能先看到诊断任务发布的“到期停止”并按 (a) 消费，两者按五种状态表都得到 2。这是断言过窄，已改为接受这两个出口。放宽的只是出口：结论仍须为 2，并且仍断言写者终态为到期、晚到，到期之后没有关闭，manifest 由写者持有、没有启动关闭、未释放，`Create` 的结果保留，`Held()` 列出 manifest；`Write` 一例另断言晚到的写入结果保留（此前写成“只断言结论为 2”，不准确，按 Review 148 §7 更正）。修改之后这一组回归连续 30 次通过，全部 Review 147 回归连续 20 次通过（这两次重复运行在提交 `bf0a01c` 之前，没有留下日志）。
- 修复提交 `bf0a01c` 之后，核对实现记录时发现原有的错误站点回归同时改变了检查与站点，于是补了只有站点不同的回归，并更正原测试的注释（提交 `ec07dec`，只改测试文件）。它在修复之前的行为由上表最后一行记录。

### 7.7 修复之后的结果

| 日志 | 被测代码 | 结果 |
|---|---|---|
| `final-full-test.log`（43053 字节，SHA-256 `1f3ac1413d0ffd12896ec9c9eeade1ead9f3658935b7a1590cd94f675defd099`） | 提交 `ec07dec8aa5c56f00d861a6b2a07f0ff66cd9a39`（树 `1baced68…`，工具模块子树 `3b6b26dd…`）；测试前后工作区只有本文件未提交的修改，工具模块内没有修改 | `go test -count=1 -v ./...`：11 个有测试的包全部 ok；顶层测试 158 个通过、0 个失败；子测试 271 个通过、0 个失败；跳过 1 个（`TestTakeNegatives/symbolic_link`，本机没有创建符号链接的权限） |
| `final-static.log`（2771 字节，SHA-256 `e0546c77894c63b426db63cf26b3081ab56449ed437569aea8a9fd1b71462996`） | 同上 | `gofmt -l` 为空；`go vet ./...`、带 `c9evidence_run` 标签的 vet、linux / darwin / windows × amd64 / arm64 的交叉 vet、正式入口只编译、`go mod verify` 都成功；第三方导入闭包仍只有 `golang.org/x/mod/sumdb/dirhash` |
| `final-regress147-x20.log`（2136 字节，SHA-256 `bc53f6ce77c365e208b97ce24a2d547c2d1cba2c6d69bdefea636339b411793f`） | 同上 | `go test -count=20 -run 'B147\|N147\|VerifyProvenance\|ConstraintLineAfterABlockComment' ./...`：Review 147 的全部回归各重复 20 次，各包 ok（不带 `-v`，日志中只有包级结果）。其中 cond、decode、judge、modsnap、spec、verdict 六个包为 `[no tests to run]`，没有执行任何匹配的回归，不能计作执行了回归；有匹配回归的是 chain、collect、controls、job、typecheck 五个包 |
| `post-fix-full-test.log`（42748 字节，SHA-256 `f24e49842f6193f2530ff0b582b82bc9b273f81c734ea8a1d8f37035e4e7b46b`）、`post-fix-static.log`（2699 字节，SHA-256 `e0b0fd5aff53caf833a1a01b59c6304f17fee7e7fadc62f5d7725cbf8b6a3b24`） | 修复提交 `bf0a01c`（子树 `9dae606b…`），工作区干净 | 同样全部成功（顶层 157 个）；被上面三行取代，只作为历史保留 |

- 命令都在 `prototype/c9evidence` 下执行，环境为 `GOTOOLCHAIN=local GOPROXY=off GOWORK=off GOFLAGS=`，工具链为 `C:\Users\hoshi\go\pkg\mod\golang.org\toolchain@v0.0.1-go1.27.3.windows-amd64\bin\go.exe`（SHA-256 `83b7ba66…999d`，`go1.27.3 windows/amd64`）。每份日志的开头写下了命令、环境、工具链、HEAD、树、工具模块的子树与测试前的工作区，结尾写下了退出状态与测试后的工作区。
- 日志保存在仓库之外的会话草稿目录（`C:\Users\hoshi\AppData\Local\Temp\claude\b96df3361c677053\67d963ef-6de7-4877-aebf-656e909830be\scratchpad\s191\logs\`），可供复审读取。日志与被测代码的关系是“测试时读到的 HEAD 与子树”，属于时间上的关联；它们不是不可变产物级的绑定，日志中也没有嵌入测试二进制的哈希。
- 本节之后提交的实现记录是纯文档，不改变工具模块的子树；推送的最终 HEAD 上，工具模块的子树仍是 `3b6b26dd…`。
- 这些日志在会话草稿目录中，重启或清理可能丢失；如须长期保存，要另行决定存放位置。
- 全量日志中，`TestStripBodiesCounterExamples` 下有一行 “The following panic happened checking types near”。这是被测的类型检查对反例输出的诊断，所属测试通过；它不是测试进程的失败，也没有被省略。
- 仍然**没有**：Linux、macOS 上的运行（只做了交叉 vet）；`-race`；伪工具；真实的 `go` 调用；正式入口的取证。§5 所列的部分全部不变。

## 8. 开发期间的执行记录（按 Review 147 §6 更正总括的表述）

- **采集器**：没有启动三种真实的调用。正式入口只有停止调用者，它不启动任何进程；正式入口在本地只编译、没有运行。
- **本地 Go 命令**（都以固定的 go1.27.3，在工具模块内执行）：`go build`、`go test`、`go vet`（含交叉 vet）、`gofmt`、`go mod tidy`（`GOPROXY=off`）、`go mod verify`，以及对工具模块自身的 `go list -deps`（取得导入闭包）。下载工具链时执行过 `go version` 与 `go env GOROOT GOVERSION`（§190）。所以“没有运行任何 Go 进程”的说法不成立，上一轮报告中“没有启动任何 `go` 进程”的措辞不准确；准确的说法是：**没有发现采集器启动三种真实调用**。
- **Python**：会话中以 Python 计算夹具的 h1 与 LC-7 的行列（输出用于写定预期）、编辑文件、做链接与格式的检查。其中有失败与修正：一次编辑脚本因 heredoc 中的反斜杠处理而 `AssertionError`，没有写入，改用编辑工具完成。子任务的报告各自写明曾试探性地执行 `python`，没有结果就停止。这里只记录取得的回执，不推断它们之外的行为。
- **Review 147 修复期间的临时探针**：
  - 为挑选只有站点不同的 LC-4 变体，在工具模块的 `internal/decode` 中临时放入一个只列出失败变体的测试文件，运行一次之后删除，没有提交；删除之后工作区中工具模块没有修改。
  - 修复之前的站点行为在仓库之外检查：以 `git archive` 把 `84c7718` 的工具模块导出到草稿目录，加一个探针测试运行（§7.6 最后一行）。
- **开发期间的其他失败与修正**：条件检查测试中块注释与 `"C"` 导入两处预期写错，按固定源码修正；守卫测试的一处预期写错；作业测试中记录文件的计数写错；一次作业测试因记录项带着行尾 LF 而失败，记录链判为缺陷，修正之后通过；一条 shell 命令因多余的 `cat` 等待标准输入而挂起，被停止。最终的测试结果见 §4 与 §7.7，不说成第一次就全部通过。

## 9. 按 Review 148 的定向修复（§192；Review 149：R-a、R-b 关闭，B-147-1 只余 R-c/P，见 §10）

Review 148 认定 B-147-2、B-147-3 在受审范围内关闭，N-147-1 ~ 3 完成，B-147-4 的主体修复成立。B-147-1 尚余三个截止接点：

- R-a：父端的 `Copy` 与 `Level1` 重新执行来源核验。它与 B-147-4 共用，按同一个缺陷处理。
- R-b：放弃等待与工作完成的资格没有持续进入终判；LC-1 没有自己的发布资格。
- R-c：后台夹具的准备与清理没有外层截止的准入。

负责人只授权这三个接点的定向修复与适用回归，以及五项精化（review-resolution §192）。以下说明修了什么、由哪些回归覆盖、跑出了什么；是否关闭由 Review 149 裁定。

### 9.1 R-a：来源核验进入工作阶段，父端只消费发布的结果

- **位置**：`internal/job/job.go` 的 `verifyRecords`、`ProvRecord`、`copyState`；`internal/collect/record.go` 的 `MemRecorder.Len`。
- **修改**：
  - 来源核验是工作任务的最后一个单元。它先登记（`ProvRecord`，状态 registered），再经既有的预算准入（只在 `W` 之前；不新增预算），然后在锁外对当时作业持有的全部记录项运行 `collect.VerifyProvenance`。最后在作业的锁下发布结果、覆盖范围、发布时刻与及时资格。覆盖范围是记录器的前 `Covered` 项，`Last` 是其中最后一项的引用。
  - 准入被拒绝时发布 “not admitted”，不跳过，也不保留旧的成功。核验记录由作业持有到进程结束，所以父端停止等待之后晚到的结果（包括真实错误）仍被保留。核验函数不需要可以中断。
  - 父端的 `Copy` 与 `Level1`（包括 `D` 的到期出口）只读取已发布的状态：不重新计算 SHA-256，不解码，不遍历记录，也不新启动任何分析。读取记录项的个数（`Len`）只是一个计数。
  - 消费规则：
    - 发布的问题不论何时发布，都是工具缺陷（第 1 级）。
    - 核验没有登记、被拒绝、未完成，或在 `W` 之后才发布，都记为未决，不能得到有效结论。
    - 核验完成之后作业又多出的记录项不在覆盖范围之内，记为工具缺陷（第 1 级）；旧的成功不沿用。
  - 收尾记录项增加 `published` 字段，写入快照时工作任务与核验的发布状态：状态、覆盖、最后一项、问题的个数、发布时刻与资格。
- **必要记录的范围**：工作任务追加到作业记录器中的全部原始与派生记录，即运行身份、各配置的采集记录与检查记录。F 域实例的记录在各自的实例中，不进入作业的记录器。
- **测试接缝**：
  - `job` 的 `seams`：命名的钩子点（work start、parent wait、R published 〈配置〉、R done、before done），以及核验器、目录的创建与删除。
  - `controls.Env` 的 `MkdirTemp`、`RemoveAll`。
  - `Begin` 设为真实的函数，只有本包的测试替换。修复之前的运行用的就是这些接缝，它们本身不改变行为。
- **回归**（`internal/job/regress148_test.go` 与 `regress148b_test.go`；都经过实际的 `RunDomains`）：
  - 当时 26 项中调用 `Finish` 的有 19 项：`regress148_test.go` 的全部 15 项，以及 `regress148b_test.go` 的 `StuckVerificationIsPending`、`LateVerificationErrorHeldAfterFinish`、`AppendedAfterTheVerificationIsADefect`、`LC1AndWorkQualification`。
  - 其余 7 项只检查工作任务的完成与 O、F、Held 以及核验与 LC-1 的发布状态，没有调用 `Finish`：`PublishedVerificationCoversEveryRecord`、`LateSuccessIsNotTimely`、`BrokenRecordFoundByTheWork`、`RcRefusedPreparationIsRecordedApart`、`RcRefusedCleanupKeepsTheHold`、`RcFailureIsNotARefusal`、`RcHealthyHoldsReleased`。
  - 当时 `settle` 只释放阻塞并有界等待工作完成，不封口、不等待写者。所以没有调用 `Finish` 的测试没有验证封口、写者与诊断任务的终态、manifest 或退出状态；调用了 `Finish` 但在 `D` 走到期出口的测试也没有检查写者的终态。
  - 这些测试在 §11 之后都以 `Finish` 作最终判定，并检查写者与诊断任务的终态；各项的实际收尾状态见 §11.1。
  - **更正**（review-resolution §196，与 §10.2 同一口径）：本行原写“都经过 `RunDomains` → `Finish`”，超出了实际覆盖。
  - `TestB148RaStuckVerificationParentStillCloses`：核验卡住，时钟到 `W` 时 `RunDomains` 返回，`Finish` 在有界时间内返回非 3、4 的结论；核验器只被工作任务调用了一次。
  - `TestB148RaStuckVerificationExpiredParent`：核验卡住，`m.Run` 在 `D` 之后才返回，`Finish` 经到期出口（`PathExpiredAtMRun`）返回；`D` 及之后没有调用核验器。
  - `TestB148RaStuckVerificationIsPending`：快照时核验仍在运行，状态为 running，记为未决，结论为 2。
  - `TestB148RaLateVerificationSuccessDoesNotRestore`、`TestB148RaLateSuccessIsNotTimely`：核验在 `W` 之后返回成功，记为不及时，结论不是 3、4。
  - `TestB148RaLateVerificationErrorIsConsumed`：父端停止等待之后、快照之前发布的真实问题被消费，结论为 1。
  - `TestB148RaLateVerificationErrorHeldAfterFinish`：父端作出结论之后才发布的真实问题，由作业持有（不及时）。
  - `TestB148RaHealthyVerifiedOnceByTheWork`、`TestB148RaPublishedVerificationCoversEveryRecord`：健康时由工作任务核验一次，覆盖作业的全部记录项，及时，没有问题；收尾不再调用核验器；结论为 4。
  - `TestB148RaExpiredParentDoesNotVerify`：工作任务健康完成，`m.Run` 在 `D` 之后返回，到期出口不调用核验器。
  - `TestB148RaBrokenRecordBeforeTheVerification`、`TestB148RaBrokenRecordFoundByTheWork`：工作任务在核验之前追加一条没有父项的派生记录；核验发现并覆盖了它，结论为 1。
  - `TestB148RaAppendedAfterTheVerificationIsADefect`：与原有的 `TestB1474BrokenProvenanceIsInvalid` 是同一事件。核验之后追加的记录不在覆盖范围之内，记为缺陷，结论为 1，旧的成功不沿用。原测试保留，注释已按新的路径改写。
  - `TestVerifyProvenanceRejectsASemanticSwap`：见 §9.4。

### 9.2 R-b：持续消费放弃等待与必要完成资格

- **位置**：`job.go` 中 `WorkRecord` 的注释（必要工作的边界）、`LC1Record`、`runR`、`copyState`。
- **必要工作的边界**：工作任务在发布完成之前依次发布的全部内容，即每个对照变体的 F 记录（含它的外层准备与清理）、每个配置的 R 结果与检查记录、LC-1、来源核验。完成最后发布，所以及时的完成（早于 `W`，且父端仍在等待）意味着这些都在 `W` 之前发布。
- **修改**：
  - 收尾整体消费工作任务的完成资格。未完成、放弃等待（即使之后完成了）、在 `W` 或之后完成，都记为未决；之后发布的任何内容都不能消除它。放弃等待之后才完成时，原因写明完成的时刻与放弃的时刻。
  - 各项发布仍保留自己的资格。LC-1 改为 `LC1Record`，在发布的同一次锁下确定资格；晚到的命中按未决消费，与 F 记录相同。
  - 等于 `W` 按晚到处理：早于 `W` 才及时。
  - **完成通道与计时器同时可读时**，结论不依赖 `select` 的选择：
    - 完成的资格由发布完成的那一次锁下的时钟读数决定；父端只在完成尚未发布时记放弃等待。
    - 若完成在 `W` 之前发布，父端不论选择哪一路都不会记放弃：选到计时器时时钟已不早于 `W`，而完成在此之前已经发布。
    - 若完成不早于 `W`，它本身就不及时。
- **回归**：
  - `TestB148RbAbandonedThenCompletedBeforeFinish`、`TestB148RbLC1AndWorkQualification` 按 Review 148 的窗口排定事件：
    1. F 结果与最后一个 R 结果在 `W` 之前发布；
    2. 工作任务暂停在检查记录、LC-1 与核验之前；
    3. 父端在 `W` 放弃等待；
    4. 工作任务在 `W` 之后、`D` 之前补齐；
    5. 父端这时才进入 `Finish`。

    结论为 2，不是 3、4。LC-1 的命中按未决消费，原因写明在 `W` 之后发布；放弃等待的事实在完成之后仍被消费。
  - `TestB148RbWorkDoneAtOrAfterW`：父端被扣住，工作任务恰在 `W`、或在 `W` 之后 1 秒发布完成；然后父端在完成与 `W` 都可读时进入等待。两种情形都不是 3、4。
  - `TestB148RbTimelyWorkParentLate`：全部必要工作在 `W` 之前完成，只是父端到 `W` 才进入等待（完成与 `W` 都可读）。十次都为 4、退出 0，工作任务及时，没有放弃。重复只改变调度的选择，每次都断言同样的事件。

### 9.3 R-c：外层准备与清理接上截止准入

- **实际的 O 操作与调用者**（全部核对）：

| 操作 | 调用者 | 准入的截止 |
|---|---|---|
| 夹具根目录的创建（`MkdirTemp`） | `job.runControls` | `W` |
| 各夹具的创建与写入（`prepare`） | LC-2（3 个变体）、LC-3（4 个）、LC-5（8 个，经 `prepareRF`）、LC-8（2 个，经 `prepareRF`）、LC-6（3 个） | `W` |
| 夹具的修改步骤（`change`） | LC-2 的 3 个变化、LC-3 的 2 个变化 | `W` |
| 夹具的清理（`fixture.cleanup`，`RemoveAll`） | 以上各变体 | `D` |
| 根目录的清理（`defer`，`RemoveAll`） | `job.runControls` | `D` |

  LC-4、LC-7、LC-9 没有外层操作。`controls.FixtureRepo` 只供测试准备仓库夹具，不在作业的流程中。
- **修改**：
  - `chain.Outer.AdmitOp` 在外层登记表的锁下读时钟（读数不早于 `D` 时置锁存）。只有读数早于给定的截止、且锁存未置时，才准入并登记为 pending。否则登记为终态 `OpRefused`，带读数与截止，什么也不启动；它既不是成功，也不是操作的失败。
  - 准备以 `W` 为截止，清理以 `D` 为截止；每个新的操作都在开始之前单独判定。登记不等于准入：`RegisterOp` 保留，外层的准备与清理改经 `AdmitOp`。（Review 149 指出这句不准确：当时判定的单位是整次准备或整次修改，其中的多个外部调用只准入一次，即 R-c/P；按调用逐一准入的修复见 §10。）
  - `controls.Outer` 改为 `Prepare`、`Hold`、`Cleanup`；被拒绝时返回包装 `ErrNotAdmitted` 的错误。`Judge` 把准备的拒绝记为 “outer preparation not admitted”（不命中），把清理的拒绝记为 “outer cleanup not admitted”（未决），与真实的失败分开，也不记为成功。
  - 作业持有外层创建的每个目录（`HeldDir`：名称、路径、创建时刻、状态），从目录存在的那一刻起，直到清理返回 nil 才确认释放；清理被拒绝或失败时继续持有。快照把没有确认移除的目录记为外层的未决；O 域把 `OpRefused` 与 failed、unknown 一样记为外层的失败。
  - 根目录的 `defer` 清理同样经 `Cleanup` 判定，不能以 `defer` 绕过 `D`。已经开始的操作不中断，它晚到的真实结果照样发布，资格为晚到。
  - F 域模型的假时钟（LC-5、LC-8）只给出实例内部的到期点；外层操作的准入用作业的时钟与 `W`、`D`。
- **回归**：
  - `TestB148RcLateWorkCreatesNoRoot`、`TestB148RcRefusedPreparationIsRecordedApart`：工作任务登记之后迟至 `D` 之后才调度。
    - 不创建根目录，不启动清理；
    - “prepare fixture root” 记为 refused，不是成功，也不是失败；
    - 每个变体记为“准备未准入”的不命中；作业没有持有任何目录。
  - `TestB148RcAnalysisReturnsAfterD`、`TestB148RcRefusedCleanupKeepsTheHold`：LC-5 的实例在 `W` 之前准入，类型检查到 `D` 之后才返回。
    - 不启动它的清理，不准备下一个实例（LC-3），根目录的清理也不启动；两个清理都记为 refused；
    - 两个目录仍在磁盘上，由作业持有，状态为 “cleanup not admitted”；
    - LC-5 的 F 记录的清理错误是 `ErrNotAdmitted`，不是命中。
  - `TestB148RcCleanupBetweenWAndD`：同一实例在 `W` 之后、`D` 之前返回，它的清理与根目录的清理照常准入并完成，目录被移除；下一个实例不准备。
  - `TestB148RcPrepareAndCleanupFailuresAreRecorded`、`TestB148RcFailureIsNotARefusal`：经接缝注入的创建失败与根目录的移除失败记为 failed，带着真实的错误；目录继续持有，状态为 “cleanup failed”。
  - `TestB148RcHealthyPrepareAndCleanup`、`TestB148RcHealthyHoldsReleased`：健康时五次创建、五次移除都在 `W` 之前完成，全部 done；目录都已移除，持有全部释放，结论为 4。
  - `TestB148AdmitOp`（`chain`）：`W` 之前准入；在 `W` 时准备被拒绝；`W` 与 `D` 之间清理准入；在 `D` 时清理被拒绝并置锁存；被拒绝的操作是终态，记录读数与原因。
  - `TestB148RefusalsInTheOuterJudgement`（`controls`）：外层判定中，准备的拒绝、清理的拒绝与真实的失败各有不同的原因；清理被拒绝时目录仍被持有。

### 9.4 精化

- **来源链反例**：`TestVerifyProvenanceRejectsASemanticSwap`。所有摘要都正确，只把语义父项换成真实存在的更早记录：闭包绑定第 2 种调用；消费记录绑定另一个配置的 I-4。核验器只报告缺少必要的父项与跨配置，不报告摘要或次序的问题。核验的规则此前已有，所以它在修复之前也通过；它的作用是使运行证据更精确，不是某个缺陷的回归。
- **manifest 到期回归的记录**：§7.6 的措辞已更正。放宽的只是出口（(a) 或 (b)）；回归仍断言写者终态为到期、晚到，到期之后没有关闭，manifest 由写者持有、没有启动关闭、未释放，`Create` 的结果保留，`Held()` 列出 manifest。`Write` 一例另断言晚到的写入结果保留。
- **旧红色日志中的 TempDir 清理错误**：§7.6 已补记。`s191` 的 `pre-fix-regressions.log` 与 `pre-fix-B1471.log` 中，`TestB1471ParentLeavesAStuckAnalysisAtW` 结束时 TempDir 的 `RemoveAll` 报 sharing violation（`closeout.jsonl` 仍被占用），那两次夹具的收尾不是全部成功。本轮的作业回归改用内存中的记录文件系统，到期出口留下的未关闭句柄不再落在磁盘上；本轮修复前后的日志中都没有 TempDir 的清理错误。
- **类型检查的 panic 诊断**：§7.7 已补记。全量日志中 `TestStripBodiesCounterExamples` 下的 “The following panic happened checking types near” 是被测的类型检查对反例输出的诊断，所属测试通过；它不是测试进程的失败，也没有被省略。本轮的两份全量日志中同样有这一行。
- **重复回归日志中没有匹配测试的包**：§7.7 已补记。`final-regress147-x20.log` 中 cond、decode、judge、modsnap、spec、verdict 六个包为 `[no tests to run]`，没有执行任何匹配的回归，不能计作执行了回归。本轮的重复只运行有匹配测试的四个包，并带 `-v` 逐个计数。

### 9.5 修复之前的结果（如实记录）

| 日志（草稿目录 `s192/logs/`） | 被测代码 | 结果 |
|---|---|---|
| `pre-fix-regressions.log`（6311 字节，SHA-256 `59209644c642e1214421280460e7ab5eecb9572c3fc5eb3b8e6d139ada1964ce`） | HEAD `4c7e6f7`（树 `41a52e7`；工具模块子树 `3b6b26dd`，与 `fcf41b0` 相同），工作区中另有：不改变行为的接缝（`job.go`、`controls.go`），修复之前可编译的回归文件 `regress148_test.go`（SHA-256 `cfaf1288…3efd3`），以及 `provenance_test.go` 中的反例。已跟踪文件的 diff 的 SHA-256 为 `1ca360fc…f81e`，另存为 `s192/pre-fix-seams.diff`（其中也含 `provenance_test.go` 的修改） | 9 项失败、6 项通过 |
| `pre-fix-stuck-at-D.log`（1351 字节，SHA-256 `19fc1db12d5c02b754301a10a56e6ee382829a4b0e7b068e16eefaef2353f8c5`） | 以 `git archive` 导出的 `4c7e6f7` 工具模块，加同一份 diff，再加修复之后补充了一项回归的 `regress148_test.go`（SHA-256 `e16956ca…c2a538`）；在草稿目录中运行，不在仓库的工作区中 | `TestB148RaStuckVerificationExpiredParent` 失败：`m.Run` 在 `D` 之后返回时，到期出口卡在核验中，10 秒的有界出口触发 |

- **失败在原缺陷本身的**：
  - R-a：
    - `TestB148RaStuckVerificationParentStillCloses`：`Finish` 10 秒没有返回，父端在执行核验；
    - `TestB148RaHealthyVerifiedOnceByTheWork`：工作完成时核验器被调用 0 次，核验在父端；
    - `TestB148RaExpiredParentDoesNotVerify`：到期出口在 `D` 调用了核验器；
    - `TestB148RaStuckVerificationExpiredParent`：见上表第二行。
  - R-b：
    - `TestB148RbAbandonedThenCompletedBeforeFinish`：结论 4、退出 0；LC-1 为及时的命中；放弃等待没有被消费；
    - `TestB148RbWorkDoneAtOrAfterW`：在 `W` 与 `W` 之后 1 秒两种情形都为 4、退出 0。
  - R-c：
    - `TestB148RcLateWorkCreatesNoRoot`：`D` 之后创建并删除了根目录；
    - `TestB148RcAnalysisReturnsAfterD`：`D` 之后启动了夹具与根目录的清理，两个目录被删除。
- **不能在旧代码上建立前提的两项**（不算原缺陷已被验证）：`TestB148RaLateVerificationSuccessDoesNotRestore`、`TestB148RaLateVerificationErrorIsConsumed` 失败在“工作任务没有进入核验”。旧代码的工作任务根本不运行核验，10 秒的有界出口触发；这是夹具的前提不成立，不是对缺陷的验证。
- **修复之前通过的六项**：
  - `TestB148RaBrokenRecordBeforeTheVerification`：旧代码由父端核验，也能发现；
  - `TestB148RbTimelyWorkParentLate`：健康的分支；
  - `TestB148RcCleanupBetweenWAndD`：`W` 与 `D` 之间的收尾规则；
  - `TestB148RcPrepareAndCleanupFailuresAreRecorded`：失败的记录；
  - `TestB148RcHealthyPrepareAndCleanup`：健康对照；
  - `TestVerifyProvenanceRejectsASemanticSwap`：精化的反例。
- **只能在修复之后编译的回归**：`job` 的 `regress148b_test.go`，以及 `chain`、`controls` 的 `regress148_test.go`。它们用到修复新增的发布状态与接口（`ProvRecord`、`LC1Record`、`HeldDir`、`OpRefused`、`AdmitOp`、`ErrNotAdmitted`、`Prepare`／`Hold`／`Cleanup`），修复之前不能编译，只有修复之后的结果。
  - 它们的预期在写修复代码之前已经写定：三个文件先放在草稿目录（`s192/post-tests/`），于 2026-11-14T16:39:19+09:00 记下 SHA-256（`a8d825e4…`、`d80f425d…`、`af7e3e06…`）。
  - 修复之后原样复制进模块；提交的文件与这三个哈希相同。
- 修复之前的运行中没有 TempDir 的清理错误（作业回归使用内存中的记录文件系统）。

### 9.6 修复之后的结果

修复提交为 `ef1d9ad757690958ecb2d8d0468bf7a0b2285846`（树 `0af666f4…`，工具模块子树 `31c11ad1d118c5045e09342d9f78ab43eeec0e68`）；测试前后工作区都干净。

| 日志（草稿目录 `s192/logs/`） | 结果 |
|---|---|
| `final-full-test-run1.log`（46880 字节，SHA-256 `1cfb1b15064596ded1c7833f17e12737d0d2b91b9b7d42ad771ea409bda47d24`） | 第一次全量 `go test -count=1 -v ./...`：`chain` 包中第一阶段的旧测试 `TestWriterExpiresMidway` 失败（panic，`chain` 包其余的测试因此没有运行），其余 10 个有测试的包 ok；顶层 183 个通过、1 个失败。见 §9.7 |
| `final-full-test-run2.log`（46003 字节，SHA-256 `32e9a5ec1d866ae359ad26b35dda424c0b62c18604471cc32d69a5e93e24cb73`） | 第二次全量：11 个有测试的包全部 ok；顶层 187 个通过、0 个失败；子测试 271 个通过；跳过 1 个（`TestTakeNegatives/symbolic_link`，本机没有创建符号链接的权限） |
| `final-static.log`（2699 字节，SHA-256 `703cb16b85af3bfa64acba74135780738b8d5de87ae4daefff6604f588f8684b`） | `gofmt -l` 为空；`go vet ./...`、带 `c9evidence_run` 标签的 vet、linux / darwin / windows × amd64 / arm64 的交叉 vet、正式入口只编译、`go mod verify` 都成功；第三方导入闭包仍只有 `golang.org/x/mod/sumdb/dirhash` |
| `final-regress148-x20.log`（100812 字节，SHA-256 `3473c11a909f75139e508967484c0f4d02312f99868318d295cd53309c613229`） | `go test -count=20 -v -run 'B148\|B147\|SemanticSwap'`，只在 job、chain、controls、collect 四个包：49 个测试各通过 20 次（980 个 PASS 行），没有失败 |

- 两次全量运行都如实保留；第二次通过不抵消第一次的失败。
- 49 个测试是 Review 147 的 B-147-1 ~ 4 回归（20 个）与 Review 148 的回归（29 个）。N-147-1、N-147-3 的回归与块注释的用例不在这个正则之内；它们在两次全量运行中都通过。
- 全量日志中类型检查的 panic 诊断见 §9.4。
- 回归以钩子、受控阻塞与假时钟固定事件的顺序。重复 20 次只是适量的重复，不替代事件断言；它不是 `-race`，也不是全调度覆盖。
- 环境、工具链与日志的保存同 §7.7（命令都在 `prototype/c9evidence` 下以 `GOTOOLCHAIN=local GOPROXY=off GOWORK=off GOFLAGS=` 执行，工具链 SHA-256 `83b7ba66…999d`）。每份日志的开头记下命令、环境、工具链、HEAD、树、工具模块的子树、测试前的工作区（以及已跟踪文件 diff 的哈希与未跟踪文件的哈希），结尾记下退出状态与测试后的工作区。日志与代码的关系是测试时读到的 HEAD 与子树，属于时间上的关联，不是不可变产物的绑定。
- 本节之后提交的实现记录是纯文档，不改变工具模块的子树。之后 §9.7 的测试修正（`3b7d55d`）只改 `internal/chain/writer_test.go`，工具模块的子树变为 `c162da2cff482ee9bb3ab2be2e245928bc4f3ed5`；那之后的提交又只是文档。§10 的修复（`3dc38a9`）之后，子树为 `95d92292b7807d211eab6fdbe6f7cdd6c5ab32f5`。

### 9.7 第一阶段旧测试 `TestWriterExpiresMidway` 的测试侧时序缺陷（§193：已按授权修正，与 §192 的修复一起待 Review 149 复审）

以下“现象”至“当时的处理”是 `3362ac6` 时写下的发现记录，保留原样（只把最后一项的标题改为“当时的处理”）；其后是 §193 的更正、修正与验证。

- **现象**：第一次全量运行中，`internal/chain/writer_test.go` 的 `TestWriterExpiresMidway` 在第 191 行解引用 `s.Writer.Terminal` 时 panic（nil）。
- **原因**（读代码确定）：
  - 测试在时钟越过 `D` 之后释放被阻塞的 `Close`，然后只等到诊断任务发布终态（`diagTerminal`）就读取写者的终态。到期之后，诊断任务可能先发布“到期停止”，而写者的终态要在 `Close` 返回之后才发布，所以读到的写者终态可能还是 nil。
  - 同一测试的第 188 行还把出口限定为 (b)（expired-final），而父端也可能按 (a) 消费诊断任务的到期停止，两者按五种状态表都得到 2。这与 §7.6 记下的 B-147-2 回归的过窄断言是同一类问题；当时只放宽了新的回归，没有改这个第一阶段的旧测试。
- **不是本轮引入的**：写者、诊断任务与这个测试在本轮都没有修改。各重复 500 次：

| 日志（草稿目录 `s192/logs/`） | 被测代码 | 结果 |
|---|---|---|
| `flake-writer-expires-midway-fcf41b0.log`（1927 字节，SHA-256 `443500507da97a1547c3e67dad1c79cd2e04224bc1739f1d5637cb2ee1e92c81`） | 以 `git archive` 导出的 `fcf41b0`（本轮之前） | 2 次失败在第 188 行（出口为 consumed） |
| `flake-writer-expires-midway-ef1d9ad.log`（2519 字节，SHA-256 `ef796f9a3dad68e37cb5d096ed61e66e6d680aca2c6f70d31a4332125924c920`） | 修复提交 `ef1d9ad` | 1 次失败在第 188 行，之后 1 次在第 191 行 panic，运行中止 |

- **当时的处理**：这个测试不在 §192 授权的三个接点之内，也不是受本次接线影响的检查，本轮没有修改。建议的最小修复（待负责人决定）：等待条件改为诊断任务与写者都已发布终态；按 §7.6 的同一原则接受 (a)、(b) 两个出口，只断言结论为 2，以及写者的持有与关闭结果。它不涉及工具的判定代码；常规 CI 也不运行工具模块。

- **复现范围的更正**（§193）：上表第一行（`fcf41b0`，Review 148 的修复之前）只观测到第 188 行的出口失败；第 191 行的空指针在那个版本上**没有**被动态复现。它在旧版本上同样可能发生，是由“写者、诊断任务与这个测试都没有修改”推出的，不是复现的结果。第 191 行的 panic 只在 `ef1d9ad` 上观测到。上一轮报告中“两种失败形态都在旧代码上复现”的说法不准确，按此更正。首次全量测试的失败（`final-full-test-run1.log`）与第二次的通过（`final-full-test-run2.log`）都保留。
- **修正**（§193，提交 `3b7d55d7fe003ecd826212a41f9a92faa56d58b2`；只改 `internal/chain/writer_test.go`，不改写者、诊断任务、收尾或任何判定代码）：
  - 关键事件的顺序不变：derived 的 `Close` 被阻塞 → 时钟越过 `D` → 父端在 `Close` 仍阻塞时作出结论并返回 → 释放阻塞 → 检查晚到的结果。释放仍在父端返回之后，保留“父端能脱离没有返回的 `Close`”的覆盖。
  - 父端的出口只接受两条已审的路径，并逐条核对：
    - (a) consumed：最后一次唤醒的分支为 a，原因中有 “diagnostic terminal state: expired-stopped”；
    - (b) expired-final：最后一次唤醒的分支为 b，原因为 “the diagnostic task had no terminal state at D”；
    - 两者的结论都必须为 2、退出状态非零、决定的时刻不早于 `D`；其他出口直接失败。
    - 测试用 `t.Logf` 写下每次所走的出口，便于重复运行时计数。
  - 检查后台结果之前，以 `waitFor` 有界地等待写者与诊断任务都已发布终态（20 秒的失败出口，超时即 `Fatalf` 并写出写者的状态）；不用 sleep，也不跳过空指针。受控阻塞仍由 `fakeFS.set` 登记的 Cleanup 释放。
  - 责任断言全部保留，并按既有规则补全：
    - 写者终态为到期、资格为晚到；
    - raw.jsonl 在 `D` 之前关闭（nil、及时）；已准入的 derived `Close` 在 `D` 之后返回 nil，结果保留为晚到；两者各只关闭一次，持有状态为确认释放；
    - `D` 之后没有启动 controls.jsonl、closeout.jsonl 的 `Close`，它们仍由写者持有、没有启动关闭；
    - `D` 之后没有创建 manifest，没有 manifest 的结果与持有；`Held()` 恰为 controls.jsonl 与 closeout.jsonl；
    - 诊断终态为到期停止、资格为晚到。
  - 只增加一个本测试用的小函数 `fileNamed`（按名字取记录文件的发布状态）；其他测试辅助函数没有改动。
- **修正之后的验证**（提交 `3b7d55d`，工具模块子树 `c162da2c…`；测试前后工作区都干净；环境与工具链同 §9.6）：

| 日志（草稿目录 `s193/logs/`） | 命令 | 结果 |
|---|---|---|
| `targeted-test.log`（1195 字节，SHA-256 `446b9d2a5b0846c0f886b51347c4c6ae99f5dfd53912c637de3779526629ff62`） | `go test -count=1 -v -run '^TestWriterExpiresMidway$' ./internal/chain/` | 通过（出口 (b)） |
| `repeat500.log`（72047 字节，SHA-256 `6c0c0ea2c88928e91a3f7fbbb03cd3de9e338cf1a0f24ac5f7dce59edb6d962a`） | 同上，`-count=500` | 500 次通过、0 次失败；出口 (a) 2 次、(b) 498 次，两条已审路径都被走到 |
| `chain-test.log`（8060 字节，SHA-256 `1e0ba91e9a12ae6a09dc7b068d213d3313b4db0dd0d65ac70076db5b34a51ebf`） | `go test -count=1 -v ./internal/chain/` | ok；顶层 41 个、子测试 31 个通过，0 失败 |
| `full-test.log`（46067 字节，SHA-256 `8e02d5c6db3c62f81817e8e54065fbe9e398e56ce179eefde046f864d6f31e39`） | `go test -count=1 -v ./...` | 11 个有测试的包全部 ok；顶层 187 个、子测试 271 个通过，0 失败；跳过 1 个（`TestTakeNegatives/symbolic_link`）。类型检查的 panic 诊断照常出现一次（§9.4） |
| `static.log`（2699 字节，SHA-256 `5e3f4f0df6aa279c0f888d7f3eb3e7911bfb32297f2554066832ea2bef954c85`） | `gofmt -l`、vet、带标签的 vet、六种交叉 vet、正式入口只编译、`mod verify`、导入闭包 | 都成功；第三方导入闭包仍只有 `golang.org/x/mod/sumdb/dirhash` |

  - 重复 500 次与已有诊断（§9.7 上表，各 500 次）的口径对应。它不代表全调度覆盖，也不是 `-race` 的证据；诊断任务与写者发布终态的先后在这些运行中各出现了多少次，日志没有记录。
  - `s192/logs/` 中的旧日志原样保留，没有覆盖。

### 9.8 仍未验证

- Linux、macOS 上的运行（只做了交叉 vet）；`-race`；伪工具；采集器的真实 `go` 调用；正式入口的取证。§5 所列的部分全部不变。
- 夹具的创建与删除失败都经测试接缝注入，不是自然发生的文件系统故障；到 `D` 之后才返回的分析由受控阻塞模拟，不是真实的长耗时输入。
- 并发回归只覆盖钩子排定的事件顺序，不是全调度覆盖。

## 10. 按 Review 149 的定向修复（§194；Review 150：R-c/P、R-c 与 B-147-1 在受审范围内关闭，第一阶段技术 GO，见 §10.6）

Review 149 的裁定：

- R-a、R-b 关闭，B-147-4 在受审范围内关闭，`TestWriterExpiresMidway` 的修正成立；B-147-2、B-147-3、N-147-1 ~ 3 保持既有结论。
- B-147-1 只余 **B-147-1-R-c/P**：`prepare` 只在入口准入一次，之后的 `MkdirTemp`、每个文件的 `MkdirAll` 与 `WriteFile`、跨文件的下一步都没有复核；`change` 只在闭包入口准入，LC-3 的 Remove → Mkdir 之间也没有复核。前一个调用跨过 `W` 返回之后，仍可开始新的调用。§9.3 中“每个新的操作都在开始之前单独判定”的说法因此不准确：当时判定的单位是整次准备或整次修改，不是每一个外部调用。
- 第一阶段仍为技术 NO-GO。

负责人只授权在 PR #56 内修复 R-c/P 并完成验证（review-resolution §194）。以下说明修改、回归与结果；是否关闭由 Review 150 裁定，B-147-1 不在本节宣布关闭。

### 10.1 修改

- **位置**：`internal/controls/controls.go` 的 `step`、`prepare`、`change`、`changeStep`、`Env.writeFiles`；`internal/controls/lc23.go` 中 LC-2、LC-3 的修改；测试接缝在 `controls.Env`（`MkdirAll`、`WriteFile`、`Remove`、`Mkdir`、`Symlink`）与 `job` 的 `seams` 中。
- **逐步骤准入**：外层准备与修改的每一个外部文件调用，都是一个单独的 O 操作，在开始之前经外层登记表按 `W` 准入（`step` → `Outer.Prepare` → `chain.Outer.AdmitOp`）：

| 调用 | 操作名 |
|---|---|
| 夹具目录的创建（`MkdirTemp`） | `prepare <名称>` |
| 每个文件父目录的创建（`MkdirAll`），按文件名的顺序 | `prepare <名称>: mkdir parent of <文件>` |
| 每个文件的写入（`WriteFile`） | `prepare <名称>: write <文件>` |
| 修改的每一步 | `<修改的名称>: <步骤>`，例如 `prepare LC-3 handle not a regular file change: remove lc3.go` 与 `…: mkdir lc3.go`；LC-2 的三个修改与 LC-3 的 “reread differs” 各为一步（write、write、symlink、write） |

- **停止的规则**：遇到第一个拒绝或第一个真实错误就停止，之后的调用不启动，也不登记。
  - 被拒绝的步骤登记为 refused（带读数与截止），不启动；准备的错误包装 `ErrNotAdmitted` 并写明被拒绝的步骤，判定为“outer preparation not admitted …（<步骤>）”的不命中。
  - 真实错误原样作为该步的 failed 发布，判定为“outer preparation failed: …”的不命中。
  - 已准入的调用晚到返回时，它的真实结果按返回时的读数发布，不被之后的拒绝覆盖。外层登记表的资格以 `D` 为界：在 `W` 与 `D` 之间返回的结果资格为及时，`D` 及之后为晚到。
- **持有与清理不变**：目录从 `MkdirTemp` 返回的那一刻起由作业持有（`HeldDir`）。准备中途停止时，部分文件留在这个仍被持有的目录中，不由该变体自己清理；根目录的清理照常按 `D` 准入。变体在准备完成之后的清理仍按 `D` 准入。拒绝或失败都不视为释放。
- **没有改动**：`W`、`D`、120 秒的预算与终判规则。作业根目录的创建本来只有一个外部调用。`controls.FixtureRepo` 用不经准入的 `writeFiles`，它只供测试准备仓库夹具，不是作业流程中的外层操作。记录链写者的 `Mkdir` 属于既有的写者协议（B-147-2，已关闭），不在本项范围内。
- **受本次接线直接影响的旧检查**：`internal/controls/regress148_test.go` 的 `TestB148RefusalsInTheOuterJudgement` 原来以一次准入放行整次准备（`ro.prepare = 1`）。在逐步骤准入下，第二步被拒绝，变体变成准备未准入的不命中，到不了它要检查的“清理被拒绝”。现改为放行 LC3()[0] 准备的五步（`ro.prepare = 5`），检查的意图不变：清理被拒绝为未决、目录仍被持有。

### 10.2 回归

都经过实际的 `RunDomains`、作业的外层登记表与假时钟，夹具的文件调用经接缝计数，并可在调用生效之后阻塞或返回注入的错误。

- **调用 `Finish` 的只有两项**：`TestB149MkdirTempReturnsAfterD`（父端在 `D` 经到期出口返回，结论非成功）与 `TestB149HealthyStepsAllDone`（结论 4、退出 0）。
- **其余 9 项**（`regress149_test.go` 的 5 项与 `regress149b_test.go` 的 4 项）验证 `RunDomains`、工作任务的完成以及 O、F 与持有（Held）的状态，没有调用 `Finish`。（§11 之后这 9 项也以 `Finish` 作最终判定，并检查写者与诊断任务的终态。）
- **等待与收尾**：每个等待都有 10 秒的失败出口，阻塞由 `t.Cleanup` 释放。`settle` 只释放受控阻塞，并有界地等待工作任务发布完成（WorkDone）；它不封口记录、不等待写者结束。所以这 9 项没有验证封口、写者的终态、manifest、诊断任务的终态或退出状态。
- 不启动 helper 子进程。

> **更正**（review-resolution §195，按 Review 150 的 N-150-1）：本段原写“都经过 `RunDomains` → `Finish` 的实际接线……收尾有界地等待工作任务结束”，超出了实际覆盖，已按上文改写；下面 `regress149_test.go` 一行原写“断言按……持有与终判”，也一并改正。
>
> 另外，没有调用 `Finish` 的测试中，`Begin` 启动的内存记录写者在日志没有封口、也没有新的变化时，可能仍停在等待记录变化处。测试结束与夹具目录的清理都不表示这个进程内任务已经结束。这是尚未修复的测试生命周期不足（只涉及测试中的内存文件系统与进程内任务），不是真实文件句柄或子进程的泄漏；测试的收尾留作后续事项，N-150-1 的这一部分未关闭。（§196 之后在 §11 中处理，待独立复审。）
>
> §9.1 对 Review 148 回归的“都经过 `RunDomains` → `Finish`”同样偏宽：作业层的 26 项中有 7 项（都在 `regress148b_test.go`）没有调用 `Finish`，同样的写者收尾不足也适用于它们。本轮只在此与 §195 登记，没有改写 §9.1。（§196 之后，§9.1 已按同一口径更正。）

`internal/job/regress149_test.go`（修复之前可以运行；断言按调用次数、拒绝记录、真实结果、持有与变体的判定，不依赖步骤的名称；只有第 1、7 项另经 `Finish` 断言父端的出口与结论）：

1. `TestB149MkdirTempReturnsAfterD`：夹具目录的 `MkdirTemp` 在 `W` 之前准入，`D` 之后才返回成功。
   - 父端在 `D` 经到期出口返回；
   - 目录由作业持有、仍在磁盘上，创建的结果保留（晚到）；
   - 之后没有 `MkdirAll`、`WriteFile`，也没有清理；
   - 恰有一个步骤被拒绝；F 记录为准备未准入的不命中。
2. `TestB149MkdirAllCrossesW`：第一个 `MkdirAll` 在 `W` 之后返回，之后的 `WriteFile` 不启动；恰有一个拒绝（没有启动，没有错误）；部分准备的目录由作业持有。
3. `TestB149WriteCrossesW`：第一个文件的写入在 `W` 之后返回（结果保留），下一个文件的 `MkdirAll` 与写入不启动。
4. `TestB149RemoveCrossesW`：LC-3 的 Remove 在 `W` 之后返回，之后的 Mkdir 不启动；恰有一个拒绝。该变体的清理与根目录的清理在 `W` 与 `D` 之间照常准入并完成，两个目录都确认释放。
5. `TestB149StepAtWIsRefusedCleanupAdmitted`：恰在 `W` 的新步骤被拒绝，拒绝的读数等于 `W`；根目录的清理在 `W` 准入并完成。`D` 及之后不启动新清理，由第 1 项覆盖。
6. `TestB149RealFailureKeptApartFromRefusal`：
   - 写入在 `W` 之前真实失败：该步为 failed，带真实的错误，之后不再启动、也没有拒绝；判定为“准备失败”。
   - 同一失败在 `W` 之后返回：错误照样保留，不被拒绝取代。
   - 部分准备之后的拒绝判定为“准备未准入”。
7. `TestB149HealthyStepsAllDone`：LC-3 的四个变体完整执行，调用次数独立写定（根目录 1、夹具目录 4、`MkdirAll` 8、`WriteFile` 9、Remove 1、Mkdir 1、`RemoveAll` 5），都在 `W` 之前；全部操作 done、全部命中、持有全部释放，结论为 4。

`internal/job/regress149b_test.go`（写明每一步的名称，修复之前不运行）：

- `TestB149StepOpsHealthy`：健康时各步骤的名称与顺序。
- `TestB149RefusedStepIsNamed`：被拒绝的步骤的名称与记录；它之后的步骤连登记都没有；准备的错误写明被拒绝的步骤。
- `TestB149RemoveThenMkdirSteps`：Remove → Mkdir 两步，第二步被拒绝。
- `TestB149LC2ChangeSteps`：LC-2 的单步修改的名称。

### 10.3 修复之前的结果（如实记录）

| 日志（草稿目录 `s194/logs/`） | 被测代码 | 结果 |
|---|---|---|
| `pre-fix-regressions.log`（5446 字节，SHA-256 `d9f69a26bde21b1a32c817d187cf6abe11ff2c30f899bcc2f81c029aafd5c2a0`） | HEAD `be27020`（工具模块子树 `c162da2c`），工作区另有不改变行为的接缝（已跟踪文件 diff 的 SHA-256 `3117974145e9d9b44a2ed277829d293648fccecc6f80690b1f35c875eed4f5a9`，另存为 `s194/pre-fix-seams.diff`）与回归文件第一版（SHA-256 `3906c45c…c883`） | 6 项失败、1 项通过 |
| `pre-fix-regressions-v2.log`（5288 字节，SHA-256 `1611baacd47422b1578e8d9d6c7d013a10ddfc0944ffa5eda5b73f9e59b6b9b9`） | 同一 HEAD 与同一份 diff，回归文件第二版（SHA-256 `5325d646…1b2e`） | 6 项失败、1 项通过 |

- **第一版的预期写错了一处**：第 6 项中“在 `W` 之后返回的真实失败”被要求资格为晚到，而外层登记表的资格以 `D` 为界，在 `W` 与 `D` 之间返回的结果资格为及时。这一项在第一次运行中失败，原因是我的预期，不是原缺陷。
  - 在写修复代码之前，已把它与 `regress149b_test.go` 中同样的一处改为“返回时的读数不早于 `W`”，再在同一份旧逻辑上运行第二次。
  - 两份日志都保留。`regress149b_test.go` 的第一版于 2026-11-14T19:13:50+09:00 记下 SHA-256 `78e99239…2908`，改正后于 19:14:29+09:00 记下 `6ad1c1aa…6ba0`；提交的文件与后者相同。
- **第二版中失败在原缺陷本身的**：
  - 第 1 项：`MkdirTemp` 在 `D` 之后返回，之后仍启动了 2 个 `MkdirAll` 与 2 个 `WriteFile`，没有拒绝；
  - 第 2 项：`MkdirAll` 在 `W` 之后返回，之后仍启动了 2 个写入；
  - 第 3 项：下一个文件的调用照样启动；
  - 第 4 项：Remove 在 `W` 之后返回，之后仍启动了 Mkdir；
  - 第 5 项：在 `W` 仍启动了写入；
  - 第 6 项只有“部分准备之后的拒绝”一段失败（旧代码没有逐步骤的拒绝）。
- **在旧代码上通过的**：第 6 项中真实失败的两段（`W` 之前与 `W` 之后返回），即真实错误的保留，作为对照；第 7 项健康对照。
- `regress149b_test.go` 写明每一步的名称；旧代码对每次准备只登记一个操作，所以它不在修复之前运行，只有修复之后的结果。

### 10.4 修复之后的结果

修复提交 `3dc38a9777f65cc9fd4d53cc42cfa6a86f566c82`（树 `bd7c23ed…`，工具模块子树 `95d92292b7807d211eab6fdbe6f7cdd6c5ab32f5`）；测试前后工作区都干净；环境与工具链同 §9.6。

| 日志（草稿目录 `s194/logs/`） | 命令 | 结果 |
|---|---|---|
| `targeted-test.log`（2197 字节，SHA-256 `9276ee8c9457d7d48370fdbb4ee90ca5e8cc25597db32f2550b023596983d25b`） | `go test -count=1 -v -run 'B149\|RefusalsInTheOuterJudgement' ./internal/job/ ./internal/controls/` | 12 个通过，0 失败 |
| `affected-packages.log`（8016 字节，SHA-256 `7b2ac06ddabe499441a0195dd1583236c969aeb6f4b4629c13034c994bdc54ae`） | `go test -count=1 -v ./internal/controls/ ./internal/job/` | 两个包 ok；顶层 67 个、子测试 3 个通过，0 失败 |
| `full-test.log`（46998 字节，SHA-256 `58aba054334e5f0b2c65784122794f70edf080ad410bdff97b645a0f3debd1c8`） | `go test -count=1 -v ./...` | 11 个有测试的包全部 ok；顶层 198 个、子测试 271 个通过，0 失败；跳过 1 个（`TestTakeNegatives/symbolic_link`，本机没有创建符号链接的权限）；类型检查的 panic 诊断照常出现一次（§9.4） |
| `regress147-149-x20.log`（122279 字节，SHA-256 `a389964f3038b76d890b77507e6b365fe1c354c2c40c8404199346ff4b334232`） | `go test -count=20 -v -run 'B147\|B148\|B149\|SemanticSwap\|^TestWriterExpiresMidway$'`，只在 job、chain、controls、collect 四个包 | 61 个测试各通过 20 次（1220 个 PASS 行），0 失败；`TestWriterExpiresMidway` 走出口 (a) 1 次、(b) 19 次 |
| `static.log`（2699 字节，SHA-256 `e6a4538319de64555c3930703be82b2f33a90e8541dc1a173d9a77d3a33c7e95`） | `gofmt -l`、vet、带标签的 vet、六种交叉 vet、正式入口只编译、`mod verify`、导入闭包 | 都成功；第三方导入闭包仍只有 `golang.org/x/mod/sumdb/dirhash` |

- 61 个测试 = Review 147 的回归 20 个、Review 148 的回归 29 个、`TestWriterExpiresMidway`、Review 149 的回归 11 个。
- 重复 20 次只是适量的重复，不替代事件断言；它不是 `-race`，也不是全调度覆盖。
- 日志与代码的关系是测试时读到的 HEAD 与子树，属于时间上的关联，不是不可变产物的认证。`s192`、`s193` 中的旧日志原样保留。
- 本节之后提交的实现记录是纯文档，不改变工具模块的子树（推送的最终 HEAD 上仍是 `95d92292…`）。

### 10.5 仍未验证

- 夹具的文件调用跨过截止，由接缝在调用生效之后阻塞来模拟，真实失败经接缝注入，都不是自然发生的文件系统事件。
- 只覆盖钩子与阻塞排定的事件顺序，不是全调度覆盖，也没有 `-race`。
- Linux、macOS 上的运行（只做了交叉 vet）、伪工具、真实调用与正式入口的取证都没有运行；§5 所列的部分全部不变。
- E-10 (ii)、LE-5 ① 与 ②、N2 保持待决。

### 10.6 Review 150 的裁定与 N-150-1（§195）

- **裁定**：B-147-1-R-c/P 关闭，R-c 与 B-147-1 在受审的第一阶段范围内整体关闭。此前其余的阻塞保持关闭，没有发现本轮的直接回退。第一阶段技术 GO，这不等于完整的工具可以执行，也不等于正式取证有效。
- **合并**：负责人条件授权以 merge commit 合并 PR #56（review-resolution §195）。本次只把第一阶段的成果入库，不是整个工具的完成，也不是 WP2.5 的验收。
- **N-150-1**（非阻塞，整项未关闭）：
  - 覆盖描述：已更正（§10.2）；
  - 测试收尾：待处理（§196 之后在 §11 中处理，待独立复审）。没有调用 `Finish` 的回归缺最终断言，也没有结束记录写者；修复留作后续事项。本轮没有修改工具的源码或测试。
- **证据**：本轮是文档收尾，没有重新运行工具模块的测试；固定工具子树 `95d92292b7807d211eab6fdbe6f7cdd6c5ab32f5` 的证据沿用 §10.4。常规 CI 不运行工具模块。
- **仍然不变**：E-10 (ii)、LE-5 ① 与 ②、N2 保持待决；真实调用者、伪工具、平台控制协议、LC-9 与正式取证都没有实现或运行，没有运行分支；没有宣布任何 G 项满足，没有批准精确例外；第三批的生产实施与 WP2.5 / M2 的验收都未授权。

## 11. N-150-1 的处理：回归覆盖的记录与测试收尾（§196；Review 151：测试收尾的 B-151-1 见 §12，N-151-1 的计数与措辞已在本节更正；已处理，待 Review 152 独立复审）

PR #56 合并之后，负责人授权在独立分支 `test/wp2.5-c9-evidence-n150-1`（自 `cd44f67` 建立）上统一处理 N-150-1（review-resolution §196）：

- 按与 §10.2 一致的口径更正 §9.1；
- 先逐项核对 Review 148、149 的作业层回归；
- 只修改相关的测试、必要的测试辅助函数与对应的文档。

工具的实现、终判协议、依赖、workflow 与预算都不修改。N-150-1 记为“已处理，待独立复审”，不在本节关闭。

### 11.1 逐项核对（动态审计）

- **方法**：在仓库之外的导出副本（`758da73` 的工具模块，子树 `95d92292…`）里，给 `newJob148` 加一个临时探针，不提交。探针在每个测试的其他清理（释放阻塞、等待工作任务）之后运行，记录每个作业实例的以下状态：是否运行过收尾（`Finish`）、日志是否封口、到期锁存、工作任务的状态、写者与诊断任务的终态。
- **日志**：`s196/logs/audit-probe.log`，12665 字节，SHA-256 `b049862583281c01520472c8c499baf1f1ca488a5f7d675eb86563674188d06c`。核对范围是作业包中 Review 148、149 的 37 项回归，共 49 个作业实例：`TestB148RbTimelyWorkParentLate` 有 10 个，`TestB148RbWorkDoneAtOrAfterW` 有 2 个，`TestB149RealFailureKeptApartFromRefusal` 有 3 个，其余各 1 个。
- **补注**（Review 151，§197）：这个探针的“是否运行过收尾”读的是 `Closeout.Started`。`Started` 只说明收尾进入过内层的步骤 1，不能代替 `Finish` 的发起与返回状态（B-151-1）。在本节的两次运行中，测试都通过，没有一次 `Finish` 的等待超时，所以发起过的调用都在探针之前返回，读数与实际一致；没有调用 `Finish` 的测试是按源码确认的。§12.5 的修改之后的探针改读测试侧的单次请求。

修改之前的状态：

| 情形 | 测试 | 结束时的状态 |
|---|---|---|
| 调用 `Finish`，日志封口 | 16 项（26 个实例；原写 27，按 Review 151 的 N-151-1 更正）：`regress148_test.go` 的 `StuckVerificationParentStillCloses`、`LateVerificationSuccessDoesNotRestore`、`LateVerificationErrorIsConsumed`、`HealthyVerifiedOnceByTheWork`、`BrokenRecordBeforeTheVerification`、`AbandonedThenCompletedBeforeFinish`、`TimelyWorkParentLate`（10 个）、`WorkDoneAtOrAfterW`（2 个）、`CleanupBetweenWAndD`、`PrepareAndCleanupFailuresAreRecorded`、`HealthyPrepareAndCleanup`；`regress148b_test.go` 的 `StuckVerificationIsPending`、`LateVerificationErrorHeldAfterFinish`、`AppendedAfterTheVerificationIsADefect`、`LC1AndWorkQualification`；`regress149_test.go` 的 `HealthyStepsAllDone` | 写者 success/timely，诊断任务 complete-with-terminator/timely：已收尾 |
| 调用 `Finish`，在 `D` 走到期出口（封口之前），写者已被 `D` 之后的记录唤醒 | 3 项：`RcLateWorkCreatesNoRoot`、`RcAnalysisReturnsAfterD`、`B149MkdirTempReturnsAfterD` | 写者 expired-incomplete/late，诊断任务没有登记：已收尾，但没有终态的断言 |
| 调用 `Finish`，在 `D` 走到期出口（封口之前），之后没有新的记录 | 2 项：`RaExpiredParentDoesNotVerify`、`RaStuckVerificationExpiredParent` | **写者仍在等待日志的变化**，诊断任务没有登记 |
| 没有调用 `Finish`，时钟在 `D`，写者已被 `D` 之后的记录唤醒 | 2 项：`RcRefusedPreparationIsRecordedApart`、`RcRefusedCleanupKeepsTheHold` | 写者 expired-incomplete/late：已收尾，但没有最终判定 |
| 没有调用 `Finish`，日志没有封口，没有锁存 | 14 项（16 个实例）：`regress148b_test.go` 的 `PublishedVerificationCoversEveryRecord`、`LateSuccessIsNotTimely`、`BrokenRecordFoundByTheWork`、`FailureIsNotARefusal`、`HealthyHoldsReleased`；`regress149_test.go` 的 `MkdirAllCrossesW`、`WriteCrossesW`、`RemoveCrossesW`、`StepAtWIsRefusedCleanupAdmitted`、`RealFailureKeptApartFromRefusal`（3 个）；`regress149b_test.go` 的全部 4 项 | **写者仍在等待日志的变化**，诊断任务没有登记，没有最终判定 |

- **结论**：
  - 没有调用 `Finish` 的有 16 项：Review 148 的 7 项、Review 149 的 9 项。其中 2 项的写者已经结束，所以“没有调用 `Finish`”不等于泄漏。
  - 调用了 `Finish` 的 2 项，写者仍在等待，所以“调用了 `Finish`”也不等于已收尾。
  - 留在等待的只有记录写者（共 16 项、18 个实例）。每一个登记过的诊断任务都已结束。
- **原因**：
  - 写者在日志没有封口时只等日志的变化，不会因 `D` 自己醒来；在 `D` 之后的下一个决策点，它按既有规则走到期出口。
  - 诊断任务只由收尾登记，并等写者的终态。
  - 正式入口在 `Finish` 之后立即退出进程，这是设计中的边界；在测试中，进程不随每个测试结束。

### 11.2 修改（`3a36222`，只改作业包的测试）

- **`internal/job/tasks_test.go`**（新增）：
  - `endTasks` 有界地结束一个作业的写者与诊断任务，并返回外层登记表的副本：
    - 收尾从未运行（只会是失败出口）：运行一次 `Finish`，只为封口与收尾，不判定结果；
    - 日志已封口：只等待；
    - 封口之前走了到期出口（锁存已置）：在终判之后向日志追加一条唤醒项，写者在下一个决策点按既有规则走到期出口，不写入这一项。
  - 它不会第二次调用 `Finish`，也不释放测试的任何阻塞。
  - 以上是 `3a36222` 的版本。它以 `Closeout.Started` 判断收尾是否运行过，不能区分“从未发起”与“已发起、尚未发布 `Started`”，`Started` 已发布也不能证明原调用已经返回；`finish` 的等待超时之后，该次调用的完成与结果也没有交给收尾（Review 151 的 B-151-1）。§12 改为测试侧的单次收尾请求。
  - `wantTasks` 检查写者与诊断任务的终态；`finishWant` 是最终判定，检查结论、退出状态与出口。
- **`settle`**：释放阻塞、有界等待工作任务之后，再调用 `endTasks`。失败出口同样经过它，不依赖测试进程的退出。
- **最终判定**：原来没有调用 `Finish` 的 16 项，在原有的断言都完成之后，以 `finishWant` 补上最终判定。结论与出口按各自的场景独立写定：

| 测试 | 结论与出口 |
|---|---|
| `PublishedVerificationCoversEveryRecord`、`HealthyHoldsReleased`、`StepOpsHealthy`、`LC2ChangeSteps` | 4，consumed |
| `LateSuccessIsNotTimely` | 2（核验晚到），consumed |
| `FailureIsNotARefusal` | 2（根目录的移除失败），consumed |
| `BrokenRecordFoundByTheWork` | 1（来源缺陷），consumed |
| `MkdirAllCrossesW`、`WriteCrossesW`、`RemoveCrossesW`、`StepAtWIsRefusedCleanupAdmitted`、`RealFailureKeptApartFromRefusal`（3 个实例）、`RefusedStepIsNamed`、`RemoveThenMkdirSteps` | 1（准备没有完成，变体不命中），consumed |
| `RcRefusedPreparationIsRecordedApart`、`RcRefusedCleanupKeepsTheHold` | `m.Run` 在 `D` 返回：1，经到期出口（expired-at-m.Run） |

- **终态的断言**：Review 148、149 的全部 37 项作业层回归都以 `wantTasks` 检查实际的终态：
  - 封口的，写者 success/timely、诊断任务 complete-with-terminator/timely；
  - 封口之前走到期出口的 7 项，写者 expired-incomplete/late、没有诊断任务。
- **保持不变**：原有的事件顺序、`W`、`D`、失败与持有的断言都不变。
  - 新的断言都加在原有断言之后。
  - 阻塞仍由原来的步骤或清理释放，“父端先返回”的回归没有改为先释放。
  - 原来已经调用 `Finish` 的测试不再调用。
  - 没有 sleep、跳过或放宽的预期。
- **修改之后的审计**：同一探针在修改之后的测试上运行。日志为 `s196/logs/audit-probe-after.log`，13001 字节，SHA-256 `83d2dee04dcee9863e32b3fbf86a17bbaefdc5b798991e1d02d68bed4e817f32`，被测的是提交之前工作区中的同一份修改。
  - 49 个实例都运行过收尾（读数的含义见 §11.1 的补注）。测试结束时，49 个写者都有终态；登记过诊断任务的 42 个实例，诊断任务都有终态；另外 7 个实例没有登记诊断任务（按 Review 151 的 N-151-1 精化）。
  - 终态指任务最后的状态已经发布，不是观测到它的 goroutine 已经退出；测试没有等待这些 goroutine 退出（没有 join）。
  - 42 个封口：success/timely 与 complete-with-terminator/timely。
  - 7 个在封口之前到期：expired-incomplete/late，没有诊断任务。
- **失败出口的探针**：在导出副本中另加一个临时测试（不提交），在 `Finish` 之前以 `t.Fatal` 离开。
  - 日志：`s196/logs/failure-exit-probe.log`，779 字节，SHA-256 `5be5d55ace031831a9db140f61fc3d10d0b8d1d75b39a9db3205cc0c7e256456`。
  - 结果：清理释放了被阻塞的核验，等到工作任务结束，运行一次收尾，写者与诊断任务都到达终态，没有挂起。这个测试按设计失败，退出 1。

### 11.3 验证（提交 `3a36222`，工具模块子树 `d311efa4423ce294753eb7848799cf2ebd3f242d`；测试前后工作区都干净；环境与工具链同 §9.6）

| 日志（草稿目录 `s196/logs/`） | 命令 | 结果 |
|---|---|---|
| `targeted-test.log`（4702 字节，SHA-256 `ddfa323b27cd3d09d432d218057df78635175df9e664f18191990f01530a1e07`） | `go test -count=1 -v -run 'B148\|B149' ./internal/job/` | 37 个通过，0 失败 |
| `affected-package.log`（6163 字节，SHA-256 `5b1be3b14f3fa64b567d73ac9138c4f78f52dc9c295b95bb945dd2c371520188`） | `go test -count=1 -v ./internal/job/` | ok；55 个通过，0 失败 |
| `full-test.log`（46995 字节，SHA-256 `91eb6f884f411c61a84db24afe03bcac3f2fedcb3399ea6e529c2c87bf70b614`） | `go test -count=1 -v ./...` | 11 个有测试的包全部 ok；顶层 198 个、子测试 271 个通过，0 失败；跳过 1 个（`TestTakeNegatives/symbolic_link`） |
| `regress147-149-x20.log`（122284 字节，SHA-256 `9103210885c3739337a42546802ef47ebb7f9a9bbfc33fe4112fc31788f66cc8`） | `go test -count=20 -v -run 'B147\|B148\|B149\|SemanticSwap\|^TestWriterExpiresMidway$'`，只在 job、chain、controls、collect 四个包 | 61 个测试各通过 20 次（1220 个 PASS 行），0 失败 |
| `static.log`（2699 字节，SHA-256 `25a46df11c700c8733241c545f73fe5bee6f4a9ff39b59656a51de9c1fe4d248`） | `gofmt -l`、vet、带标签的 vet、六种交叉 vet、正式入口只编译、`mod verify`、导入闭包 | 都成功；第三方导入闭包仍只有 `golang.org/x/mod/sumdb/dirhash` |

- 只改了作业包的测试，`controls`、`chain`、`collect` 没有改动，它们由全量运行覆盖。
- 重复 20 次只是适量的重复，不是竞态检测，也不是全调度覆盖。
- 唤醒项只在测试中、在终判之后追加，所以写者到期出口的动态证据是测试中构造的。
- `s192` ~ `s194` 的旧日志原样保留。

### 11.4 没有覆盖的部分

- 本轮只核对与修改 Review 148、149 的作业层回归。Review 147 的作业层回归（`regress147_test.go`、`regress147b_test.go`）与第一阶段的 `job_test.go` 没有在本轮核对它们的任务收尾，不据此说它们已经收尾或没有收尾。
- 工具的实现与正式入口的行为不变：正式入口在 `Finish` 之后退出进程；封口之前到期时，写者在进程结束之前一直等待日志的变化，这是既有设计。

## 12. 按 Review 151 的定向修复：测试侧的单次收尾请求（§197；Review 152：B-151-1 关闭，N-151-1 完成；本节新增的到期对照有独立的 B-152-1，N-152-1 精化本节的措辞，见 §13）

Review 151 对 PR #57 为技术 NO-GO（review-resolution §197）：

- **B-151-1**（BLOCKER，测试生命周期范围）：`endTasks` 以 `Closeout.Started` 判断是否补跑 `Finish`，不能区分“从未发起”与“已发起、尚未发布 `Started`”；`Started` 已发布也不能证明原调用已经返回。既有的 `finish` 等待超时之后，该次调用的完成与结果没有交给任何人，之后的收尾可以再次调用 `Finish`。两处手写的异步 `Finish` 同样如此。
- **N-151-1**（非阻塞）：§11.1 的计数、`tasks_test.go` 的概括与修改之后审计的措辞，已在 §11 与 `tasks_test.go` 中更正。

负责人只授权测试侧的修复、N-151-1 的精化与必要的验证。本轮只修改作业包的测试：

- `Job.Finish`、`chain.Closeout` 与其他工具实现都不变；
- `bound`（10 秒）、`W`、`D` 都不变，旧断言没有放宽；
- Review 147 的作业回归与 `job_test.go` 不在范围内。

B-151-1 记为“已修复，待 Review 152 独立复审”，N-150-1（含 N-151-1）记为“已处理，待 Review 152 独立复审”，都不在本节关闭。

编号说明：本节的 §12.1 ~ §12.6 是本文自己的小节；本文前部的 §12.9、§12.10、§12.14 仍指实施计划的章节（见文首的依据）。

### 12.1 修改（`ac0e2be`，只改作业包的测试）

- **`internal/job/finish_test.go`**（新增）：测试侧的单次收尾请求。
  - 每个作业至多一个请求，登记在以 `*Job` 为键、由互斥锁保护的表中。`requestFinish` 在启动调用 `Finish` 的 goroutine **之前**登记；已有请求时只返回它，不再调用。
  - 请求持有两样东西：
    - 完成通知：`Finish` 返回时关闭一次的通道，可被任意多个消费者等待；
    - 原始 `Final`：在关闭通道之前写入一次，之后不变。
  - 读取不消耗任何东西，正文、最终断言与 Cleanup 看到的是同一个结果。
  - 三种状态：
    - 没有请求：未发起；
    - 有请求而通道未关闭：已发起未返回；
    - 通道已关闭：已返回，带原始 `Final`。
  - 请求一直留在表中，直到测试进程结束。
  - `wait(d)` 最多等 `d`。超时只表示这一次等待失败：请求仍在表中，之后仍可返回。`tryFinish(j, d)` 取得（必要时登记）请求并等待它。
  - 两个测试接缝，只供回归使用：
    - `setFinishHook`：在请求的 goroutine 调用 `Finish` 之前运行（在计数之前）；
    - `finishCalls`：经由请求实际调用 `Finish` 的次数。
- **`finish`**（`regress147b_test.go`）与 **`finishWant`**：经由 `tryFinish(j, bound)` 等待同一请求。超时记错误，不发起第二次调用。
- **两处手写的异步 `Finish`**（`TestB148RaStuckVerificationParentStillCloses`、`TestB148RaStuckVerificationExpiredParent`）：
  - 先在 `bound` 之内等待本作业的请求；
  - 等待失败时，记错误，释放核验的阻塞，再在 `bound` 之内等待同一请求，不发起第二次调用；
  - 原来只为它们服务的 `toStruct` 已删除；
  - “父端先返回、之后才释放”的顺序不变：释放只在第一次等待失败的分支中。
- **`endTasks`**（`tasks_test.go`）不再读取 `Closeout.Started`：
  - 没有请求（只会是失败出口）：登记并发起一次，只为封口与收尾，不判定结果；
  - 已有请求：在 `bound` 之内等待同一请求。等待失败即记错误并返回：请求仍在表中、仍未返回；不判断封口或唤醒，也不声称任务已经结束；
  - 原调用返回之后，才按原始 `Final` 的出口分类：
    - consumed、expired-final：要求日志已封口，只等待写者与已登记的诊断任务；
    - expired-at-m.Run、expired-at-snapshot：要求日志未封口且锁存已置，写者没有终态时追加一条唤醒项；
    - 其他出口（包括第二次调用被拒绝时的 none）：记错误；
  - 它不会第二次调用 `Finish`，也不释放测试的任何阻塞。
- **`settle`** 不变：释放阻塞 → 有界等待工作任务 → `endTasks`。
- **`tasks_test.go` 的开头说明**（N-151-1）：
  - 只有日志未封口、之后也没有被记录唤醒的写者，仍在等待记录的变化；
  - 没有调用 `Finish` 或封口之前到期，并不必然意味着写者仍在等待；
  - 终态是任务最后发布的状态，不是观测到其 goroutine 已经退出。

**调用点的核对**：

- 作业包测试中经由 `endTasks` 收尾的作业，`Finish` 都经由同一请求：`finish`、`finishWant`、两处异步调用与 `endTasks` 本身。
- 仍然直接调用 `j.Finish` 的只有：
  - Review 147 的作业回归：`regress147_test.go` 1 处、`regress147b_test.go` 4 处；
  - 第一阶段 `job_test.go` 的 `run`。
- 它们不使用 `settle` 或 `endTasks`，与请求表没有交集。按 Review 151 §4.2，它们不在本轮范围，没有改动；不据此说它们已经收尾或没有收尾。

**测试补丁**（草稿目录 `s197/`）：`fix.diff`（`8e52b8f` 到 `ac0e2be` 的测试改动，含接缝与回归），21582 字节，SHA-256 `767e3536ffb1c1f91d7a70b8cc8f4326cbb996afa2df27efd26d59fbcdf5652d`。

### 12.2 回归（`regress151_test.go`：修复之前写定，之后没有改动）

**设计**：

- 每个用例都把第一次调用停在测试自己释放的受控接点上，因此第一次短等待（200 毫秒）按设计失败。这个失败来自持有，不来自调度。
- 其余等待都有界：`bound`；`endTasks` 整体最多 3×`bound`。每个持有也在 `t.Cleanup` 中释放。
- `endTasks` 在独立的 goroutine 中运行，与 Cleanup 中的情形一致。释放之前，先检查它尚未返回。
- 文件在修复前后没有改动：9111 字节，SHA-256 `a28e76ba8853aed8abdacb73123b977e812226f0736cf441f36a180bc0abab0d`。

**用例**：

| 用例 | 接点与建立方式 | 断言 |
|---|---|---|
| `TestB151RegisteredNotYetCalled` | 请求已登记，goroutine 尚未调用 `Finish`：钩子只阻塞第一次到达，并以进入握手确认 | 第一次等待失败；当时实际调用 0 次；释放之前 `endTasks` 没有返回；释放之后实际调用恰好 1 次；原请求的 `Final` 为 4／退出 0／consumed；写者 success/timely，诊断任务 complete-with-terminator/timely |
| `TestB151CallEnteredBeforeStarted` | 第一次调用已进入 `Job.Finish`、尚未发布 `Started`：测试持有作业锁 `j.mu`，调用阻塞在 `Job.Finish` 的第一条语句（`finalized` 尚未置位）；钩子作为进入握手 | 第一次等待失败；`Started` 未发布；释放之前 `endTasks` 没有返回；之后实际调用恰好 1 次；原始 `Final` 与终态同上 |
| `TestB151StartedButNotReturned` | `Started` 已发布、`Finish` 未返回：工作任务阻塞在来源核验、时钟早于 `W`，收尾停在快照点；有界地等到 `Started` 发布，并确认日志尚未封口 | 同上；`endTasks` 不把这一时刻的“未封口、无锁存、无诊断”当成返回之后的状态 |
| `TestB151LateReturnKeepsTheOriginalFinal` | 原调用迟到返回（两处异步调用失败分支的情形）：第一次等待失败之后释放 | 第二次等待取得同一请求的原始 `Final`（4／0／consumed），没有第二次调用；之后 `endTasks` 的终态同上，调用仍为 1 次 |
| `TestB151NeverIssuedCleanupIssuesOnce` | 确实从未发起的失败出口：不发起请求，直接进入 `endTasks` | `endTasks` 恰好发起一次；第二次 `endTasks` 不再发起；终态同上；请求保留原始 `Final` |
| `TestB151ControlsNormalAndExpiryBeforeTheSeal`（2 个子测试） | 健康对照：正常收尾；封口之前到期（时钟设到 `D`） | 正常：4／consumed，终态同上，调用 1 次。到期：2／expired-at-m.Run；`endTasks` 之前写者没有终态、没有诊断任务；之后写者 expired-incomplete/late、没有诊断任务；调用 1 次 |

**按 Review 152 精化**（§198，见 §13）：

- 上表中“释放之前 `endTasks` 没有返回”只是检查那一刻没有取得它的返回值，不证明 `endTasks` 已进入等待（N-152-1）。
- `CallEnteredBeforeStarted` 的进入握手证明钩子已到达、作业锁被持有，不证明已观察到 `Job.Finish` 的函数体正在等锁（N-152-1）。
- 到期对照一行的前提构造有 B-152-1：它没有先确定写者已写完全部记录并在等待。§13 改为先以写者发布的状态有界地握手。
- 本表的预期与“修复前后没有改动”只指 §197 那一轮；本轮改动了 `regress151_test.go`，见 §13.2。

**两处异步调用**：

- 健康路径：由它们所在的 Review 148 回归覆盖，第一次等待即取得结果。
- 失败分支：需要父端真实阻塞超过 `bound`，本轮没有动态执行。它与 `TestB151LateReturnKeepsTheOriginalFinal` 走同样的序列（同一请求的两次有界等待），以后者代表。

**没有建立的接点**：

- Review 151 描述的精确时点是 `Job.Finish` 已置 `finalized`、`chain.Closeout` 尚未发布 `Started`，位于两把锁之间。
- 测试侧没有接缝能停在那里：需要 `chain` 包内未导出的锁或工具内的钩子，而本轮不修改工具实现。
- `TestB151CallEnteredBeforeStarted` 停在它之前一步（`finalized` 尚未置位）。两者在测试侧可观察的状态相同：请求已登记且未返回，`Started` 未发布。
- 这个精确时点本身不计作动态覆盖。

### 12.3 修复之前的结果（如实记录）

**被测代码**：

- HEAD `8e52b8f`（树 `9c11593f2ce1d8ffc86b7c5768fbe22801afcd9f`，工具模块子树 `d311efa4423ce294753eb7848799cf2ebd3f242d`）；
- 加上不改变行为的接缝：
  - `pre-fix-seams.diff`：1606 字节，SHA-256 `668568a64a6021077d5d76470cf2fff8d2be56b883b3367d68b8dfb4ded4c623`；
  - 修复之前的 `finish_test.go`：1434 字节，SHA-256 `5376d93ac89c2ff38eee007c6f3190d7db6d05d7246fd4cdec38b90b3d626223`。它只有计数与钩子；`tryFinish` 是原来“一次性调用加等待”的参数化，每次都发起新的调用；
- 加上 §12.2 的回归。

**日志**：`s197/logs/pre-fix-regressions.log`，4730 字节，SHA-256 `a897a9dc31d95a37bf48075389e7445f6abfd86da218ee1c862dc3cb99703f80`，命令 `go test -count=1 -v -run B151 ./internal/job/`。退出 1：5 项失败，1 项通过（2 个子测试通过）。

| 用例 | 修复之前（这次运行中观察到的） | 归类 |
|---|---|---|
| `RegisteredNotYetCalled` | `endTasks` 读到 `Started` 已发布而原调用尚未返回，判为“未封口且没有锁存”，没有等待就返回。之后取原始结果只能再次调用，得到 `Finish called twice`（1／invalid／none），实际调用 2 次；写者没有终态 | 原缺陷 |
| `CallEnteredBeforeStarted` | `endTasks` 读到 `Started` 未发布，于是再次调用。它自己的调用被拒绝、先返回，随后同样误判；释放之后实际调用 2 次，取原始结果再调用一次（共 3 次） | 原缺陷 |
| `StartedButNotReturned` | `Started` 已发布而未返回，被判为返回之后的异常。原始 `Final` 无法取得，再调用一次（共 2 次） | 原缺陷 |
| `LateReturnKeepsTheOriginalFinal` | 第二次等待发起了第二次调用，得到拒绝结果而不是原始 `Final`；调用 2 次 | 原缺陷 |
| `NeverIssuedCleanupIssuesOnce` | “只发起一次”在修复之前已经成立：第二次 `endTasks` 读到 `Started` 后不再调用。失败只在取原始 `Final`：旧设计不保留结果，取结果只能再调用一次（`Finish called twice`，2 次） | 原缺陷（结果没有保留） |
| `ControlsNormalAndExpiryBeforeTheSeal` | 通过 | — |

没有夹具问题，也没有无法运行的情况。

### 12.4 环境事件：本机缓存的重新下载

本轮开始验证时，本机模块缓存中的 go1.27.3 工具链与 `golang.org/x/mod v0.42.0` 已被其他进程清除（不是本轮的操作）。经负责人在会话中同意，从 Go 官方代理重新下载并核对：

- **工具链**：
  - `go.exe` 的 SHA-256 为 `83b7ba66215e696414fa49462d0db2da4f4cf15c7bebd42f0b189fa04866999d`，与此前各轮记录的相同；
  - `VERSION` 第一行为 go1.27.3；
  - 模块 zip 为 76890515 字节，ziphash 为 `h1:Ke8xvH3G94wJ4SfCeyCpVAjhpTpJv+iU1Nz6+W97TD4=`；
  - 日志：`s197/logs/toolchain-redownload.log`，1027 字节，SHA-256 `3682414754b7da9b9b93c2799bec65d91ddc2e9b11b8f40d31a40309fa0647b3`。
- **`x/mod`**：
  - 下载结果的 `h1:ICeL3t2L30ljSPHHxDnR4fqVcBt/zR2zJAb9juavmQg=` 与 `go.sum` 相同；
  - 在 `GOPROXY=off` 下，`go mod verify` 的结果为 all modules verified；
  - `go.mod`、`go.sum` 没有变化；
  - 日志：`s197/logs/xmod-redownload.log`，1747 字节，SHA-256 `f9142361c6faca3c0230e08270f240c85e9547fe0fb3ab494d3efa4a105dfc75`。
- 下载只用于恢复本机缓存。之后的全部测试都在 `GOTOOLCHAIN=local GOPROXY=off GOWORK=off GOFLAGS=` 下运行。

### 12.5 修复之后的结果

**身份**：提交 `ac0e2be`（树 `f0218b3d6eff6ecb3a140895f7b1ebac5bd73722`，工具模块子树 `3985b9929a75d8fa055ce524ed834fad62c63dc4`）。测试前后工作区都干净；环境与工具链同 §12.4。

| 日志（草稿目录 `s197/logs/`） | 命令 | 结果 |
|---|---|---|
| `post-fix-targeted.log`（5611 字节，SHA-256 `2cabae2d41ecd4b0f0899ecfb0deaa388320f2d33a0f964f621b3292a3954d3d`） | `go test -count=1 -v -run 'B151\|B148\|B149' ./internal/job/` | 43 个通过（另 2 个子测试），0 失败 |
| `post-fix-job.log`（7067 字节，SHA-256 `15bf61501342993617d7f49cc8a11d7b73df7309812c2d7d96aa7c85ae6e2fd2`） | `go test -count=1 -v ./internal/job/` | ok；61 个通过（另 2 个子测试），0 失败 |
| `post-fix-module.log`（47902 字节，SHA-256 `e4e9a6239d0a2cbfe8202e5b664197bab8fcf381b7e8404b78db9a13d39ace51`） | `go test -count=1 -v ./...` | 11 个有测试的包全部 ok；顶层 204 个、子测试 273 个通过，0 失败；跳过 1 个（`TestTakeNegatives/symbolic_link`，与 §11.3 相同） |
| `post-fix-x20.log`（140365 字节，SHA-256 `431defa0880bea926cee4ce375776f21827214b6a45c4b637b8be1aa41a4f897`） | `go test -count=20 -v -run 'B147\|B148\|B149\|B151\|SemanticSwap\|^TestWriterExpiresMidway$'`，只在 job、chain、controls、collect 四个包 | 67 个测试各通过 20 次（1340 个顶层 PASS 行，另 40 个子测试 PASS 行），0 失败 |
| `post-fix-static.log`（2699 字节，SHA-256 `736ac6179d1e659d4481b98c3b40cc28a2f9fc998d92a83ea2b1e689e53586c3`） | `gofmt -l`、vet、带标签的 vet、六种交叉 vet、正式入口只编译、`mod verify`、导入闭包 | 都成功；第三方导入闭包仍只有 `golang.org/x/mod/sumdb/dirhash` |

**修改之后的审计**：

- **方法**：
  - 在仓库之外，以 `git archive` 导出 `ac0e2be` 的工具模块，给 `newJob148` 加一个临时探针，不提交；
  - 探针在 `newJob148` 中登记，早于测试正文登记的清理（包括 `settle` 与释放持有的清理），所以在它们之后运行；更早登记的临时目录清理在探针之后运行；
  - 它只读不写：读本作业的请求（none／PENDING／returned 及出口）、实际调用次数、封口、锁存、工作任务的状态，以及写者与诊断任务的终态；
  - 补丁脚本 `s197/probe_patch.py`：1780 字节，SHA-256 `63a17b0dfb624c0ec2560fd246aba4c6b1dc67e0be2ef92412a7f91948b03a7f`；
  - 探针差异 `s197/probe.diff`：749 字节，SHA-256 `d1e74e005f64de06a898c92219cf19a57830d7f0bb60f2a9396a9c5d25193ce3`。
- **日志**：`s197/logs/audit-probe-after-fix.log`，16672 字节，SHA-256 `9454c0535be5a3575f2d0ccaf55bfd124b981c678dbf7bf0bb3cf6ba01da5e12`，命令 `go test -count=1 -v -run 'B148|B149|B151' ./internal/job/`，退出 0。
- **结果**：共 56 个实例，即 §11.1 的 49 个与本节的 7 个。每个实例的请求都已返回，实际调用都恰好 1 次：
  - 48 个经 consumed 封口：写者 success/timely，诊断任务 complete-with-terminator/timely；
  - 8 个经 expired-at-m.Run 在封口之前到期：写者 expired-incomplete/late，没有登记诊断任务。即 §11.2 的 7 个与本节的到期对照。
- **没有出现**的情况：未发起、未返回、没有终态。
- **终态的含义**：同 §11.2，是最后的状态已经发布，不是观测到 goroutine 已经退出。

### 12.6 没有覆盖的部分

- **精确时点**：`finalized` 已置位、`Started` 尚未发布的那一刻，见 §12.2。
- **未执行的等待失败分支**：
  - 两处异步调用的失败分支，见 §12.2；
  - `endTasks` 自身等待失败的分支：需要原调用停住超过 `bound`，本轮不改 `bound`。
  - 这两个分支都只有代码与 `TestB151LateReturnKeepsTheOriginalFinal` 的同类序列作依据。
- **重复运行的性质**：重复 20 次只是适量的重复，不是 `-race`，也不是全调度覆盖。本轮没有运行 `-race`。
- **范围之外**：Review 147 的作业回归与 `job_test.go` 仍直接调用 `Finish`，见 §12.1；本轮没有核对它们的任务收尾。
- **唤醒项**：只在测试中、在终判之后追加，所以写者到期出口的动态证据是测试中构造的。正式入口的行为不变：它在 `Finish` 之后退出进程。
- **CI**：常规 CI 不运行工具模块，本节的证据来自本机的固定工具链。
- `s192` ~ `s196` 的旧日志原样保留。

## 13. 按 Review 152 的定向修复：到期对照的前提（§198；Review 153：B-152-1 关闭，N-152-1 完成，PR #57 技术 GO，见 §13.7）

Review 152 的裁定（review-resolution §198）：

- B-151-1 关闭，N-151-1 完成；
- N-150-1 在原 37 项作业层回归／49 个实例的限定范围内关闭；
- 新增独立的 **B-152-1**（BLOCKER，P2，只涉及新增的测试）：§12 的到期对照没有先确定写者已写完原有记录并进入等待，就在推进到 `D` 之后要求写者“尚无终态”；合法的执行中，尚有待写记录的写者可以先发布到期终态，测试会误失败；
- **N-152-1**（非阻塞）：`notReturned` 与进入握手的动态证据，措辞要收窄。

负责人只授权修复 B-152-1、精化 N-152-1 与必要的验证，不合并。本轮只修改作业包的测试：

- 工具实现、单次 `Finish` 请求机制、`bound`、`W`／`D` 与终判规则都不变；
- 原到期对照的结论、退出码、出口与终态断言都保留。

B-152-1 记为“已修复”，N-152-1 记为“已精化”，都待 Review 153 独立复审，不在本节关闭。（这是 §198 时的状态；Review 153 的裁定见 §13.7。）

### 13.1 握手的依据

握手只读写者在外层登记表中发布的状态与日志的条目，不读测试自己设置的标记。依据的源码：

- **写者何时醒来**：`internal/chain/writer.go` 的 `writeUntilSeal` 每一轮先在日志锁下 `take` 未取的条目，并在同一临界区取得“下一次追加或封口时关闭”的通道（`internal/chain/log.go`）。它只为有待写字节的文件调用 `admit` 与 `Write`；日志没有封口时在该通道上等待。通道只在 `Append` 与 `sealWith` 时关闭，写者不因 `D` 自己醒来。
- **到期出口不动日志**：`chain.Closeout` 的步骤 1 在 `D` 之后直接走 `expiredLocked`，既不追加也不封口；`Job.Finish` 在调用它之前也不写日志。工作任务在发布 done 之前写完它的全部条目（`internal/job/job.go` 的 `runWork`），之后没有其他生产者。
- **判定 `writerIdle`**（`regress152_test.go`）：先取外层登记表的副本，再读日志的条目与封口状态。要求：
  - 写者已启动，目录已创建且没有错误，没有终态与链错误；
  - 每个记录文件都已创建、表头已写入，`WrittenThrough` 等于日志中该文件的最后序号（没有条目时为 0），没有开始关闭；
  - 日志中的每个文件名都在写者的文件之中；日志没有封口。
- **为什么足以证明三件事**：
  - `WrittenThrough` 只在写入成功并发布之后前进，条目只增不减；在副本之后追加的条目，序号大于副本中的每个 `WrittenThrough`，判定为假。所以判定为真时，读取那一刻存在的全部条目都已写完并发布（**固定的全部现有记录已被处理**）。
  - 待写的字节全部写完之后，写者不再为这些条目调用 `admit` 或文件操作：它至多完成清空缓冲、跳过空批次等局部步骤，然后在最后一次 `take` 取得的通道上等待（**没有进行中或待准入的文件操作**）。
  - 之后只要日志的条目数不变且没有封口，该通道就不会关闭，写者不会开始新的文件工作，也不会去关闭文件或建立 manifest（**直到唤醒之前，没有新的记录使它推进**）。这一点在 `Finish` 之后逐项核对，见 §13.2。
- **等待**：`waitWriterIdle` 在外层登记表的 `Watch` 上有界等待（`bound`），每次发布之后重新判定。判定只能因写者的发布由假变真（新的条目只会使它变假），所以等待发布不会错过。
- **读法**（按 Review 153 §3.4 精化，§199）：本节与 §13.2 中的“等待”“仍在等待”“不会自行推进”，指的是**没有待处理的文件工作**，不是观测到写者的 goroutine 已阻塞在通道上，也不排除它仍在执行上面的局部步骤。握手的规则不变。

### 13.2 修改（`4eae0e7`，只改作业包的测试）

- **`regress152_test.go`**（新增）：
  - `countFS`：包装内存文件系统，在每次调用开始时计数 `Mkdir`、`Create`、`Write`、`Close`；可选地持有第一次 `Write`（到达时关闭 `entered`，由测试释放，`t.Cleanup` 中也释放，只释放一次）；`containing` 检查哪些记录文件的字节含有给定的文本。
  - `writerIdle`、`waitWriterIdle`：见 §13.1。握手固定条目数、每个文件已发布的写入次数与 `WrittenThrough`，以及文件系统的调用计数。
  - `expireWaitingWriter`（唤醒对照的顺序）：
    1. 推进到 `D`，原 `finishWant`：2／expired-at-m.Run；
    2. 由前提推出“仍在等待”：条目数仍为握手时的值、日志未封口、锁存已置、写者没有终态、没有诊断登记，已发布的写入与文件系统的调用计数都不变；
    3. `endTasks` 唤醒，写者为 expired-incomplete/late、没有诊断任务；
    4. 唤醒之后：恰好追加了测试的唤醒项（`closeout.jsonl` 的最后一条）；已发布的写入与文件系统的调用计数仍不变（到期之后没有开始新的文件操作）；唤醒项不在任何记录文件的字节中；没有开始关闭，也没有创建 manifest；
    5. `Finish` 恰好调用一次。
  - `TestB152HandshakeWaitsForALaggingWriter`：写者的第一次写入被持有（进入握手）。`RunDomains` 返回之后（工作为 done），判定为假；以 200 毫秒的期限等待握手，按设计失败（失败来自持有）；当时只有一次 `Write`。释放之后握手成立，至少两次 `Write`，再走 `expireWaitingWriter`。
  - `TestB152WriterExpiredByItselfNeedsNoWake`：**单独标明的健康分支，不是唤醒的对照**。写者被持有在第一次写入中，直到收尾按到期出口返回之后才释放；它发布这次写入，在下一个决策点自行发布 expired-incomplete/late。`endTasks` 不追加唤醒项，文件系统的调用计数不变，`Finish` 恰好调用一次。它只验证不需要唤醒的收尾，即 Review 152 所说的合法提前到期。
- **到期对照**（`TestB151ControlsNormalAndExpiryBeforeTheSeal` 的到期子测试）：`RunDomains` → 有界的 `waitWriterIdle` → `expireWaitingWriter`。正常子测试不变。
- **共享的测试辅助**：
  - `newJob148` 委托给接受写入文件系统的 `newJob148FS`，原有调用者的行为不变；
  - 唤醒项的文本改为常量 `wakeLine`（`tasks_test.go`），`endTasks` 的行为不变。
- **N-152-1 的注释**：见 §13.5。
- **测试补丁**（草稿目录 `s198/`）：`fix.diff`（`ec173bb` 到 `4eae0e7`），20515 字节，SHA-256 `52deb1f64b6e21ed28f9547d9a5c85efc74b8844cb126c8fea4ae82a0cb7bc26`。
- **`regress151_test.go` 的改动**：本轮改动了该文件（到期子测试与注释），现为 SHA-256 `95e081f0b3d658e648b226091b55bd8692d8b5048daf972dd0a06309109d1293`。§12.2 所说的“修复前后没有改动”只指 §197 那一轮。

### 13.3 修改之前的展示（旧测试源码不变，只加受控调度）

- **方法**：
  - 在仓库之外，以 `git archive` 导出 `ec173bb` 的工具模块（子树 `3985b99`，与 Review 152 的受审对象相同），加一个不提交的探针；
  - 探针给 `newJob148` 加接缝，让写者的第一次写入被持有；在请求的 goroutine 调用 `Finish` 之前的钩子中释放，并有界地等到写者发布终态或写完全部条目；
  - 然后原样调用旧的 `TestB151ControlsNormalAndExpiryBeforeTheSeal`，`regress151_test.go` 没有改动。
- **材料**（草稿目录 `s198/`）：
  - `demo_patch.py`：992 字节，SHA-256 `fa46cc8f1ff2b09cd2c00722b7c0c50ff979d7107b12934aab7999b8ec5327dc`；
  - `demo-seam.diff`：202 字节，SHA-256 `846b9a6009827fc4003e1808043fcf9be2f33d9f80cad1dbfb43153e43df7b2a`；
  - `probe152_test.go`：3027 字节，SHA-256 `bd69e103ce45ab43855e387c7f43c567bb5ac6b1f1b1150fe891ee58f776bd12`。
- **日志**：`s198/logs/pre-change-demonstration.log`，1961 字节，SHA-256 `ea361f53ae668f09edb16273a60178388c990038e99345d18df517e0d7508fc3`，退出 1。
- **结果**，与预测一致：
  - 正常子测试通过：释放之后写者写完全部条目；
  - 到期子测试：释放之后写者在 `Finish` 调用之前自行发布 expired-incomplete/late；`finishWant` 的到期结论成立；随后在旧的“仍在等待”断言（旧文件第 268 行）处失败：`writer "expired-incomplete/late" diagnostic "none", want a waiting writer and no diagnostic task`。
- **范围**：
  - 这实现的是 Review 152 所说的第二种合法顺序（写者在 `Finish` 之前已因 `D` 发布终态）。
  - 第一种顺序（`Finish` 返回之后、旧断言之前写者恢复）需要在原调用返回与旧断言之间的接点，旧测试中没有；不改旧测试就无法建立，保留为静态反例。两种顺序命中的是同一个断言。

### 13.4 修改之后的结果

**身份**：提交 `4eae0e7a73d6ef8ad9d43cf2e9d3de9af527f3ae`（树 `2b5732461c759c083663407d80d7b82d2c1da1aa`，工具模块子树 `2866d4609f26e49095d98ab098877d55cdf59a6e`）。测试前后工作区都干净；环境与工具链同 §12.4。

| 日志（草稿目录 `s198/logs/`） | 命令 | 结果 |
|---|---|---|
| `post-fix-targeted.log`（5834 字节，SHA-256 `5d9f5c107b680b8d9999727941097a3b96b8fafe0d3b7e9f02efe08e4435db80`） | `go test -count=1 -v -run 'B152\|B151\|B148\|B149' ./internal/job/` | 45 个通过（另 2 个子测试），0 失败 |
| `post-fix-job.log`（7285 字节，SHA-256 `7ec7ebe83bc54f65069e6713e715a47e55989b9798994469c96eba9618165230`） | `go test -count=1 -v ./internal/job/` | ok；63 个通过（另 2 个子测试），0 失败 |
| `post-fix-module.log`（48120 字节，SHA-256 `14a4edfe8645a95d29bec29f0928058638a509650f7c70189404aa061b637a98`） | `go test -count=1 -v ./...` | 11 个有测试的包全部 ok；顶层 206 个、子测试 273 个通过，0 失败；跳过 1 个（`TestTakeNegatives/symbolic_link`，与以前相同） |
| `post-fix-x20.log`（144736 字节，SHA-256 `134fe270dee20c732502c568ff7ec0ff63875f39a793baed800306924c1792bb`） | `go test -count=20 -v -run 'B147\|B148\|B149\|B151\|B152\|SemanticSwap\|^TestWriterExpiresMidway$'`，只在 job、chain、controls、collect 四个包 | 69 个测试各通过 20 次（1380 个顶层 PASS 行，另 40 个子测试 PASS 行），0 失败 |
| `post-fix-static.log`（2699 字节，SHA-256 `39edb79fb3e5a500cf3b53b0a26a290b07b5e39c982e47bb740eb60292206985`） | `gofmt -l`、vet、带标签的 vet、六种交叉 vet、正式入口只编译、`mod verify`、导入闭包 | 都成功；第三方导入闭包仍只有 `golang.org/x/mod/sumdb/dirhash` |

计数的变化：作业包新增 2 个顶层测试（Review 152 的两项），到期对照仍是同一个子测试。

**两个探针**（都在仓库之外的 `4eae0e7` 导出副本上运行，不提交）：

- **失败出口**：
  - 测试在写者被持有、短等待失败之后，于释放之前以 `t.Fatal` 离开（按设计失败）。最先登记的清理在 `settle` 之后记录状态：
    - 持有已释放；
    - `endTasks` 补发的请求已返回，经 consumed；
    - `Finish` 调用 1 次；
    - 日志已封口，写者 success/timely，诊断任务 complete-with-terminator/timely；
    - 没有挂起。
  - 源码：`s198/probe152fail_test.go`，1477 字节，SHA-256 `56cc6adff68699d8b1397543720e21a72cf98e3a878bda238c5c08c4f580ba08`。日志：`s198/logs/failure-exit-probe.log`，1074 字节，SHA-256 `05765fca251f89379eb9209a15b0e0a2b83c5f875851faf1f2a4d2549b197bf8`，退出 1。
- **收尾审计**：
  - 与 §12.5 相同的探针（`s197/probe_patch.py`，加在 `newJob148FS` 中），命令 `go test -count=1 -v -run 'B148|B149|B151|B152' ./internal/job/`，退出 0。
  - 共 58 个实例（§12.5 的 56 个，加上本节的 2 个），每个请求都已返回，实际调用都恰好 1 次：
    - 48 个经 consumed 封口：写者 success/timely，诊断任务 complete-with-terminator/timely；
    - 10 个经 expired-at-m.Run 在封口之前到期：写者 expired-incomplete/late，没有登记诊断任务。
  - 探针差异：`s198/audit-probe.diff`，749 字节，SHA-256 `b27c8da8306f4c1e24bf3d6d4b8c9ab85c882d0a6b3f2226fc019f88cf4c8faa`。日志：`s198/logs/audit-probe-after-fix.log`，17154 字节，SHA-256 `3de10f77d942e3e6140dfd62bc62232ee630b95d5982faf046973ac3aa6809e4`。

### 13.5 N-152-1 的精化

- **`notReturned`**：只证明检查的那一刻没有取得 `endTasks` 的返回值，不证明 `endTasks` 已进入等待；它的 goroutine 可能在释放之后才运行。因此 §12.2 各行中的“释放之前 `endTasks` 没有返回”，只是这一时刻的检查，不是“`endTasks` 已在未返回的请求上等待”的动态证明。注释已更正。
- **`CallEnteredBeforeStarted` 的 `entered`**：在调用前的钩子中关闭，早于计数与 `j.Finish` 的调用。它证明钩子已到达、作业锁被持有，因而调用不能越过 `Job.Finish` 的锁；不证明已观察到 `Job.Finish` 的函数体正在等锁。注释与等待的说明文字已更正。
- **精确窗口**：`finalized` 已置位、`Started` 尚未发布的那一刻，仍没有动态覆盖（§12.2）。
- **两种通知的范围**：
  - 请求的 done 关闭，只证明这次 `Finish` 调用已返回、原始 `Final` 已发布；
  - 写者与诊断任务的终态，只证明它们最后的状态已发布；
  - 两者都不是观测到任何 goroutine 已经退出。
  - `finish_test.go` 的注释已补充。
- 旧日志与 §11、§12 的历史说明保持原样；旧运行不被改写为具有新的握手。

### 13.6 没有覆盖的部分

- **握手的充分性**来自对写者、日志与收尾源码的阅读（§13.1），没有改动工具去观测写者的阻塞点。动态的支持有两项：
  - 写者落后的对照（判定在持有时为假、释放之后为真）；
  - `Finish` 之后与唤醒之后的逐项核对：前提一旦被破坏，这些核对会失败。
- **写者落后的形式**：只以“持有第一次写入”构造了一种。写者尚未开始运行、或停在之后的写入等其他形式，由同一判定覆盖，但没有逐一动态构造。
- **重复运行的性质**：重复 20 次只是适量的重复，不是 `-race`，也不是全调度覆盖。本轮没有运行 `-race`。
- **范围之外**：Review 147 的作业回归与 `job_test.go` 不在本轮范围（§12.1）。
- **CI**：常规 CI 不运行工具模块，本节的证据来自本机的固定工具链。
- `s192` ~ `s197` 的旧日志原样保留。

### 13.7 Review 153 的裁定与合并（§199）

- **裁定**：
  - B-152-1 关闭，N-152-1 完成；
  - B-151-1、N-151-1 保持关闭／完成，N-150-1 保持在原 37 项作业层回归／49 个实例的范围内关闭；
  - 第一阶段工具实现的已关闭问题保持原限定，本轮没有修改，也没有重新验收工具实现；
  - PR #57 技术 GO，没有发现新的阻塞或直接回退。
- **合并**：负责人条件授权以 merge commit 合并 PR #57（review-resolution §199）。本次合并的是 PR #57 的测试生命周期收尾（作业层的测试，技术通过）与文档，不代表完整的取证工具已经完成。
- **范围的读法**：
  - N-150-1 的关闭只限原 37 项／49 个实例，不扩大为全部旧测试的生命周期都已审完；Review 147 的作业回归与 `job_test.go` 不在范围之内。
  - 握手证明“没有待处理的文件工作”，不是观测到 goroutine 已阻塞（§13.1 的读法）。
  - 以下三者分别表述，见 §13.5：
    - 请求的 done：这次 `Finish` 已返回，原始 `Final` 已发布；
    - 后台任务的终态：各自最后的状态已发布；
    - goroutine 的实际退出：没有观测。
- **证据**：
  - 本轮是文档收尾，没有重新运行工具模块的测试；固定工具子树 `2866d4609f26e49095d98ab098877d55cdf59a6e` 的证据沿用 §13.4。
  - §13.6 的覆盖限制不变；常规 CI 不运行工具模块。
  - 此前各轮的 NO-GO、失败日志、受控展示与探针原样保留。
- **仍然不变**：
  - 第二阶段、E-10 (ii)、LE-5 ① 与 ②、N2 保持待决；
  - 真实调用者、伪工具、平台控制协议、LC-9 与正式取证都没有实现或运行，没有运行分支，现有的 workflow 不变；
  - 没有宣布任何 G 项满足，没有批准精确例外；
  - 第三批的生产实施与 WP2.5 / M2 的验收都未授权。

## 14. B-159-1 的定向修复：step 5 的包身份（2026-12-03；登记见 review-resolution §215，写代码之前提交）

依据：[Review 159](reviews/codex-review-159.md) §5，负责人 2026-12-03 的授权（review-resolution §214 第 4 ~ 8 条）。授权在 PR #60 的合并核验与 master push CI 成功之后生效（§215）。本节在写代码之前提交；实施的结果追加在本节之后，不改写本节。

### 14.1 起点与范围

| 项 | 值 |
|---|---|
| 分支 | `fix/c9-b159-step5`，从核验之后的远程 `master` 开始 |
| 起点 | `afaa7ca0fe893f6dda0388b6f34a3a381d0fcdcb`（PR #60 的合并提交），树 `b546a35e728b3a962a58274c91a78b65d0dae75c` |
| 工具模块子树 | `755ffc0c2465959fa5528d07b5c079154e8e4feb`（与正式运行的 C 相同） |

- **只处理 B-159-1**：B5 把包交给条件检查时，丢掉了导入方的解析关系。step 5 因此直接对源码中的原拼写判定，把标准库 vendored 的导入判为 J-3。
- **要改的生产代码**只有三处：`internal/cond/cond.go`（类型）、`internal/cond/steps.go`（step 5）与 `internal/collect/b5.go`（填入）。
- **测试**：`internal/cond` 的单元用例；`internal/controls` 中一个新的测试文件，经 `collect.Collect` 走实际的 B5 构造。
- **不改**：
  - 正式入口（`run/`）、正式与专用的 workflow；
  - 实施计划 §12.10 的规则、候选清单、预算与 `spec` 的常量；
  - 依赖；
  - 解码、类型检查与 S、K 的代码；
  - 既有的 LC 变体及其预期。

### 14.2 最小方案（写代码之前写定）

**数据的传递**（B5 → 条件检查）：
- `cond.Pkg` 增加 `Resolution`：该导入方在**本配置**第 3 种调用中的 `Imports` 与 `ImportMap`，原样取自同一条 `decode.Package`。仓库的生产目录不设。
- `cond.Input` 增加两项：
  - `Table`：本配置第 3 种调用的包表。按 `ImportPath` 记 `Standard`、是否有 `Module`、`Dir`，以及这个路径是否出现了不止一次。
  - `GOROOT`：第 1 种调用的 `GOROOT`。A1-c 已经核对它等于守卫的根。
- B5 从同一个 `Result` 填入这些字段：`res.Packages`、`res.Env["GOROOT"]`，以及每个包自己的记录。
- 生产文件的选择不变：每个条件仍用各自的 `Context` 分类。

**step 5 对一条边的判定**：一条边是导入方 p 在条件 c 下编入的文件 n 中的一个导入，原拼写为 s。

1. **s 为 `"C"`**：只在 `c.CgoEnabled` 时允许，与原规则相同。
2. **p 的 `ImportMap` 有 s 这个键**，映射值为 t：这是需要 vendor 解析的边。下面每一项不成立，就各记一条 J-3：
   1. p 是标准库的包。否则记 `mapped import of a non-standard importer`。固定的 Go 1.27.3 只对标准库的导入方做这一改写（`cmd/go/internal/modload/load.go` 的 `stdVendor`），x/sys 等非标准库导入方的映射没有受支持的机制。
   2. t 等于 `vendor/` 加上 s。否则记 `mapped import is not the standard library vendor path`。这是 `stdVendor` 对非 `cmd` 标准库导入方的规则；`cmd/vendor` 与 fips140 的映射不受支持，一律失败。
   3. t 在 p 的 `Imports` 中。否则记 `mapped import not in the importer's Imports`。
   4. t 在 `Table` 中恰好出现一次。否则记 `mapped import target not listed` 或 `mapped import target listed more than once`。这一项不成立时，不做第 5、6 项。
   5. 目标的 `Standard` 为真，且没有 `Module`。否则记 `mapped import target is not a standard library package`。
   6. 目标的 `Dir`（经 `filepath.Clean`）等于 `GOROOT/src/<t>`；`GOROOT` 为空也算不等。否则记 `mapped import target directory differs`。

   六项都成立才允许。
3. **其余的边**：按原规则对原拼写判定。`IsStd(s)`，或 s 为 `golang.org/x/sys`、以 `golang.org/x/sys/` 开头，则允许；否则记原有的 J-3 `import outside standard library and x/sys`，`Detail` 仍是原拼写。

**诊断**：
- 每条失败的 `Item` 是导入方，`Site` 仍是 `step 5 <导入方> <文件> <条件>`；配置在记录的前缀中，与原来相同。
- 第 2 条的失败，`Detail` 写为 `<原拼写> -> <映射值>`。目录不等时另附目标的 `Dir`。

**不做的**：
- 不从其他包或其他配置借用映射：`Resolution` 只是导入方自己在本配置中的记录。
- 不凭 `vendor/` 前缀放行：映射值以 `vendor/` 开头只是第 2 条中的一项，其余各项仍须成立。原拼写本身以 `vendor/` 开头的导入，仍按原规则判定，与修复之前相同。
- 不加 x/crypto、x/net、x/text 的白名单。
- 不删除 J-3，不吞掉原有的错误。阶段门照旧：B5 有失败或未评估时，S、K 不进入。

**跨变体的限定**：
- 映射来自第 3 种调用，即本配置的 GOOS/GOARCH、`nowebui`、cgo=0 的包表。它被用于同一导入方、同一原拼写在两个生产变体中被编入的文件。
- 依据：`stdVendor` 的结果只取决于导入方的路径、原拼写与固定 GOROOT 中目录的存在，与标签和 cgo 无关；目标的身份又在同一配置的包表中核对。
- 所以，只在生产 cgo1 下编入、但同一个包已有该映射的文件（如 Linux 上的 `net/cgo_unix.go`），可以使用这条映射。
- 包表不被当作完备的生产解析器。只在生产变体中出现、而 `ImportMap` 中没有键的拼写，按第 3 条判定：`golang.org/x/...` 仍是 J-3。
- 原有的直接允许项不要求出现在 `Imports` 或包表中：标准库的拼写、x/sys 与 cgo1 中的 `"C"`。

### 14.3 独立的预期（回归先写）

**R-A：经实际 B5 的回归**（`internal/controls/regress159_test.go`）：
- 用 LC5-0 的夹具（R_f 与依赖 Q）加一个夹具 GOROOT，经 `collect.Collect` 运行：伪调用、类型检查开启、候选为空。
- 夹具 GOROOT 中有标准库包 `c9fix/s`、`c9fix/t` 与 `vendor/golang.org/x/c9fix/v`：
  - `c9fix/s/s.go` 不导入任何包，声明主包使用的常量；
  - `c9fix/s/a.go` 导入 `golang.org/x/c9fix/v`；
  - `c9fix/s/c_cgo.go`（`//go:build cgo`）导入 `"C"`、`golang.org/x/c9fix/v`、`errors` 与 `golang.org/x/sys/unix`，只在生产 cgo1 下编入。
- 主包导入 `c9fix/s` 与 Q。第 3 种调用的输出按 cmd/go 的形状构造：`c9fix/s` 的 `Imports` 含 `vendor/golang.org/x/c9fix/v`，`ImportMap` 为 `golang.org/x/c9fix/v → vendor/golang.org/x/c9fix/v`。

| 用例 | 改动 | 修复之后的预期 | 修复之前（`afaa7ca`）的预测 |
|---|---|---|---|
| H1 健康 | 无 | B1 ~ B5、S、K 都进入且成立 | B5 失败：3 条原有的 J-3（`a.go` 在两个生产变体下、`c_cgo.go` 在 cgo1 下），S、K 未评估 → 用例失败 |
| H2 只在 cgo1 下编入的文件 | 同 H1，另外核对 B5 的条件检查结果：`c_cgo.go` 只在 production-cgo1 的 `CgoFiles` 中，在分析条件与 cgo0 下都没有编入 | 这个文件的边确实被判定，而且没有失败 | 有 1 条 J-3 → 用例失败 |
| N1 另一个包没有映射 | 加 `c9fix/t`：`t.go` 不导入 x，`t_cgo.go` 只在 cgo1 下导入 `golang.org/x/c9fix/v`；`t` 没有映射；主包也导入 `t` | B5 恰有 1 条原有的 J-3（`step 5 c9fix/t t_cgo.go production-cgo1`），`s` 不借给 `t`；S、K 未评估 | 另有 `s` 的 3 条 → 用例失败 |
| N2 另一个配置没有映射 | 用该 GOOS 的第二个配置；`a.go` 改为 `a_<第一个配置的 GOARCH>.go`，第二个配置的 `s` 没有映射 | 第一个配置健康；第二个配置恰有 1 条原有的 J-3（`c_cgo.go`，cgo1），S、K 未评估 | 第一个配置有 3 条、第二个配置有 1 条 → 用例失败 |
| N3 映射到域外的第三方 | `s` 的映射改为 `golang.org/x/c9fix/v → example.com/q`，`Imports` 含 Q | 三条边各记 3 条：vendor 路径、不是标准库、目录不等，共 9 条；S、K 未评估 | 3 条原有的 J-3 → 用例失败 |
| N4 映射的目标缺失 | `s` 另有映射 `golang.org/x/c9fix/w → vendor/golang.org/x/c9fix/w`（不在 `Imports`，也不在包表中）；只有 `c_cgo.go` 导入 w | 恰有 2 条：不在 `Imports`、目标没有列出（`c_cgo.go`，cgo1） | 另有 v 的 3 条，w 记为原有的 J-3 → 用例失败 |
| N5 目标的身份矛盾 | 目标 `vendor/golang.org/x/c9fix/v` 的 `Dir` 指向 GOROOT 之外的同样内容 | 三条边各记 1 条“目录不等”；S、K 未评估 | 3 条原有的 J-3 → 用例失败 |
| N6 真正的第三方 | `s` 另有只在 cgo1 下编入的 `x_cgo.go`，导入 `example.com/x`（没有映射） | 恰有 1 条原有的 J-3（`x_cgo.go`，cgo1）；`errors`、x/sys、`"C"` 没有失败；S、K 未评估 | 另有 v 的 3 条 → 用例失败 |

- 预期都写成完整的检查行集合：各项检查的状态与全部失败，按工具的归一化输出比较。
- 健康用例同时核对 B5 之后 S、K 的进入与成立（阶段的准入）。负例核对 S、K 都未评估。
- N3 ~ N5 的夹具保持类型检查一致（目标的文件存在且可以检查），使 step 5 成为唯一的失败位置。
- **修复之前的运行**：R-A 只用既有的 API（`collect.Collect` 与 LC-5 的夹具），可以在旧实现上编译与运行，先在回归先行的代码点上取得结果，用来核对上面的预测。

**R-B：条件检查的单元用例**（`internal/cond`）：
- 直接构造 `Input`，覆盖第 14.2 节的每一项与每个分支：
  - 第 2 条第 1 ~ 6 项各自单独不成立；
  - 第 4 项的“不止一次”；
  - `GOROOT` 为空；
  - 没有 `Resolution`；
  - 第 1、3 条的原有边界。
- R-B 使用新增的字段，**不能在旧实现上编译**，所以不作为旧缺陷的动态复现。它在修复之后运行。

### 14.4 验证安排

- **工具链**：本机固定的 go1.27.3（`toolchain@v0.0.1-go1.27.3.windows-amd64`，`go.exe` 的 SHA-256 `83b7ba66215e696414fa49462d0db2da4f4cf15c7bebd42f0b189fa04866999d`，与第二阶段的记录相同）。环境：`GOTOOLCHAIN=local GOPROXY=off GOWORK=off GOFLAGS=`。
- **回归先行的代码点**：只加 R-A，生产代码与 `afaa7ca` 相同。
  - 运行 `go test -count=1 -v -run 'TestR159' ./internal/controls/`，记录每个用例的结果，与第 14.3 节的预测逐项比较。
  - 预测不符时如实记录，不改预期去迎合结果。
- **修复的代码点**，依次运行：
  1. R-A 与 R-B 的定向测试；
  2. 工具模块的全量测试 `go test -count=1 -v ./...`（Windows 原生）；
  3. 静态检查：三个 GOOS × 三种标签集合（无标签、`c9evidence_run`、`c9evidence_realcall`）的 `go vet`、`gofmt -l`、`go mod verify`，以及正式入口只编译不运行；
  4. 交叉编译的 linux/amd64 测试二进制在 WSL 中运行。它只含伪工具、接缝与构造的快照，与第二阶段本机验证 6 的做法相同。
- **证据**：命令、代码点（HEAD、树、工具模块子树）、退出状态与完整日志，保存在 `docs/evidence/wp2.5-c9-b159/` 下，每次运行一个目录，带 `SHA256SUMS`。
- **常规 CI**：修复 PR 的常规 CI 不运行工具模块，与上面的本机证据分开报告。
- **不运行**：正式入口、采集器的真实 Go 调用、夹具上的真实调用、`c9-tool-test.yml` 与 `c9-evidence.yml`。
- **静态夹具**：R-A、R-B 的夹具都是构造的，不从正式运行的原始材料中提取。原始材料不改写。离线的验证不是新的正式取证，也不追认 run 46941725474 有效。

### 14.5 停止与报告

以下情况都停下报告，不自行扩大范围：
- 修复需要改动第 14.1 节之外的代码；
- 需要改变 §12.10 的规则、候选清单、预算或 workflow；
- 需要新增真实调用。

验证失败时保留日志。属于本节方案之内的问题，在本 PR 内修正，并在结果中记录偏离；之外的问题停下报告。

### 14.6 实施的结果：提交与代码点（2026-12-03；以下各小节在实施之后追加，§14.1 ~ §14.5 不变）

| 提交 | 内容 | 工具模块子树 |
|---|---|---|
| `655cc28` | 登记：review-resolution §215 与本节 §14.1 ~ §14.5，只有文档，写代码之前提交并推送 | `755ffc0`（不变） |
| `0da01fe` | 回归先行：只加 R-A（`internal/controls/regress159_test.go`），生产代码与 `afaa7ca` 相同 | `45ddbc2` |
| `a36ff74` | 修复与 R-B：`internal/cond/cond.go`、`steps.go`、`internal/collect/b5.go`，以及 `internal/cond/step5_test.go` | `e1fd351` |

本节与证据目录在 `a36ff74` 之后另行提交，只有文档与证据，不改代码。

### 14.7 回归先行：旧实现上的结果（本机验证 local-1）

- 在 `0da01fe` 上，R-A 的 7 个测试函数（8 个用例）都失败，与 §14.3 的预测逐项一致。
- A、B1 ~ B4 都成立，差异都在 B5 的 step 5。旧实现对 `golang.org/x/c9fix/v` 的三条边各记一条原有的 J-3：`a.go` 在两个生产变体下，`c_cgo.go` 在 cgo1 下。S、K 未评估。
- N3 ~ N6 另有预测中各自的边：N4 的 w 记为原有的 J-3，N6 的 `example.com/x` 记为原有的 J-3。
- N2 的第二个配置在旧实现上已经是预期的 1 条 J-3。所以 N2 在旧实现上失败，只是因为第一个配置。
- H2 的分类核对在旧实现上已经成立：`c_cgo.go` 只在 production-cgo1 的 `CgoFiles` 中。H2 的失败只来自这个文件的那条 J-3。
- 在提交 `0da01fe` 之前，同一份测试内容在本机试跑过一次，用来确认夹具能走通，结果相同。之后测试没有改动。
- R-B 使用新增的字段，不能在旧实现上编译，没有作为旧缺陷的动态复现。

### 14.8 实现与 §14.2 的对照

- **按登记实现**：
  - `cond.Pkg.Resolution`、`cond.Resolution`、`cond.Listed`，以及 `cond.Input` 的 `Table` 与 `GOROOT`；
  - step 5 的判定由 `edge5` 与 `vendorEdge` 完成，次序与 §14.2 相同：先看 `"C"`，再看映射，最后用原规则。
- **两处细节**：
  - 包表由本配置的全部 `res.Packages` 构造，不只是闭包。同一路径出现不止一次，就记为 `Duplicate`。
  - `Resolution` 也设在第三方包上。step 5 只读取标准库与 x/sys 包的这一字段，第三方包上的值不被使用。
- **“目录不等”的 `Detail`**：写为 `<原拼写> -> <映射值>; Dir <目标的 Dir>, want <GOROOT/src/映射值>`，比登记多写了期望的目录。
- **原规则**：没有映射的边，与修复之前逐字相同，`Kind` 为 `import outside standard library and x/sys`，`Detail` 为原拼写。`"C"` 的处理与修复之前等价：`IsStd("C")` 为假，不开 cgo 时记原有的 J-3。
- **没有改动**：
  - 正式入口、workflow、`spec`、候选与预算；
  - 解码、类型检查、S 与 K；
  - 既有的 LC 变体及其预期；
  - 依赖（`go mod verify` 成立）。

### 14.9 修复之后的结果（本机验证 local-2，`a36ff74`）

| 验证 | 结果 |
|---|---|
| 定向：R-A 与 R-B | 退出 0；10 个测试函数、12 个子测试都 PASS |
| 工具模块全量（Windows 原生） | 退出 0。PASS：顶层 247 条、子测试 313 条；0 条 FAIL；6 条 SKIP，与本机验证 6 相同 |
| 静态检查 | 三个 GOOS × 三种标签集合的 `go vet`、`gofmt -l`、`go mod verify` 与正式入口的编译，每一步都退出 0 |
| WSL 中的 linux/amd64 | 14 个包都退出 0。PASS：顶层 252 条、子测试 314 条；没有 FAIL 或 SKIP。顶层测试的集合与 Windows 相同 |

- 与本机验证 6 相比，顶层多了 10 个测试函数（R-A 的 7 个与 R-B 的 3 个），子测试多了 12 个（`TestStep5VendorEdges`）。
- 日志、脱敏副本的说明与重跑的记录，见[证据目录](evidence/wp2.5-c9-b159/README.md)。
  - 静态检查重跑过一次：第一次的逐步退出码行写法不准。
  - WSL 一共运行了四次：前两次是脚本的路径错误，没有运行测试；第三次的日志被 stderr 覆盖了一段字节。
  - 这几次重跑都不涉及被测代码的改动。
- **补充的离线核对**（不经过 B5）：`offline/mapped_edges.py` 只读 run 46941725474 已提交的 ZIP，对六个配置的全部 `ImportMap` 条目核对第 2 条的六项。
  - 每个配置 29 或 30 条，全部成立。
  - 三个 amd64 配置各有 1 条 vendored 的 x/sys：`vendor/golang.org/x/crypto/chacha20poly1305` 对 `golang.org/x/sys/cpu` 的导入。修复之前它按 x/sys 的直接允许项通过，修复之后按映射核对，同样成立。

### 14.10 对生产变体、映射缺失与身份核验的处理

- **生产变体**：
  - 文件的选择仍由每个条件各自的 `Context` 决定。
  - 映射取自同一导入方在本配置中的第 3 种调用；只在生产变体中编入的文件，用同一导入方对同一原拼写的映射（H2）。
  - 映射中没有的原拼写，按原规则判定（N1、N2、N6）。
- **映射缺失**：
  - 映射不会从其他包借用（N1，R-B 的 `TestStep5MappingNotLent`），也不会从其他配置借用（N2）。
  - 映射到的目标不在 `Imports` 或包表中，各记一条失败（N4，R-B 第 3、4 项）。
- **身份核验**：以下各项各记一条失败：
  - 映射值不是 `vendor/` 加原拼写；
  - 目标不是标准库或带 Module；
  - 目标的目录不在 `GOROOT/src` 下；
  - 目标出现不止一次；
  - `GOROOT` 为空；
  - 导入方不是标准库。

  依据：N3、N5 与 R-B 第 1、2、4 ~ 6 项。
- **阶段门**：负例中 B5 都失败，S、K 都未评估；健康的用例中 B5、S、K 都进入且成立（H1）。

### 14.11 尚未动态验证的接点与剩余的限制

- **没有在真实输入上运行修复之后的 B5**。真实的固定 Go 1.27.3 输出没有再经过修复之后的条件检查，因为没有授权真实调用或正式运行。
  - 修复对 run 46941725474 的 648 条 J-3 会怎样判定，只有两项依据：一是 Review 159 的离线还原，二是第 14.9 节对映射条目的离线核对。
  - 这两项都不经过 B5，也不确认哪些文件在生产变体中编入。
- **S、K 在真实的 R 上仍然没有运行过**。第三方的对象扫描（含 `modernc.org/libc`）与对照在 120 秒预算内的耗时与结果，仍然未知；它们是下一次正式取证才能回答的问题。
- **本机不是三平台的证据**：
  - 本机只有 Windows 原生与 WSL 中的 linux/amd64，没有 macOS，也没有 `-race`。
  - 专用的 `c9-tool-test.yml` 没有运行。
  - 修复 PR 的常规 CI 不运行工具模块。
- **比修复之前更严格的地方**（有意的，与 Review 159 的限定一致）：
  - 有映射的 x/sys 原拼写，现在按映射核对，不再按原拼写直接通过。
  - x/sys 等非标准库导入方的任何映射、`cmd/vendor` 与 fips140 的映射，都会失败。
  - 在这次真实输出中，只有第 14.9 节所列的那 1 条 x/sys 映射，它成立；后两类没有出现。
- **Windows 的目录比较**：比较的是同一个 `go` 给出的 `GOROOT` 与包的 `Dir`。F-1 的 junction 安排下，这次真实输出中两者都指向目标盘，离线核对成立；其他的安装布局没有验证。
- **原拼写本身以 `vendor/` 开头的导入**：仍按修复之前的 `IsStd` 规则通过，没有改变，也没有新增测试。
- **B-159-1 的状态**：已修复，待独立复审，不自行关闭。

## 15. B-159-1-R 的定向修复：非标准库导入方不截断同一条边的其余核对（2026-12-06；登记见 review-resolution §217，写代码之前提交）

依据：[Review 160](reviews/codex-review-160.md) §3、§5，负责人 2026-12-06 的授权（review-resolution §217）。本节在写代码之前提交；实施的结果追加在本节之后，不改写本节。第 14 节不改。

**当前状态**：B-159-1 的主因已修复（第 14 节），但 Review 160 指出的残余阻塞 B-159-1-R 尚未关闭。

### 15.1 起点与范围

| 项 | 值 |
|---|---|
| 分支 | `fix/c9-b159-step5`（PR #61），在旧最终 HEAD 之后继续提交 |
| 起点 | `a6d20af09150810bca2d9052e3462e13af6714bd`，树 `a3fbfbbc64980a08942196120920496cb3bc5a9d`，base `afaa7ca` |
| 工具模块子树 | `e1fd351960295f41509dd7bae5de9a5a2e4d38bc` |

- **B-159-1-R**：`vendorEdge`（`internal/cond/steps.go`）发现导入方不是标准库的包，记下第 1 项之后立即返回，同一条边的第 2 ~ 4 项不再核对。记录因此分不清“只有导入方不合格”与“映射、`Imports`、包表也有问题”。
- **N-160-1**（非阻塞）：R-A 的比较器 `r159Compare` 在已排序的行不等时，只用两个布尔集合查缺项与多出的项。实际只多出一条已有行的重复时，不报错。
- **要改的生产代码**只有 `internal/cond/steps.go` 的 `vendorEdge`。
- **要改的测试**：
  - `internal/controls/regress159_test.go` 的 `r159Compare`（N-160-1）；
  - 新文件 `internal/controls/regress160_test.go`（经实际 B5 的组合反例与比较器的对照）；
  - `internal/cond/step5_test.go` 的 `TestStep5VendorEdges` 增加用例。
- **不改**：
  - 允许的范围、分类规则与 B5 的拒绝条件；
  - 正式入口、正式与专用的 workflow；
  - §12.10 的规则、候选清单、预算、依赖与 `spec` 的常量；
  - 解码、类型检查、S 与 K；
  - 首次正式运行的证据；
  - 既有的测试预期。

### 15.2 最小方案（写代码之前写定）

`vendorEdge` 对一条有映射的边，依次核对第 14.2 节第 2 条的六项，把每一项的失败累积起来：

1. 导入方不是标准库的包：记下 `mapped import of a non-standard importer`，**不返回**，继续核对。
2. 映射形式：映射值不等于 `vendor/` 加原拼写，就记一条。
3. 映射值不在导入方的 `Imports` 中，就记一条。
4. 映射值在本配置的包表中没有出现，或者出现了不止一次，就记一条，然后结束这条边。此时保留前面已有的失败，不判定第 5、6 项：它们只能针对唯一的目标，这时没有结论，不记失败。
5. 目标唯一时，核对 `Standard` 与 `Module`。前面各项已经失败，也照样核对。
6. 目标唯一时，核对 `Dir`，同样照样核对。

- 每条失败的诊断不变：
  - 配置在记录的前缀中；
  - `Item` 是导入方，`Site` 是 `step 5 <导入方> <文件> <条件>`；
  - `Detail` 是 `<原拼写> -> <映射值>`，目录不等时另附目标的 `Dir` 与期望的目录。
- 条件全部成立时仍然允许。导入方不是标准库的包时，第 1 项必然失败，所以这条边不可能通过，与修复之前相同。
- 没有映射的边、`"C"` 与原规则，都不改。

**N-160-1 的处理**：
- `r159Compare` 改为把两份行序列各自排序后逐行比较。只要不完全相同，就必定报差异。
- 差异按每一行的出现次数写出：实际次数与预期次数不等的行，各报一条。多出的重复行、缺少的行与内容不同的行，因此都会报出；只是顺序不同则没有差异。
- 比较的逻辑放在一个不依赖 `testing.T` 的函数中，供小型对照直接调用。既有用例的预期不变。

### 15.3 独立的预期（回归先写）

**R-A′：经实际 B5 的组合反例**（`internal/controls/regress160_test.go`，Review 160 第 3 节的形状）：
- **夹具**：在第 14.3 节的健康夹具（H1）之上，加一个依赖模块 `golang.org/x/sys` v0.1.0。它位于夹具的模块缓存中，有一个包 `golang.org/x/sys/c9`：
  - `c9.go` 不导入任何包，声明主包使用的常量；
  - `c_cgo.go`（`//go:build cgo`）导入 `"C"` 与 `golang.org/x/c9fix/w`，只在生产 cgo1 下编入。
- **模块的核对**：模块的 h1 与 go.mod 的 h1 在工具之外独立算出（`dirhash` 的 Hash1 算法）。这个算法先用 Q 的两个既有哈希核对过：
  - 模块：`h1:R/kh1z2ikygiuM1IWurvMuFUJiQznJKejLnmpN7zJRg=`
  - go.mod：`h1:eDnMOwurel3oig4cVhEyo0CBjruPCG0pySG6biBkI5c=`

  R_f 的 `go.mod` require 这个模块，`go.sum` 有它的两行。主包另外导入 `golang.org/x/sys/c9`。
- **第 3 种调用**中 `golang.org/x/sys/c9` 的记录：
  - `Module` 为上述模块；`GoFiles` 为 `c9.go`；`Imports` 为空；
  - `ImportMap` 为 `golang.org/x/c9fix/w → example.com/outside`。这个目标既不在 `Imports` 中，也不在包表中。
  - 其余记录与 H1 相同。
- **修复之后的预期**：
  - B5 恰有 4 条 J-3，都在 `step 5 golang.org/x/sys/c9 c_cgo.go production-cgo1`，`Detail` 都是 `golang.org/x/c9fix/w -> example.com/outside`：
    1. `mapped import of a non-standard importer`
    2. `mapped import is not the standard library vendor path`
    3. `mapped import not in the importer's Imports`
    4. `mapped import target not listed`
  - 没有关于目标的 `Standard`、`Module` 或 `Dir` 的失败。
  - 其余检查都成立；B5 失败，S、K 未评估。
  - `c9fix/s` 的 vendored 边仍然没有失败（标准库 vendor 的健康对照）。
- **修复之前**（生产代码与 `a6d20af` 相同）**的预测**：只有第 1 条；第 2 ~ 4 条缺失；没有多出的行。用例失败，而且只因为这三条诊断缺失。

**R-B′：条件检查的单元用例**（`internal/cond/step5_test.go`，加入 `TestStep5VendorEdges`；只用已有的字段，能在旧实现上编译）。导入方都是 x/sys 的包，三条边（`a.go` 在两个生产变体下，`c_cgo.go` 在 cgo1 下）各自：

| 用例 | 输入 | 修复之后，每条边的失败 | 修复之前的预测 |
|---|---|---|---|
| 第 1 ~ 4 项同时不成立 | 映射到 `example.com/outside`，不在 `Imports` 中，不在包表中 | 第 1、2、3 项与“没有列出”，共 4 条；没有第 5、6 项 | 只有第 1 项 |
| 第 1、4 项：目标不止一次 | 正确的映射与 `Imports`，目标在包表中标为重复 | 第 1 项与“不止一次”，共 2 条；没有第 5、6 项 | 只有第 1 项 |
| 第 1 ~ 6 项：目标唯一，但样样不合 | 映射到 `example.com/outside`，不在 `Imports` 中；目标在包表中唯一，不是标准库、有 Module、`Dir` 在 GOROOT 之外 | 第 1、2、3、5、6 项，共 5 条 | 只有第 1 项 |

- 既有的单项用例保持不变，包括“第 1 项：导入方不是标准库，其余五项都成立”（每条边恰好 1 条）与健康用例。

**比较器的对照**（`regress160_test.go`）：

| 对照 | 预期 |
|---|---|
| 相同的行，只是顺序不同 | 没有差异 |
| 实际多出一条已有行的重复 | 有差异 |
| 实际少一行 | 有差异 |
| 实际有一行的内容不同 | 有差异 |
| 预期中某行重复，实际只有一条 | 有差异 |

修复之前，比较器的对照与 `r159Compare` 的修改一起提交，在两个代码点上都应通过。既有的 R-A 用例改用新的比较器之后，在两个代码点上的结果都应与改动之前相同：旧实现上全部通过，修复之后也全部通过。

### 15.4 验证安排

- **工具链与环境**：与第 14.4 节相同，本机固定的 go1.27.3，`GOTOOLCHAIN=local GOPROXY=off GOWORK=off GOFLAGS=`。
- **回归先行的代码点**：只加测试（R-A′、R-B′、比较器的修改与对照），生产代码与 `a6d20af` 相同。
  - 运行 `go test -count=1 -v -run 'TestR159|TestR160|TestStep5' ./internal/controls/ ./internal/cond/`。
  - 逐项与第 15.3 节的预测比较；预测不符时如实记录，不改预期迎合结果。
- **修复的代码点**，依次运行：
  1. 同样的定向测试；
  2. 工具模块的全量测试（Windows 原生）；
  3. 静态检查：三个 GOOS × 三种标签的 `go vet`、`gofmt -l`、`go mod verify`、正式入口只编译不运行；
  4. 交叉编译的 linux/amd64 测试二进制在 WSL 中运行。
- **证据**：
  - 保存在 `docs/evidence/wp2.5-c9-b159/` 下的新目录：`local-3` 是回归先行，`local-4` 是修复之后。
  - 原有的 `local-1`、`local-2` 不动。
  - 每份日志的开头写明被测的 HEAD、树与工具模块子树。
- **推送与常规 CI**：全部完成之后一次推送，取得新最终 HEAD 的常规 CI。旧 HEAD 上 attempt 2 的成功不能替代它。常规 CI 不运行工具模块，与本机证据分开报告；失败就保留结果并暂停，不自行重跑。
- **不运行**：正式入口、采集器或夹具的真实调用、`c9-tool-test.yml` 与 `c9-evidence.yml`。

### 15.5 停止与报告

以下情况都停下报告，不自行扩大范围：
- 修复需要改动 `vendorEdge` 以外的生产代码；
- 需要改变允许的范围、分类规则、B5 的拒绝条件、预算、候选或 workflow；
- 需要放宽既有的预期；
- 需要新增真实调用。

R-A′ 的夹具如果因为与 step 5 无关的原因不能只在 step 5 失败（例如模块或类型检查的核对），就在本节的范围内调整夹具，使 step 5 成为唯一的失败位置，并在结果中记录这一偏离；预期本身不改。

### 15.6 实施的结果：提交与代码点（2026-12-06；以下各小节在实施之后追加，§15.1 ~ §15.5 不变）

| 提交 | 内容 | 工具模块子树 |
|---|---|---|
| `1977df4` | 原样归档 Review 160 | `e1fd351`（不变） |
| `829d1e7` | 登记：review-resolution §217 与本节 §15.1 ~ §15.5，以及 run 47121469533 的 CI 材料（`docs/evidence/wp2.5-c9-b159-ci/`）。只有文档与证据，写代码之前提交 | `e1fd351`（不变） |
| `794fea8` | 回归先行：R-A′、R-B′、`r159Compare` 的修改与比较器的对照。生产代码与 `a6d20af` 相同 | `af6b358` |
| `bc5e37d` | 修复：只改 `internal/cond/steps.go` 的 `vendorEdge` | `1855c2f` |

本节与证据在 `bc5e37d` 之后另行提交，只有文档与证据，不改代码。本轮的提交在全部完成之后一次推送。

### 15.7 回归先行：旧实现上的结果（本机验证 local-3）

在 `794fea8` 上运行定向测试，退出 1，结果与第 15.3 节的预测逐项一致：
- **R-A′**（`TestR160XSysCombined`）失败，只缺 3 行：第 2、3 项与“目标没有列出”。没有多出的行。
  - 第 1 项那一行已经存在。
  - 其余各项检查都成立，S、K 未评估。
  - `c9fix/s` 的 vendored 边没有失败。
  - 所以失败只来自同一条边上缺失的诊断。
- **R-B′** 的三个用例都失败，每条边都只有第 1 项。
- 其余全部通过，与预测相同：
  - 比较器的对照（`TestR160CompareStrict`）通过。
  - 既有的 R-A（`TestR159*`）改用新的比较器之后仍全部通过。
  - 既有的 R-B 用例全部通过，包括“第 1 项：导入方不是标准库”的单项用例。
- **试跑**：在提交 `794fea8` 之前，同一份测试内容在本机试跑过一次，用来确认夹具能走通，结果与这里相同。之后测试没有改动。
  - x/sys 模块的夹具第一次就通过了 I-2 ~ I-4 与类型检查，所以第 15.5 节所说的夹具调整没有发生。

### 15.8 实现与 §15.2 的对照

- **按登记实现**：`vendorEdge` 中第 1 项不成立时，记下失败之后不再返回，接着核对第 2 ~ 4 项。
  - 目标在包表中没有出现或不唯一时，保留已有的失败并结束这条边，不判定第 5、6 项。
  - 目标唯一时，照常核对第 5、6 项。
- **没有改动**：
  - 诊断的字段（`Item`、`Site`、`Detail`）、`edge5`、原规则与 `"C"` 的处理；
  - B5、阶段门与其余生产代码；
  - 正式入口、workflow、依赖、预算、候选与 `spec`。
- **测试侧**：
  - `r159Compare` 改为调用新的 `r159Diff`：两份行序列排序之后逐行比较，不同时按每一行的出现次数报出差异。
  - 既有的预期没有改动。

### 15.9 修复之后的结果（本机验证 local-4，`bc5e37d`）

| 验证 | 结果 |
|---|---|
| 定向：R-A、R-A′、R-B、R-B′ 与比较器的对照 | 退出 0；12 个顶层测试、15 个子测试都 PASS |
| 工具模块全量（Windows 原生） | 退出 0。PASS：顶层 249 条、子测试 316 条；0 条 FAIL；6 条 SKIP，与 local-2 相同 |
| 静态检查 | 三个 GOOS × 三种标签集合的 `go vet`、`gofmt -l`、`go mod verify` 与正式入口的编译，每一步都退出 0 |
| WSL 中的 linux/amd64 | 14 个包都退出 0。PASS：顶层 254 条、子测试 317 条；没有 FAIL 或 SKIP。顶层测试的集合与 Windows 相同 |

- 与 local-2 相比，Windows 上顶层多了 2 个测试函数（`TestR160XSysCombined`、`TestR160CompareStrict`），子测试多了 3 个（R-B′）。其余顶层测试的集合相同。
- **R-A′**：同一条边恰有 4 条 J-3，内容与数量都与预期逐项相同；B5 失败，S、K 未评估。
- **R-B′**：每条边各有 4 条、2 条与 5 条，与预期相同。只有目标唯一的那个用例，有关于目标的失败。
- 日志与脱敏副本的说明，见[证据目录](evidence/wp2.5-c9-b159/README.md)的 local-3、local-4。

### 15.10 尚未动态验证的接点与剩余的限制

- **在真实输入上**：修复之后的 B5 仍然没有在真实的固定 Go 1.27.3 输出上运行。run 46941725474 的真实输出中，没有非标准库导入方的映射，所以这次修复不改变对那次输出的判定，见第 14.9 节的离线核对。
- **S、K**：在真实的 R 上仍然没有运行过，120 秒预算内的耗时与结果未知。
- **平台**：本机只有 Windows 原生与 WSL 中的 linux/amd64，没有 macOS，也没有 `-race`。`c9-tool-test.yml` 没有运行。修复 PR 的常规 CI 不运行工具模块。
- **x/sys 夹具**：这是一个构造的模块（`golang.org/x/sys` v0.1.0 中的 `c9` 包），只用来让 x/sys 导入方走到 step 5。它不代表真实的 x/sys，也不说明真实的 x/sys 会有这样的映射。
- **比较器**：只改了 R-A 的 `r159Compare`。其他测试文件中的比较方式没有检查，也没有改动（不扩大范围）。
- **状态**：B-159-1-R 已修复，待 Review 161 独立复审，不自行关闭。
