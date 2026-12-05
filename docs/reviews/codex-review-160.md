# Review 160 · PR #61 的 B-159-1 定向复审

## 1. 技术结论与合并建议

**修复技术 NO-GO，当前不建议合并。** B5 已将本配置、当前导入方的解析身份接到 step 5。构造的健康输入可以通过 B5 并进入 S、K。首次正式运行暴露的标准库 vendor 误判，其主因已修复。B-159-1 尚不能在本次受审范围整体关闭，剩一项 B-159-1-R：非标准库导入方有映射时，第一个 J-3 会截断同一条边的其他独立诊断。此缺陷影响失败记录的完整性，未发现它能使该边通过。另有一项非阻塞的测试断言精化。依据见[Review 159 §5](codex-review-159.md)、[处理记录 §214～216](../review-resolution.md)及[工具记录 §14.2](../wp2.5-c9-evidence-tool.md)。

**常规 CI 是另一项合并条件。** 本轮一次状态查询见到 attempt 1、7/8，未取得获准单作业重跑的成功回执。即使该作业随后成功，仍须处理上述代码残余。旧正式运行三个平台均维持**工具原判 2／归档完整性通过／审查判 1／S、K 未评估**。本次没有新的正式取证结果。[常规 CI](https://github.com/XKHoshizora/specmetry/actions/runs/47121469533) · [首次运行记录](../evidence/wp2.5-c9-run-1/README.md)

## 2. 固定对象与授权顺序

| 核对对象 | 结果 |
|---|---|
| 本地及远程修复分支、PR head | `fix/c9-b159-step5`，`a6d20af09150810bca2d9052e3462e13af6714bd` |
| HEAD tree／工具模块子树 | `a3fbfbbc64980a08942196120920496cb3bc5a9d`／`e1fd351960295f41509dd7bae5de9a5a2e4d38bc` |
| PR base、远程 master、合并基点 | `afaa7ca0fe893f6dda0388b6f34a3a381d0fcdcb`。本地未检出的 `master` 仍为 `56d41b9`，与 §215 的保留安排一致 |
| 开始／结束工作区 | 开始干净；结束时上述身份一致，唯一新增为本报告，未暂存 |

`afaa7ca` 的父提交依次是首次正式运行的 C `64a2951`、记录 PR 最终 HEAD `391a2a9`。§214 给出的授权限于定向修复。§215 和工具记录 §14.1～14.5 在 `655cc28` 登记；`0da01fe` 只新增 R-A；`a36ff74` 修改三份工具实现并新增 R-B；最后的 `a6d20af` 只动文档和证据。逐提交按 Git blob 核对，处理记录旧内容始终是逐字节前缀，§216 追加于结果提交。全差异共 20 个文件。正式入口、依赖、三个 workflow、首次运行原始材料、候选、规则和预算均无改动。[登记及结果](../review-resolution.md) · [实现记录](../wp2.5-c9-evidence-tool.md) · [PR #61](https://github.com/XKHoshizora/specmetry/pull/61)

## 3. 阻塞 B-159-1-R · 非标准库导入方截断其余独立核对

**位置及规则。** `internal/cond/steps.go:284–310` 的 `vendorEdge` 在第 288 行直接返回。工具记录 §14.2 第 2 条（第 1115～1122 行）及 §215 第 13993～14000 行规定六个条件各自失败各记一条 J-3。唯一明确依赖目标唯一性的，是第 5、6 项。映射形式、当前包的 Imports 以及目标在包表中的出现次数，均有自己的输入。§216 第 14025 行对“每项失败各记一条”的交付描述超出了当前实现。[映射判定](../../prototype/c9evidence/internal/cond/steps.go) · [六项规则](../wp2.5-c9-evidence-tool.md) · [实施登记](../review-resolution.md)

**可达的失败路径（静态推演）。** 取一个在闭包中且模块核对已通过的 `golang.org/x/sys/…` 包。分析文件正常，仅在生产 cgo1 编入的文件导入 `golang.org/x/c9fix/w`。同配置第三调用给该包一个额外映射，目标为 `example.com/outside`，包的 Imports 与包表都没有这个目标。这种矛盾记录正是本次受审的拒绝输入。B3 沿 Imports 建闭包，不沿未使用的映射值扩充；分析文件也不需要解析这条生产专有边。B5 在 `b5.go:206–234` 将该包连同自己的映射交给 XSys 分支。生产 cgo1 的 step 5 命中键，先识别非标准库导入方，随即返回。[闭包构造](../../prototype/c9evidence/internal/collect/stageb.go) · [B5 输入](../../prototype/c9evidence/internal/collect/b5.go) · [生产文件上的判定](../../prototype/c9evidence/internal/cond/steps.go)

| 这一条边的核对 | 按 §14.2 | 当前输出 |
|---|---|---|
| ① 导入方；② 映射形式；③ Imports；④ 包表唯一性 | 四条 J-3，分别标明非标准库导入方、映射路径错误、Imports 缺项、未列出目标 | 只有① |
| ⑤ 目标 Standard／Module；⑥ 目标 Dir | 无唯一目标，两项无法评估 | 未查 |

结果仍为 B5 失败，S、K 仍挡住，但从记录已无法分辨“仅导入方不合格”和“映射、依赖关系、目标也有问题”。后续累积器只能保存 step 5 已产生的错误。R-A 的 N4 证明同类额外映射可到达 B5，但其导入方为标准库；R-B 第 83 行单独改变导入方，其余五项全成立。现有绿色结果与该反例相容。没有证据显示旧正式运行实际遇到了这个组合。[R-A](../../prototype/c9evidence/internal/controls/regress159_test.go) · [R-B](../../prototype/c9evidence/internal/cond/step5_test.go)

**最小修正与验收边界。** 将①追加到本边的错误集合，继续检查②～④；④无唯一目标时保留已有错误并结束，否则继续⑤、⑥。保留同一条边的原拼写、目标、包、文件和生产变体。用一个组合负例固定预期四条诊断并核对 S、K 未评估，保留现有“仅①失败”和标准库健康对照。无需新增真实调用、改变允许集合或扩大预算。除此之外，未发现本次增量引入其他阻塞或阶段门回退。

## 4. B5 的实际接线与生产变体

- **配置及包身份。** `Collect` 为每个配置新建 Result，阶段 A 取得本次调用记录，A1-c 核对 GOROOT。B5 从同一 Result 取 GOROOT、第三调用的全部包记录、目标配置 Context。按 ImportPath 建表并保留重复标志；按闭包逐包从同一条解码记录构造 `Resolution{Imports, ImportMap}`。主模块目录不参与这个映射判定。B1/B2 未成立时 B5 未评估；依赖模块缺少通过的 I-2、I-3 或 I-4 时，相应包不可用并保留原因。B3 自身也会报告重复包或 Standard 与 Module 的矛盾。B5 可评估已有输入，最终要全部 B 项成立才会调用 `scanAndCompare`。[调用与阶段门，第 155～179 行](../../prototype/c9evidence/internal/collect/engine.go) · [阶段 B，第 15～24、99～186 行](../../prototype/c9evidence/internal/collect/stageb.go) · [B5，第 139～165、195～251、277～341 行](../../prototype/c9evidence/internal/collect/b5.go)
- **文件及错误。** 每包分别以分析、生产 cgo0、生产 cgo1 的 Context 分类；只将相应生产条件实际选入的 GoFiles、CgoFiles 中的导入送入 step 5。读取或分类失败的包不能成为健康结果。映射只查当前包的键。对标准库导入方，目标须精确等于 `vendor/` 加原拼写，属于该包 Imports，在同配置包表中唯一，Standard 为真且无 Module，清理后的 Dir 等于非空 GOROOT 下的 `src/<目标>`。这是对受审记录的词法目录关联；它没有重新解析文件系统身份。失败记录保留配置关联、导入方、文件、变体、原拼写、映射值与原因；B5 还独立消费读取、类型检查和快照的错误。[Context、文件与导入读取](../../prototype/c9evidence/internal/cond/cond.go) · [条件检查，第 50～87、216～239、264～311 行](../../prototype/c9evidence/internal/cond/steps.go)
- **跨变体复用。** 固定 Go 1.27.3 对普通标准库 vendor 的改写取决于导入方、拼写、模块上下文和固定 GOROOT 的目录。列表只记录原拼写与解析值不等的映射。对同一 GOOS/GOARCH、同一包、同一拼写，cgo1 新选入的文件可使用已有的这条映射；文件是否编入仍由自己的 Context 决定。分析包表不能替代生产解析。无映射时仍按既有 `IsStd`、真正的 x/sys 路径、仅 cgo 开启时的 `"C"` 判定，生产专有的直接允许项无需预先在 Imports 登记；其他拼写缺见证时仍报原 J-3。旧 `IsStd` 按首段无点处理字面 `vendor/…` 的行为未改。[实施计划 §12.10](../wp2.5-implementation-plan.md) · [固定 Go 的映射输出](https://github.com/golang/go/blob/2aae1000ea1d4b28923b96db28acf4e3b99d6aff/src/cmd/go/internal/list/list.go#L877-L896) · [标准库 vendor 解析](https://github.com/golang/go/blob/2aae1000ea1d4b28923b96db28acf4e3b99d6aff/src/cmd/go/internal/modload/load.go#L1958-L1997)
- **行为变化。** 有映射的 x/sys 拼写现在先验证实际目标，因而不会仅凭源码中的允许名字放行域外包。x/sys 等非标准库导入方不具备普通 stdVendor 改写的依据，在 step 5 范围内拒绝合理；其失败记录仍受第 3 节约束。普通第三方包不进入这一步。固定 Go 另有 `cmd` 子树的 `cmd/vendor` 分支以及启用 FIPS 快照时的版本化改写，两者都不能用普通 `GOROOT/src/vendor/<原拼写>` 的见证来证明。§14.2 明定在本工具限定形态下拒绝，未发现需在本次补作支持的依据；这些拒绝也不能推广成相应包在 Go 中一概为第三方或非法。如果未来受审闭包或配置确需这些路径，须先解决其独立归属证据。[第 14.2、14.11 节](../wp2.5-c9-evidence-tool.md) · [固定 Go 的 FIPS 特殊解析](https://github.com/golang/go/blob/2aae1000ea1d4b28923b96db28acf4e3b99d6aff/src/cmd/go/internal/fips140/fips140.go#L312-L330)

## 5. 回归与本机证据

R-A 通过 `r159Run` 使用受控调用响应、实际夹具文件系统、`collect.Collect` 和真正的 `collect.TypeCheck{}`。预期的包、文件、条件、错误种类、站点及后继状态可从夹具独立推出。H1 的候选为空；这里的 S、K 成立仅限这个构造输入。健康 Hold 需要先有 Enter；负例由 Collect 的提前出口保留未评估。R-B 经条件检查或边函数覆盖各个分支，不替代 R-A。[R-A，第 128～216、245～397 行](../../prototype/c9evidence/internal/controls/regress159_test.go) · [测试类型检查器](../../prototype/c9evidence/internal/controls/tc_test.go) · [检查状态登记](../../prototype/c9evidence/internal/judge/judge.go)

| 构造 | 预期与已有记录 |
|---|---|
| H1、H2 | 同包映射使普通文件在 cgo0/cgo1 均通过，仅 cgo1 文件也通过。修复前旧实现留下 3 条误报，H2 的文件选择本就正确。修复后 B5、S、K 均成立，H2 另核对 CgoFiles 与原拼写 |
| N1、N2 | 其他包／另一配置各自没有映射，各保留本方 cgo1 的 1 条 J-3。旧实现已正确拒绝无映射的边；N2 的旧失败来自第一个配置 |
| N3、N4、N5 | 唯一的第三方目标在三条边上各触发 3 个不同错误；未列目标且不在 Imports 时触发 2 个；目标目录冲突时三条边各 1 个。预期分别为 9、2、3 条，后继未评估 |
| N6 | 无映射的实际第三方拼写只在新增 cgo1 文件留下 1 条 J-3，旧实现对该边已能拒绝。健康的直接标准库、x/sys、cgo 边继续通过 |

**N-160-1（非阻塞）：R-A 比较器对重复次数不敏感。** `r159Compare` 第 198～219 行先比较两份已排序的行，发现不等后用两个布尔集合查缺项及额外项。若实际仅重复了一条已有行，两次查找都不会报错。上述不同站点和不同原因的缺失仍能被检出，当前 B5 对完全相同的 Failure 另有去重。最小精化是在已排序行不等时必报差异，或逐行比较次数；集合差可保留作提示。[比较器](../../prototype/c9evidence/internal/controls/regress159_test.go) · [B5 去重，第 344 行](../../prototype/c9evidence/internal/collect/b5.go)

独立复算三个 SHA256SUMS 清单里的 **7/7** 个 Git 成员。取得本机临时目录 s215 中的五份最终日志并与 Git 字节比对。四份完全相同；Windows 全量原日志为 66,278 字节，SHA-256 为 `353821bc79ce69b90ca5e369504406c254f3cb0e92f36944edd5b7215d7bfa56`。只替换两行中的三处用户路径便得到提交副本，66,281 字节，SHA-256 为 `2b4927d70c2dca3859c8ed27948779091173e550577fdc03b592adbd8d4c8355`。这些是可核对的既有执行记录与代码点关联；本审查没有运行测试。[日志索引、脱敏与留存说明](../evidence/wp2.5-c9-b159/README.md)

| 固定对象／已有验证 | 独立从日志读得的结果 |
|---|---|
| `0da01fe`，Windows go1.27.3 | 定向退出 1，7 个顶层测试失败，H1/H2 合在一个函数，覆盖 8 个命名场景。失败行落在原拼写被误判或预期诊断缺失及其后继状态。R-B 使用新增字段，没有旧实现动态结果 |
| `a36ff74`，Windows 定向及全量 | 定向 10 个顶层、12 个子测试 PASS，退出 0。全量顶层 247 PASS、5 SKIP；子测试 313 PASS、1 SKIP；无 FAIL。顶层跳过 5 个 Unix/Linux 平台用例，子测试为 `TestTakeNegatives/symbolic_link`，日志记录本机创建链接权限不足 |
| 同一代码点，WSL2 linux/amd64 | 交叉编译后在 WSL 逐包执行，14 个包退出 0，252 个顶层、314 个子测试 PASS，无 FAIL/SKIP；两平台顶层测试名集合相同 |
| 同一代码点，静态检查 | Linux、Darwin、Windows 三个 GOOS 各三种标签的 vet 均退出 0；格式检查无文件，模块校验成功，正式入口只编译。没有新 macOS 测试运行、race 或专用 workflow 证据 |

代码点 `a36ff747b6062b03ad51528b7d5a76614edc44f9` 与最终 HEAD 的工具模块子树完全相同。原回归测试文件从 `0da01fe` 到 HEAD 未改。按证据说明，静态检查首轮的逐步退出码记法有误；WSL 前两次路径错误，第三次日志被覆盖一段，仅第四次留作完整记录。对早期尝试仅采其已披露范围。日志和当前哈希不能认证过去整个执行环境。[修复前记录](../evidence/wp2.5-c9-b159/local-1/windows-r159-before.log) · [修复后定向](../evidence/wp2.5-c9-b159/local-2/windows-targeted.log) · [Windows 全量](../evidence/wp2.5-c9-b159/local-2/windows-unit.log) · [静态检查](../evidence/wp2.5-c9-b159/local-2/windows-static.log) · [WSL](../evidence/wp2.5-c9-b159/local-2/wsl-linux.log)

## 6. 首次正式运行原始材料的离线复核

独立核对三个 ZIP 的 SHA-256 和六配置共十二份 call1、call3 stdout 的记录哈希。从包表逐方逐键核对 Imports、目标唯一性、Standard／Module、目标平台路径规则下的 GOROOT 和 Dir，再把旧 B5 的失败逐条按配置、导入方及原拼写关联回这些记录。没有执行提交的 `mapped_edges.py`、新 B5 或文件选择器。[旧运行归档](../evidence/wp2.5-c9-run-1/run-46941725474/README.md) · [作者的离线方法](../evidence/wp2.5-c9-b159/offline/mapped_edges.py)

| 配置 | 第三调用包记录 | 有见证的映射 | 旧 J-3，cgo0／cgo1 |
|---|---:|---:|---:|
| linux/amd64、arm64 | 298、297 | 30、29 | 54／55、53／54 |
| darwin/amd64、arm64 | 323、322 | 30、29 | 55／55、54／54 |
| windows/amd64、arm64 | 308、307 | 30、29 | 54／54、53／53 |

177 条包级映射全部符合登记的六个身份条件。三个 amd64 配置各有同一处 vendored 导入方映射 `golang.org/x/sys/cpu`。旧运行的 648 条是**文件及生产变体上的失败记录**，均可关联到这些见证；其中 646 条的文件列于分析条件文件表，另两条是 Linux 两架构的 `net/cgo_unix.go`。这些数字不能写成“648 条已由修复后的 B5 通过”。旧记录中 S、K 在六配置均未进入；B5 内已有类型解析和其他底层处理痕迹。真实 R 的完整发现、候选一致性及含 S、K 的 120 秒预算依然没有证据。[Review 159 的逐项归因](codex-review-159.md)

## 7. 常规 CI、后续决定及结束核验

本轮一次读取 run `47121469533` 状态并检查已有日志。返回 `pull_request`、attempt 1、completed/failure。合并快照 `ee7e99b5e8a0a43ef2350cc103315f76bb28f2ee` 的父提交依次是固定 base、HEAD，树与 HEAD 相同。可取得的**七份成功日志**均包含该实际检出 SHA。三平台 Go tests 各有 27 个包成功，Ubuntu／macOS／Windows 分别有 15／7／10 条 SKIP、均无测试 FAIL，Ubuntu 的独立 root CrossUser 步骤有 8 条 PASS。lint 为 0 issues，macOS 与 Windows dashboard 构建成功，Web 成功；这六个成功的 Go 作业显示 go1.27.4，Web 无 Go 版本。[常规 CI 作业](https://github.com/XKHoshizora/specmetry/actions/runs/47121469533) · [根模块 workflow](../../.github/workflows/ci.yml)

**首次失败保留。** Ubuntu dashboard 构建作业 `144307190305` 的 metadata 显示 checkout 步骤成功，在 setup-go 失去后续结果，下载前端产物、构建和冒烟步骤均未开始。原日志读取返回 404 `BlobNotFound`，故其实际检出行及安装版本不能按日志单独确认，失联原因未知。此次查询未见第二次实际执行的作业或结论。获准重跑的仅这一项，其余七项保留 attempt 1；本审查未轮询或操作 CI。根模块 CI 不运行该独立工具模块。[首次失败作业](https://github.com/XKHoshizora/specmetry/actions/runs/47121469533/job/144307190305)

**下一次正式运行**须先处理本报告残余、复审固定修复对象，并由负责人分别决定合并及运行。若另行授权，须明确新的 C、T、工具子树、workflow 与实际推送检出关系，为该次运行确定 N2 范围、E-10(ii) 的限定前提与清理代价，维持既定预算、收取及停止规则。旧运行的一次授权不能转用；G 项、精确例外、第三批生产实施及 WP2.5／M2 验收均保持原状态。[§214～216](../review-resolution.md) · [正式运行决定表](../wp2.5-c9-limited-evidence-plan.md)

结束复核覆盖本地 HEAD、树、子树、工作区、远程分支与 master、PR head/base。交付仅此未提交报告。本轮实际操作限于只读源码、Git/GitHub 查询、既有日志比对、离线解析与哈希核验，以及写入本报告。
