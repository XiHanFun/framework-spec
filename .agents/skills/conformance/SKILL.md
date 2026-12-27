---
name: xihan-spec-conformance
description: 新增或修改 XiHan Spec 的一致性向量、一致性档表 profiles.json 与黑盒核对的用例表时使用，适用于补用例、由 .NET 算期望值、加向量文件、用真实插件核对；规范正文的修订用 spec-authoring，门禁命令用 testing-release。
---

# XiHan Spec 一致性

向量格式与期望值的算法读 `references/vectors.md`；用户可见的说明在 `conformance/README.md`。这里只有数据与说明，回放与核对的代码都在各实现的仓库里（ADR-0404）。

## 位置

| 部分 | 位置 |
| --- | --- |
| 档表 | `conformance/profiles.json` |
| 向量 | `conformance/vectors/<主题>/<名字>.json` |
| 黑盒核对的用例表 | `conformance/README.md`「黑盒核对」，规则出自 `plugin/*.md` |
| 黑盒核对的实现 | XiHan.Framework 的 `XiHan.Framework.Plugins.Conformance`，命令是 `xihan plugin verify` |
| 规范自身的检查 | XiHan.Framework 的架构测试 `SpecProfileTests`、`SpecRegistryTests`、`SpecSchemaTests`、`SpecVectorCoverageTests` |

## 规则

- 期望值由 .NET 参考实现算出，不手算，不取某个 SDK 的输出；.NET 与规范不一致时停下来报告，不改向量迁就。例外是插件一侧（SDK 认领的 `plugin` 档）没有 .NET 实现的向量：期望值按规范正文用至少两种语言各写一份临时程序算出，逐项相同才写入，.NET 能算的部分也用 .NET 核对。
- 向量文件顶部 `$comment` 写清字段含义、规范出处、ADR，以及「期望值由 .NET 参考实现算出」（如是）；属于上面例外的，注明由哪几种语言的程序算出、哪几项由 .NET 或标准库核对。
- 新向量文件：写进档表至少一档，`conformance/README.md` 的向量表加一行。
- 向量里出现的框架错误码必须已登记；清单向量必须与 Schema 一致。
- 加用例、改期望值、加向量文件或黑盒核对的用例都要记 `CHANGELOG.md`（级别见 spec-authoring）。
- 黑盒核对的新用例：先写进 `plugin/invocation.md` §7 与 `conformance/README.md` 的用例表，再到 XiHan.Framework 的 `PluginVerifier` 实现。各 SDK 的测试按用例名断言，新用例会让它们失败，升级命令的版本时一起处理。
- 每个实现都有「认领的档 + 缺口」的向量覆盖测试，新增向量文件会让认领该档的实现失败：向用户列出受影响的仓库。

## 完成条件

1. XiHan.Framework 的 `Architecture` 在这个提交上通过（testing-release）。
2. 改插件协议或黑盒核对的用例时，用真实插件在 Windows 与 Linux 上跑过全部用例。
3. 档表、`conformance/README.md`、`CHANGELOG.md` 与规范正文一致。
