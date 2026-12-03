# Review 159 · PR #60 首次 C-9 正式取证的结果审查

审查日期 2026-12-03。对象为正式运行 `46941725474` 的 attempt 1 和记录提交 `b110aa0`。

## 1. 裁定

| 对象 | 独立裁定 |
|---|---|
| Ubuntu、macOS、Windows 三个正式作业 | **工具各自输出 `2 incomplete`，证据完整性各自通过，审查后各为第 1 级「无效」**。六个配置的 B5 都以错误的包身份拒绝了合法导入，S、K 没有作出判定。本次不能用于判断实际依赖与候选清单的关系。 |
| step 5 | **B-159-1，确认工具实现缺陷**。阻塞把本次运行用作完整正式取证。建议另案定向修复条件检查的包身份传递与消费。 |
| PR #60 | **作为失败运行的原始记录，技术 GO，建议作为失败记录合并。** 九份原始材料均在 Git 中，能复算失败并独立作出不同于工具输出的判定。建议在授权的归档收尾中追加本次独立裁定并链接本报告，保留原始输出、README 当时的判断和全部哈希。无需等工具修复或另一次成功运行才能保存这次失败。 |
| 可保留的证据 | 运行身份、三平台实际调用、已完成的检查与适用对照、此次 Windows PATH 接线、记录完整性及提前停止耗时。完整扫描、候选差异、异常清理的一般保证和完整运行预算仍无本次结论。 |

第 1 级的依据是缺陷支配了**全部六个配置通往取证目标的共同门槛**。如果 B5 报告的是真实的域外导入，第 2 级可以解释为输入未满足计划前提。这里逐项还原后，648 条 J-3 全是被允许的标准库导入，余下 12 条全是由 B5 派生的 S／K 未评估。把本次当作一次正确实施规则后得到的「未完成」，会给被分析对象赋予实际不存在的失败事实。能解释工具为何停下，不意味着它回答了正式取证问题。独立审查适用 §7.1 第 1 级；无法从剔除这些错误后反推出 3、4 或零发现。[限定取证计划 §6～§7](../wp2.5-c9-limited-evidence-plan.md)

## 2. 哪次运行获得授权

| 身份 | 实查值 |
|---|---|
| 运行分支、base、远程 master、正式 C | `evidence/c9-run-1`、`64a2951d161ac916f32860e7e3296468dc6456b0` |
| T = tree(C) | `44077c3a2a3a6437d95b86cb61239f8d63faa444` |
| C 中工具模块、正式 workflow | `755ffc0c2465959fa5528d07b5c079154e8e4feb`、`a05145b14329b6e58e4ec961d8f151d7ef47e628` |
| §212 登记提交 | `cff9d0c0ff048621ea554fc09310533406875017`，父为 C |
| 记录分支、PR head | `record/wp2.5-c9-run-1`、`b110aa04a1dfc25bc762cfd2611d829bcc6cd04f`，父为登记提交 |
| 记录树 | `a26929063f5874b91ba49ade231cf5cc26a0961d` |
| 常规 PR CI 检出 | `4d05daa61874c4736c54f9f218331b736efcd0b3`，父依次为 C、记录 HEAD，树等于记录树 |

