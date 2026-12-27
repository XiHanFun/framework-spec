# 向量

## 向量文件

- JSON，两空格缩进，按主题放在 `conformance/vectors/`（`primitives/`、`manifest/`、`pipeline/`、`operations/`、`context/`、`plugin/`、`caching/`、`security/`、`provider/`，各子系统档一个目录：`messaging/`、`multitenancy/`、`objectstorage/`、`scheduling/`、`localization/`、`configuration/`、`persistence/`、`auditing/`、`workflow/`、`observability/`、`ai/`）。
- 文件名（不带目录）全仓唯一、要具体（`cache-keys.json`，不叫 `keys.json`）：实现的向量覆盖测试按文件名认回放，XiHan.Framework 的 `SpecProfileTests` 守住。
- 顶部 `$comment` 是这个文件的说明书：每个字段的含义、规范出处（RFC 与章节）、ADR，期望值的来源。用例多的文件每条带 `name`（中文短语），照同目录已有文件的形态写。
- 不可见字符一律写成 JSON 转义（`\u00a0`、`\u2028`、`\ufeff` …），现有向量里没有原字符。
- 档表的 `vectors` 写相对 `conformance/vectors` 的路径（`plugin/handshake-lines.json`）。

## 期望值由 .NET 算出

用 file-based app 调用参考实现，把输出按向量格式写出，脚本放在临时目录，不提交：

```csharp
#:project <XiHan.Framework 克隆>/framework/src/XiHan.Framework.Kernel/XiHan.Framework.Kernel.csproj
#:property TargetFramework=net10.0

// 按向量的输入调用参考实现，把结果按向量格式写到标准输出
```

- `#:property TargetFramework=net10.0` 不能少，否则会跑在本机更高的 .NET 上。
- 需要别的包时 `#:project` 引用对应项目；运行 `dotnet run <脚本>.cs`。
- 含反斜杠或 `\uXXXX` 转义的内容不经 shell heredoc 写（可能吞掉反斜杠），编辑工具也可能把转义写成原字符；写完用脚本查一遍不可见字符，脚本里拼转义用 `chr(92)`。

例外是插件一侧（SDK 认领的 `plugin` 档）没有 .NET 实现的向量：期望值按规范正文用至少两种语言各写一份临时程序算出，逐项相同才写入，.NET 能算的部分也用 .NET 核对。`$comment` 注明由哪几种语言的程序算出、哪几项由 .NET 或标准库核对；这些程序同样放在临时目录，不提交。以前由规范仓库的 Go 一致性模块算出的（ADR-0310 等），`$comment` 照实写着，不必重算。

## 用真实插件核对

```bash
xihan plugin verify --dir <插件目录> --exclude echoes.crash --sample 'echoes.create={"text":"x"}'
```

- 可用的插件：Go SDK 的 `examples/echo`（`../framework-sdk-go`），XiHan.Framework 的 `framework/samples/EchoPlugin`（Release 构建后的输出目录）。
- 用还没发布的核对逻辑时，在 XiHan.Framework 的检出里跑 `dotnet run --project framework/src/XiHan.Framework.Cli -- plugin verify …`。
- Windows 与 Linux 各跑一遍：两边的回调端点、可执行文件名与进程退出方式不同。本机只有 Windows 时，Linux 一侧交给 CI 或容器。
- `--json` 输出结构化结果，`--case <名>` 只跑指定用例，`--quiet` 不转发插件的 stderr。
