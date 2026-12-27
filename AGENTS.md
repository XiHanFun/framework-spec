# AGENTS.md

本文件约束在 framework-spec（XiHan Spec）仓库内工作的 AI Agent。回答、文档与提交说明使用中文；代码标识、公开 API 和标准技术术语保持英文。

## 仓库概览

XiHan Spec 是 XiHan Framework 的语言中立规范：RFC、规范性文档（术语表与各类 ID、错误码登记表、清单 Schema、插件协议、协议映射、应用清单与打包、远程 Provider、版本迁移）、一致性档表、数据驱动的向量与黑盒核对的用例表。参考实现是 .NET 的 XiHan.Framework，六个 SDK（Go、TypeScript、Rust、Java、Python、PHP）与它都以 git submodule 引用本仓库，并回放同一套向量。本仓库只有文档、JSON 与 proto，没有代码，也不往里加代码（ADR-0404）：各语言自己读 JSON、自己测，插件的黑盒核对用 XiHan.Framework 的命令 `xihan plugin verify`。

### 技术栈

| 技术 | 要求 | 用途 |
| --- | --- | --- |
| buf | `ci.yml`「安装 buf」固定的版本 | 插件协议的 lint、格式与破坏性变更检查 |
| JSON Schema 2020-12 | `manifest/manifest.schema.json`、`packaging/app.schema.json` 的 `$schema` | 清单与应用清单的 Schema |
| GitHub Actions | `.github/workflows/ci.yml` | 协议的门禁 |
| XiHan.Framework 的架构测试 | `framework/test/XiHan.Framework.Architecture.Tests` 的 `SpecRegistryTests`、`SpecProfileTests`、`SpecSchemaTests`、`SpecVectorCoverageTests` | 核对登记表、档表、RFC 状态行、Schema 与向量 |

## 开始前必须做

1. 按任务读取对应技能：
   - 修订 RFC、规范性文档、术语表、错误码登记表、清单 Schema、插件协议与协议映射，读 `.agents/skills/spec-authoring/SKILL.md`。
   - 改向量、黑盒核对的用例表或档表，读 `.agents/skills/conformance/SKILL.md`。
   - 跑门禁、排查 CI，读 `.agents/skills/testing-release/SKILL.md`。
   - 打规范标签、让实现钉规范标签，读 `.agents/skills/version-release/SKILL.md`。
   - 整理 `CHANGELOG.md`，读 `.agents/skills/changelog-collect/SKILL.md`。
   - 生成提交信息、准备 PR、回复 Issue、审查向量，分别读 `.agents/skills/commit-msg/SKILL.md`、`.agents/skills/create-pr/SKILL.md`、`.agents/skills/issue-reply/SKILL.md`、`.agents/skills/test-review/SKILL.md`。
2. 同时涉及多个职责时加载对应多个技能，不要一次读取无关资料。
3. 检查当前分支、`git status` 和最近提交；保留用户已有改动。
4. 读相关规范：目标 RFC 的状态行（修订记录、对应 ADR、一致性档）与相关章节；插件一侧读 `plugin/handshake.md`、`plugin/lifecycle.md`、`plugin/invocation.md`；命名与错误码读 `conventions/vocabulary.md`、`conventions/error-codes.md`；档与版本读 `conformance/profiles.json`、`rfcs/0024-versions-and-profiles.md` 与 `CHANGELOG.md` 的「未发布」一节。需要取舍过程时读 XiHan.Framework 的 `plans/adr`（本地克隆在 `../XiHan.Framework`）。
5. 先找已有的：规范里是否已经写到（`grep -rn` 正文与向量）、向量里是否已有同类用例，不重复建设。

## 目录结构

```text
/
├─ AGENTS.md
├─ .agents/skills/                     # 按规范修订、一致性、门禁、发版与协作分类的仓库技能
├─ .claude/skills -> ../.agents/skills # Claude Code 技能兼容入口
├─ CLAUDE.md -> AGENTS.md              # Claude Code 仓库指令入口
├─ CHANGELOG.md                        # 规范的变更记录（RFC-0024）
├─ buf.yaml                            # 插件协议的 lint 与破坏性变更检查
├─ rfcs/                               # 提案：先 RFC，再 ADR，再实现
├─ conventions/                        # 规范性：术语表、包 ID、能力 ID、操作 ID、错误码、Baggage 键、批量优先
├─ manifest/                           # 规范性：xihan.manifest.json 的 JSON Schema
├─ plugin/                             # 规范性：plugin.proto 与握手、生命周期、调用；Wasm 载体 wasm.md
├─ protocol/                           # 规范性：HTTP / gRPC / MCP / CloudEvents / 命令行映射
├─ packaging/                          # 规范性：应用清单 xihan.app.json 与 xihan pack 的产物映射
├─ provider/                           # 规范性：远程 Provider 的通用规则与各能力的操作集
├─ migration/                          # 规范性：xihan migrate 的通用约定与各来源版本的规则集
├─ conformance/                        # 一致性，只有数据与说明
│  ├─ README.md                        # 向量文件表与黑盒核对的用例表
│  ├─ profiles.json                    # 一致性档表，唯一事实源
│  └─ vectors/                         # 一致性向量，按主题分目录
└─ .github/workflows/ci.yml
```