开始时本地在记录分支，工作区干净，PR 与远端 refs 相符。GitHub 仓库活动显示，12 月 2 日 **18:32:59 UTC** 建立指向登记提交的记录分支，**18:33:23 UTC** 才建立指向 C 的运行分支。两次事件的旧值均为零；§213 的 18:33:19 是推送端报告的时刻。正式 run 于 18:34:04 UTC 创建，事件为 push、run_number 1、attempt 1、failure。之后更新的是记录分支。运行及作业 API、分支活动和本地 reflog 支持「先登记，再按固定 C 触发一次」。由 §212 确认 FR-1～FR-8、两项 N2、仅适用于本次的正式 E-10(ii)，以及不采用自动延续授权的 LE-8。[决定与结果 §212～§213](../review-resolution.md) · [正式运行](https://github.com/XKHoshizora/specmetry/actions/runs/46941725474)

在两个相邻提交上分别对 `review-resolution.md` 的 Git blob 作前缀比较，原有 1,556,829 字节全部保留，登记后 1,567,756 字节全部保留，结果提交为 1,576,273 字节。新增部分分别从 §212、§213 起。C 至记录 HEAD 的增量为证据目录、处理记录和三个状态文档；限定计划只有状态及 §12 的后续决定注记，工具、workflow、依赖和运行规则均无变更。Review 156 的第二阶段实现结论、Review 157／158 的准备与 Windows 接线结论分别沿用原范围。[Review 156](codex-review-156.md) · [Review 157](codex-review-157.md) · [Review 158](codex-review-158.md)

## 3. 证据保全与逐作业复算

从记录 HEAD 的 Git 对象清点证据目录，共 13 个文件。九份原始材料是三份元数据、三份作业日志、三个 ZIP。另四份是 README、两份摘要清单及目录内的 `.gitattributes`。工作区文件逐字节等于各自的 Git blob，`SHA256SUMS` 恰好覆盖除自身以外的 12 项。目录内 `* -text` 的实际属性为 unset，ZIP、行尾和控制字节均保留。以下摘要均由本次重新计算。[证据索引](../evidence/wp2.5-c9-run-1/run-46941725474/README.md) · [文件清单](../evidence/wp2.5-c9-run-1/run-46941725474/SHA256SUMS) · [成员清单](../evidence/wp2.5-c9-run-1/run-46941725474/ARTIFACTS.sha256)

| 作业 / job ID | artifact ID | ZIP 字节 | ZIP SHA-256 | manifest SHA-256 |
|---|---:|---:|---|---|
| Ubuntu / 143677856720 | 15639983590 | 1,691,493 | `4bbb485dc332a948617450502133f2cb4f72577c07707109c92214f2fd1c794f` | `3027ad19657f251eb71c22eda67989480f860d9135f28ab568972af11735cbb7` |
| macOS / 143677856643 | 15639998464 | 1,715,411 | `6541576f87043e9cd9b3e58727a5b37c0fbde3921b428593e3b137b30ac63897` | `76e1540ab9364a83c8c48dd1498775ff10781d15fdc6a3fffaa798338ddb2a42` |
| Windows / 143677856749 | 15639913845 | 1,670,578 | `719b91407a93bc03e59c8cd6f44ec9db77036fbb14cac87b2b234bcad912bec8` | `c5fe2ab54684e1067a9f4c7f44871c55482cbc7f68898f90a49f16033ac7ceb7` |

- **§6.3，三平台分别成立。** 检出日志的 Git 提交打印、身份步骤的 HEAD、树、模块和 workflow，分别符合 C、T 与固定 blob。身份步骤对 push 的 `GITHUB_SHA` 检查成功。逐 ZIP 读取 `raw.jsonl/identity/run`，其中 `GITHUB_SHA` 与 `GITHUB_WORKFLOW_SHA` 都是 C，ref 是运行分支，`GITHUB_WORKFLOW_REF` 是 `XKHoshizora/specmetry/.github/workflows/c9-evidence.yml@refs/heads/evidence/c9-run-1`。在线 job、artifact 的 run ID 和 head SHA 也相符。
- **§6.5，三平台分别成立。** 每份 ZIP 的实际长度、SHA-256 同时吻合当前 artifact API 和本作业上传日志打印的最终大小、ID 与 digest。离线读全体成员，CRC 正常，每包恰有四份 JSONL 与一份 manifest，无重复或额外成员。15 个成员的实际哈希均与成员清单相等。每份 manifest 四行逐项对应文件名、字节数及哈希，并逐项等于该作业的四条 `record` 行；manifest 的实际字节数与哈希匹配日志 `manifest` 行。每个日志各有且仅有一条暂定行、一条带上表哈希的终结行。
- **收取过程也有独立旁证。** 查到第一次 `run1-raw` 的三份元数据，与第二次 `run1-raw2` 以及 Git 中对应文件逐字节一致；第二次的全部九件均匹配 Git。首次请求 macOS job 143677856643 日志的原工具回执为退出 1，报告 terminal escape sequences 并提示该开关。gh 2.105.0 的帮助和固定版本源码表明，对未加工的非 JSON 响应，此开关放行输出复制。第一次的元数据只能佐证元数据本身。[gh 2.105.0 输出分支](https://github.com/cli/cli/blob/v2.105.0/pkg/cmd/api/api.go#L541-L554)
- **三份日志另外比对。** 本次从三个 job 日志端点独立取得全文，保留 BOM、CRLF 和 ESC，按 UTF-8 重建字节后，Ubuntu 为 77,941 字节、SHA-256 `fa3b282f…2010e`；macOS 为 79,420 字节、`37899316…219`；Windows 为 82,561 字节、`b9f54888…6ad`。三份均与归档的完整摘要相同。Windows 有 596 处 CRLF、148 个 ESC；另两份各有 86 个 ESC。以上支持本次端点交付字节的保全，不作运行环境或 runner 内部原始输出流的认证。

## 4. 工具输出与可保留的观察

| 平台与两个分析配置（依运行顺序） | step 5 J-3 | 失败项 / 未决项 | 对照 命中 / 不适用 | TestEvidence 耗时 | 工具结论 → 审查结论 |
|---|---|---|---|---|---|
| Ubuntu：linux/amd64、linux/arm64 | 109 + 107 | 220 / 0 | 118 / 0 | 6.78 s | 2 → **1** |
| macOS：darwin/arm64、darwin/amd64 | 108 + 110 | 222 / 0 | 109 / 9 | 10.78 s | 2 → **1** |
| Windows：windows/amd64、windows/arm64 | 108 + 106 | 218 / 0 | 109 / 9 | 11.74 s | 2 → **1** |

1. 三份日志都写出 `provisional 2 incomplete` 与 `end manifest-sha256 … provisional 2 incomplete`。六个配置中，B5 之前的 25 个检查均进入且成立；各配置另有 S、K 两项未评估。按来源、文件、配置、原因及出现次数核对，B5 失败集合与 closeout 的 J-3 集合相等，closeout 的完整原因集合逐项等于日志失败行。测试函数 `TestEvidence` PASS，快照的 `m.Run=0`；正式 TestMain 以 Finish 的退出码结束，结论 2 在固定源码中对应 1。三个包均 FAIL，三个 Collect 步骤分别记录退出码 1，之后的上传均成功。[正式入口](../../prototype/c9evidence/run/run_test.go) · [退出码](../../prototype/c9evidence/internal/chain/chain.go)
2. 每作业两种 GOARCH 各有 `env`、T2、包列表三次实际调用，共 18 次。逐条核过 stdout/stderr 字节与摘要、四个准入、Start／Wait 返回、正常退出码 0、两个 EOF、四个管道端关闭确认、终态与零未决任务。Linux 每次 pidfd 唯一关闭；三平台均无终止请求、信号、真实调用故障或清理未知记录。三份 runner 日志最后的 `Cleaning up orphan processes` 均未列出进程。它不提供后代普查、回收身份或异常路径验证。一次运行的 FR-3 信任范围维持 §212 所定。
3. `controls.jsonl` 每作业恰有 118 个实例，分别是 LC-2／3／4／5／6／7／8／9 的 3／4／77／8／3／1／2／20 项。适用实例均记录 hit、terminal、timely，外层准备与清理错误均空。macOS、Windows 各九个 Linux pidfd 变体记录 `not-applicable`，没有被计作已执行的终态或命中。LC-1 消费 R 的模块快照；I-4 记录在 Linux 为 32 份、另两平台各 36 份，各自的 h1 与记录的 go.sum h1 一致。LC-10 另有 `identity/T2`，六条第二调用的实参模板均为 688 字节、SHA-256 `5dfab1fd5637f6990adee91420b93e6dc23122951f55305eb70cc76597bb2ad7`。两项不重复计入 118。
4. 工作和来源核验均已及时发布，覆盖的记录数依 Ubuntu、macOS、Windows 分别为 56/56、60/60、60/60，问题数 0。快照上 `all_terminal=true`、`caps=[]`，工具登记表 failures / pending 均为 0。各自距 D 仍有 113.22、109.22、108.23 秒；包实际结束及终结行在 D 之前。写者成功后诊断才会发出 manifest 和终结行。**收尾证据的限度**是 `closeout.jsonl` 保存收尾前快照与暂定记录，没有序列化诊断最后一次 Write 的返回值和终态资格。固定源码先写行，再发布结果；对于暂定 2 并不以所有最终结果成功为保留 2 的充要条件。README 第 27 行宜区分可见的完成、时间与从源码作的推断。外部哈希核验仍全部成立。[诊断写入顺序](../../prototype/c9evidence/internal/chain/diag.go) · [最终消费](../../prototype/c9evidence/internal/chain/closeout.go)
5. 三个 runner 使用 go1.27.3，工具哈希也分别匹配已归档的第二阶段日志。Windows 实际走 junction 分支，C 盘路径与 D 盘目标读取的 go.exe 哈希相同，Collect 及采集记录使用 D 盘目标。仅支持这次安装布局及读取到的字节。LE-4 成功，go.mod／go.sum 的 blob 与 C 相同，准备后的工作区检查成功。三份日志均未见 `go: downloading`，实际调用的 stderr 没有模块下载；setup-go 的安装包及 Actions 下载在日志中可见。沉默的下载命令不证明所有缓存字节的来源。六种配置是三个 runner 上的源码分析。这次约 6.8～11.8 秒的提前停止，不给完成 S、K 的 120 秒预算提供上界。

## 5. B-159-1 · step 5 消费了错误的包身份

**具体路径。** 固定 C 的 `internal/decode/list.go:198` 已保存第三调用的 `ImportMap`。在 `internal/collect/b5.go:184–220`，类型检查的 `TCPkg` 保留 `Imports/ImportMap`，同一循环交给条件检查的 `cond.Pkg` 仅携带包路径、来源等字段，没有该解析关系。导入方及配置在循环中仍可识别，丢失的是在这个上下文中解析导入所需的数据。`cond/cond.go:175–185,206–226` 提取导入字面量并用 `strconv.Unquote` 还原路径，按文件保留原拼写；`cond/steps.go:210–232` 直接对这个字符串判 `IsStd`、x/sys 和 cgo 的 `"C"`。点号在第一段的 `golang.org/x/…` 因此进 J-3，即使实际目标属于标准库。[B5 两条接线](../../prototype/c9evidence/internal/collect/b5.go) · [文件与导入分类](../../prototype/c9evidence/internal/cond/cond.go) · [step 5](../../prototype/c9evidence/internal/cond/steps.go)

**全量归因。** 对六份第三调用的原始 stdout 分别校验 SHA、依序解析 JSON 对象。对每条失败取同配置、同导入方，用 `Detail` 查该方的 `ImportMap`，核对解析值属于其 `Imports`，再查该配置的目标包。**648/648** 均为真实来源的同类 J-3；导入方与目标均为 `Standard=true`，目标无 Module，目标 Dir 为本次核对的 GOROOT 下 `src/<映射后的 ImportPath>`。共有 16 个导入方、15 个原拼写，x/crypto 234 项、x/net 330 项、x/text 84 项。原 `crypto/tls → golang.org/x/crypto/cryptobyte` 只是其中一条。各配置按 production-cgo0／cgo1 复算如下。

| linux/amd64 | linux/arm64 | darwin/arm64 | darwin/amd64 | windows/amd64 | windows/arm64 |
|---|---|---|---|---|---|
| 54 / 55 | 53 / 54 | 54 / 54 | 55 / 55 | 54 / 54 | 53 / 53 |

B5 在累积这些问题后发布失败，`collect/engine.go:171–178` 的阶段门保留原因并返回，六份 `checks` 均为 S、K `Entered=false`，无 `/findings` 或候选比较记录。要注意源码内还有提前发生的工作：B5 会调用类型检查，底层在满足自身条件时可遍历对象；本次 `consumption` 甚至有 libc 的 P 组解析记录。只有通过门后，`scanAndCompare` 才发布 S 及发现、消费自检并进入 K。因此可报告「未取得可裁定的发现」，不能报告「扫描得零个发现」，也不能声称所有底层遍历均未发生。[阶段门](../../prototype/c9evidence/internal/collect/engine.go) · [B5 与 S/K](../../prototype/c9evidence/internal/collect/b5.go) · [类型检查与扫描](../../prototype/c9evidence/internal/typecheck/typecheck.go)

**规则没有这处歧义。** 实施计划 §12.10 条件差异第 5 步限制的是生产文件实际引入的包，明确允许标准库内 vendored 包；同节装载第 2、5 步给出包的配置身份、导入方作用域和解析示例。Go 1.27.3 的 `cmd/go/internal/list/list.go:877–896` 从原始与解析后路径的不等项生成稀疏映射。模块装载的 `modload/load.go:1879,1900–1905,1958–1997` 按标准库导入方、std/cmd 范围、固定 GOROOT 布局及目标存在性解析；非标准库导入方没有这条通用改写。已将本机这两份源码与固定提交内容逐份核对哈希。[实施计划 §12.10](../wp2.5-implementation-plan.md) · [固定 Go 的输出映射](https://github.com/golang/go/blob/2aae1000ea1d4b28923b96db28acf4e3b99d6aff/src/cmd/go/internal/list/list.go#L877-L896) · [固定 Go 的标准库解析](https://github.com/golang/go/blob/2aae1000ea1d4b28923b96db28acf4e3b99d6aff/src/cmd/go/internal/modload/load.go#L1958-L1997)

**最小修复边界。** 在 B5 构造条件检查输入时，传递同一配置、同一导入包的解析关系和核对目标身份所需的当次包元数据。保持生产文件选择取自各自 Context、诊断保留原拼写和出处。对需要 vendor 解析的边，先核对此导入方的映射及已解析依赖，再以相符的标准库目标身份识别。无映射的普通标准导入、真正 x/sys 及只在 cgo 变体允许的 `"C"` 按原规则。原拼写需要映射却无适用见证、映射目标为域外第三方、目标身份缺失或矛盾时保留失败或相应的未评估，原始错误持续有效。不得从任意包复制映射、按 `vendor/` 字样放行、增加三族前缀白名单或删 J-3。

**跨变体的限度。** 第三调用是给定 GOOS/GOARCH、`nowebui`、cgo=0 的包表，不是两份生产变体的包清单。固定 Go 对上述标准库 vendor 边的解析由导入方、原路径及固定根中的目录决定；标签和 cgo 在这里改变文件选择。对**同配置、同方、同一原导入**，且解析机制、目录和目标身份均有依据时，可复用该条已观察映射。本次有 646 条来自分析文件清单中的文件，另 2 条仅来自 Linux 两架构各自的生产 cgo1 文件 `net/cgo_unix.go`。两次均有各自 `net` 对 `golang.org/x/net/dns/dnsmessage` 的映射与标准库目标，即使所选文件本身不在分析清单也能核对这条边。对生产变体独有且分析包表从未见过的新边，不应把映射表当作完备的生产解析器，也不要求所有合法的生产专有标准导入一律先在分析 `Imports` 出现。沿用既有直接允许项；需要额外归属证据而无法取得时停止并报告，不新增第四种调用或推定可信。

**必要回归，留待另行授权。** 现有 `cond_test.go:185–201` 对真实第三方 `example.com/x` 断言两次 J-3，并有 cgo 的 `"C"`；解码或类型导入器的映射用例不能覆盖 B5 到 step 5 的交接。第二阶段 RC 夹具主模块仅直接导入 `golang.org/x/mod/semver`。最小回归应经实际 B5 输入构造及条件检查，固定以下独立预期。[现有条件用例](../../prototype/c9evidence/internal/cond/cond_test.go) · [RC 夹具](../../prototype/c9evidence/internal/realcall/realcall_test.go)

- 标准库导入方、有本配置映射、其 Imports 及目标标准库身份吻合，在两个生产变体下均放行；另含仅 cgo1 选中的文件，使用同包已有映射。健康输入要核对 B5 及后继准入，不能只测试映射函数。
- 同一拼写在另一导入方或另一配置没有该映射，或解析为真正第三方，预期只在相应位置出 J-3，S、K 保持未评估。包括映射指向未列出的目标或与标准库身份相冲突的负例，同时保留无映射的普通标准包、x/sys、cgo 边界及已有真实第三方反例。修复验证无需改动 §12.10 的规则、候选清单、预算或正式 workflow。

## 6. 记录用语、CI 与交接

**记录范围。** README 第 33、46、75 行和 §213 的第 13771、13778 行，把「没有发布发现」「按工具读法为 2」「关联和完整性未造成降级」写得接近最终裁定。§213 末尾又明确把是否降为 1 交独立审查。原始材料准确完整，接收失败档案的依据成立；建议在新的处理记录和当前状态入口并列注明 **工具原判 2／完整性通过／审查判 1／S、K 未评估**，并以本报告限定 README 第 27 行对收尾的表述。无需回写旧 §212／§213、重做证据清单或改写原始日志。旧工具、准备审查结论仍按各自范围保留。

**常规 CI。** run `47008353168` 为记录 HEAD 的 pull_request、attempt 1、8/8 success。分别在 Web、lint、三个根模块测试、三个 dashboard 构建作业日志中找到实际检出提交 `4d05daa6…`；在线提交对象的双亲及树见第 2 节。七个 Go 作业显示 go1.27.4，Web 没有 Go 版本。这次成功只属于记录 PR，不能补跑或补足固定 go1.27.3 的正式 S、K。[PR #60](https://github.com/XKHoshizora/specmetry/pull/60) · [记录 PR 的 CI](https://github.com/XKHoshizora/specmetry/actions/runs/47008353168)

**下一决定。** 负责人可单独决定归档合并，以及是否授权 B-159-1 的定向修复与回归。修复须经独立审查；此后的取证需要新的受审 C/T、适用的工具和 workflow 身份、风险与一次运行决定。本次一次性 FR-3／E-10(ii) 已用于指定运行。G 项、精确例外、第三批生产实施及 WP2.5／M2 验收仍由原责任人按各自门槛决定。

**结束核验。** 本轮仅作只读源码、Git、在线记录及离线字节复算。结束时本地分支、HEAD、记录树、远程 master／两条分支和 PR head/base 与第 2 节一致。工作区仅新增未提交的 `docs/reviews/codex-review-159.md`，没有执行归档内容或修改 CI。