消费方把整个仓库作为 submodule 放在 `spec/`（XiHan.Framework 是 `framework/spec`），规范文件之间按相对路径互相链接，目录不能随意改名或移动。

## 常用命令

在仓库根执行：

| 任务 | 命令 |
| --- | --- |
| 协议 lint | `buf lint` |
| 协议格式 | `buf format --diff --exit-code`（就地修正用 `buf format -w`） |
| 破坏性变更 | `buf breaking --against ".git#branch=origin/dev"`（CI：PR 相对目标分支，推送相对推送前的提交） |
| 登记表、档表、Schema 与向量 | 在 XiHan.Framework 里把 `framework/spec` 指到这个提交，跑 `pwsh -File framework/scripts/Test-Project.ps1 Architecture` |
| 核对一个插件 | `xihan plugin verify --dir <插件目录> --exclude echoes.crash --sample 'echoes.create={"text":"x"}'`（`dotnet tool install --global XiHan.Framework.Cli`） |
| 在消费仓库初始化规范 | XiHan.Framework：`git submodule update --init framework/spec`；SDK：`git submodule update --init spec` |

buf 的安装与本机环境见 `.agents/skills/testing-release/references/gates.md`。

## 规范的组织与修订规则

- 本仓库是事实源。规范性要求必须写在正文或向量里，不能只写在 ADR 里；规范里的「ADR-NNNN」指 XiHan.Framework 仓库 `plans/adr/` 下以该编号开头的文件（RFC-0024「规范与决策记录」）。
- .NET（XiHan.Framework）是参考实现。规范没写到、各实现之间有分歧的行为，以 .NET 实测为准写进规范；向量的期望值由 .NET 程序算出，不手算，也不取某个 SDK 的输出。例外是插件一侧（SDK 认领的 `plugin` 档）没有 .NET 实现的向量：期望值按规范正文用至少两种语言各写一份临时程序算出，逐项相同才写入，.NET 能算的部分也用 .NET 核对。拿不准 .NET 的行为或要改 .NET 时，停下来报告差异并起草规范文字，不自行发明。
- 公开契约的变化顺序：本仓库的 RFC → XiHan.Framework 的 ADR（`plans/adr`）→ 各实现与一致性向量。新 RFC 是 `rfcs/NNNN-<slug>.md`，状态 `草案`；评审通过后写 ADR、状态改为 `已采纳`、正文并入对应规范性目录；没有 RFC 的公开契约变更不合并。新增术语表条目同样走 RFC。
- 修订已采纳的内容：正文就地写注记「（YYYY-MM-DD 写明 / 修订，ADR-NNNN；以前…）」，「写明」是把以前不作规定的写死，「修订」是改已经写明的；RFC 状态行追加「YYYY-MM-DD 修订：…」（同一天多次用「同日再修订」「同日第三次修订」），并把 ADR 加进「对应 ADR」。
- 每个改动规范性内容的提交在 `CHANGELOG.md`「未发布」一节记一条，标明 PATCH、MINOR 或 MAJOR 与 ADR；三级的界定照 RFC-0024「版本」第 3 条，`v1.0.0` 之前的 MAJOR 注明「（`v1.0.0` 之前允许）」。
- 新的规范文件与向量文件写进 `conformance/profiles.json`（至少一档），RFC 状态行的「一致性档」与档表一致；把向量移出档是 MAJOR。
- 框架错误码在 `conventions/error-codes.md` 登记，撤销的进「已撤销」且序号不复用；错误码、能力 ID、Baggage 键、操作 ID 一经发布不改。
- 消费方：XiHan.Framework 的 `framework/spec` 与各 SDK 的 `spec/` 是 submodule。先在本仓库提交并推送，再到各消费仓库升指针并提交。步骤见 `.agents/skills/spec-authoring/references/revision-rules.md`。不在消费仓库的 submodule 里直接改规范文件。

## 写法约定

- 文档、RFC、注释与提交说明用中文；`README.md` 是英文、`README_cn.md` 是中文，两份同构同步。
- 编辑器约定照 `.editorconfig` 与 `.gitattributes`：UTF-8、LF、末尾换行、两空格缩进；Markdown 不裁行尾空白。
- `buf.yaml` 的 lint 例外每条都写理由。
- 向量是 JSON，顶部 `$comment` 写清字段含义、规范出处与 ADR，期望值由 .NET 算出时注明；属于上面例外的，注明由哪几种语言的程序算出、哪几项由 .NET 或标准库核对。

## 核对

- 本仓库没有测试可跑，CI 只查插件协议。登记表、档表、Schema 与向量的写法由 XiHan.Framework 的架构测试核对，规范改错了要到那边才发现，所以动了这些文件，推送前先在 XiHan.Framework 的检出里把子模块指过来跑一遍 `Architecture`（一次一个测试项目，不跑全量）。没跑的如实写明。
- 改向量文件时跑回放它的测试；新增向量文件会让认领该档的实现的覆盖测试失败，向用户报告受影响的仓库，由各实现回放或登记缺口。
- 改插件协议或黑盒核对的用例时，用例写进 `conformance/README.md` 的用例表与 `plugin/invocation.md` §7，实现写进 XiHan.Framework 的 `Plugins.Conformance`：合规的假插件必须通过，按以前做法应答的假插件必须在新用例上失败；再用真实插件在 Windows 与 Linux 上各跑一遍全部用例。
- 不删向量用例、不放宽门禁来让某个实现通过。

## 文档

- README 只放概览、目录、安装、快速开始、文档链接、状态、生态与参与，两份同步；规范内容本身在规范文件里，向量与黑盒核对的细则在 `conformance/README.md`。
- 面向读者的详细说明在 XiHan.Framework 仓库的 `docs/appendix/spec.md`（本地克隆在 `../XiHan.Framework`）：规范性与信息性、一致性档、向量与黑盒核对、版本、各语言 SDK、变更流程与 RFC 表。它是另一个仓库，单独提交，构建用 `pnpm --dir docs build`。
- 新增或修订 RFC、档、向量文件、黑盒核对的用例或成熟度时，同步那一页与 `conformance/README.md`。
- 文档正文不写包版本、规范提交哈希或测试数量，用「见 `CHANGELOG.md`」「见 `profiles.json`」之类指向真源。

## 发布

- 规范没有版本文件：版本就是 `main` 上的标签 `vX.Y.Z`，不另打别的标签（RFC-0024）；`CHANGELOG.md` 的「未发布」一节在打标签时改成版本号。`v1.0.0` 之前打 `v1.0.0-rc.N`，`v1.0.0` 与 XiHan.Framework 的 5.0.0 正式版一起打。
- 没有发布工作流，也没有要发布的包：消费方以 submodule 钉标签。`v1.6.0` 及更早的标签里还有 Go 模块 `github.com/xihanfun/framework-spec` 与运行器 `xihan-conformance`，照旧可以经模块代理取用（ADR-0372、ADR-0404），标签不删不动。
- 打标签与推送是外部状态变更，要用户自己的凭据，只在用户明确要求时执行；已推送的标签不移动。步骤见 `.agents/skills/version-release/SKILL.md`。
- 实现发版时 submodule 必须正好在规范标签上，正式版只钉正式版标签；XiHan.Framework 的 `release.yml` 核对这一条。

## 分支

- 日常提交在 `dev`；`main` 只在用户明确要求（如「推送并快进 main」）时由 `dev` 快进（`git fetch . dev:main`，不是快进就停下查），标签打在 `main` 上。
- `ci.yml` 在 `main` 与 `dev` 的 push 和 pull request 上都跑，也可以手动触发（`workflow_dispatch`）。
- 实现的日常分支可以指向规范已推送的任意提交（`dev` 或 `main`）。

## Git 与提交

- 使用 Conventional Commits：`<type>(<scope>): <中文说明>`。scope 默认 `spec`（规范正文、协议、Schema、向量与档表的改动都用它）；只涉及一个子系统 RFC 时也可用术语表领域词小写；README、AGENTS.md 与技能用 `docs`，工程配置用 `build`、`ci`。有 ADR 的提交在说明末尾注明（`（ADR-NNNN）`）。
- 提交信息只写一行标题，不写正文。说明一句话讲这次改动的结果，不超过 40 个字（汉字、字母、数字、标点各算一个，末尾的 `（ADR-NNNN）` 不计）；不再用「：」「；」往下展开，不罗列文件、成员、取值与改前改后，不写测试数量与门禁结果，这些细节写进 RFC 正文、ADR 与 `CHANGELOG.md`。细则见 `commit-msg` 技能。
- 保留用户已有和无关改动；不要 reset、checkout 或清理它们。
- 一项规范改动一个提交：正文、向量、档表与 `CHANGELOG.md` 属于同一闭环时放在同一提交。
- 提交前检查 `git diff --check`；动了 `plugin/plugin.proto` 跑 buf 的三项检查，动了登记表、档表、Schema 或向量照「核对」一节跑。
- 不推送、不打标签、不创建远程 PR，除非用户明确要求。

## 禁止事项

- 不往本仓库加代码、代码生成物或包清单。
- 不在本机跑 XiHan.Framework 或 SDK 的全量单测。
- 不凭空发明规范行为，不手算或从某个 SDK 抄向量期望值。
- 不把规范性要求只写在 ADR、提交说明或文档站里。
- 不改已发布的错误码、能力 ID、Baggage 键、操作 ID，不复用撤销的错误码序号，不移动已推送的标签。
- 不删向量用例或黑盒核对的用例、不放宽门禁来让某个实现通过。
- 不在消费仓库的 submodule 检出里改规范文件。
- 不推送、不打标签、不快进 `main`，除非用户明确要求。
