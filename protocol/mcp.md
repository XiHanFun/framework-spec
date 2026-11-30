# MCP 载体

> 规范性。参考实现：`XiHan.Framework.Protocols.Mcp`。Model Context Protocol 版本 `2025-06-18`，消息为 JSON-RPC 2.0，传输为 Streamable HTTP 与 stdio。

## 上下文映射（RFC-0003）

Streamable HTTP 传输复用 HTTP 载体的头部映射（`protocol/http.md`）：trace、Baggage、截止时间、`Accept-Language`、`Authorization` 都取自承载 JSON-RPC 消息的 `POST` 请求头。每个 `tools/call` 是一次独立调用：以同一请求头构造新的调用上下文（自己的服务作用域、工作单元与管道），不与承载请求的外层调用共享。

stdio 传输（命令行宿主的 `mcp` 命令：客户端启动服务端进程，经 stdin / stdout 交换消息）没有请求头。按 MCP 规范，stdio 服务端从运行环境取凭据，不走 HTTP 授权流程；上下文取自启动这个进程的命令行选项与环境变量，与命令行载体（`protocol/commandline.md`）同一套映射，整个会话不变：

| 字段 | 来源 | 说明 |
| --- | --- | --- |
| Credential | `--authorization '<scheme> <value>'` 或环境变量 `XIHAN_AUTHORIZATION` | 选项优先；原样进入每个 `tools/call` 的上下文，由该次调用的 Authenticate 阶段解释 |
| Baggage `xihan.tenant` | `--tenant <id>` | 由 Tenant 阶段按 RFC-0007 解析与核对。这是本机操作者给的，HTTP 传输的 `baggage` 头不收这个键（ADR-0121） |
| Baggage `xihan.correlation` | `--correlation <id>` | |
| Baggage `xihan.locale` | `--locale <locale>` | 规范化后写入；`tools/list` 的 `title` / `description` 与失败文案据此翻译（经 RFC-0010 协商），没有时为默认区域 |
| Deadline | `--timeout <seconds>` | 每个 `tools/call` 的时限，从这次调用开始计 |
| Trace | — | 每条消息生成新的 trace-id |

- 每条消息一个服务作用域；每个 `tools/call` 以上述值新建调用上下文，经完整内核管道，调用来源记 `mcp` 与 tool 名（没有远端地址与 User-Agent）。
- stdio 没有外层认证：凭据无效时每个需要认证的 `tools/call` 都是 `isError` 结果（`SECURITY_DENIED_003`），会话继续；不需要认证的 tool 照常执行。
- 选项不合法（凭据不是 `<scheme> <value>`、时限不是正数）时命令不进入会话：stderr 写一行用法错误（`HOSTING_VALIDATION_001`），退出码 64，不读 stdin。

## 操作映射（RFC-0011）

- tool 名按 `conventions/operation-ids.md` 推导：`{resource}_{verb}`；显式覆盖写在 `XiHan:Protocols:Mcp:Tools:<操作 ID>`。文法 `^[A-Za-z0-9_-]{1,64}$`；服务端建立时已登记的操作不合法或两个同名即启动失败（`PROTOCOLS_VALIDATION_004` / `PROTOCOLS_CONFLICT_001`），此后登记的经 `EnforceAdditions` 核对，不合法或与已有的、同一组里的同名即整组不登记，返回同一错误码（2026-11-23 修订，ADR-0251）。
- 发布范围：`Expose` 含 `Mcp` 且非 `Stability.Internal` 的操作。
- tool 表跟随登记表（2026-11-23 修订，ADR-0251；以前在服务端建立时取快照）：`tools/list` 与 `tools/call` 按处理这条消息时的登记表，此后登记的操作（插件运行期加载）立即是 tool，撤回的随之不是（`tools/call` 得 `PROTOCOLS_NOTFOUND_002`）。服务端不推送 `notifications/tools/list_changed`：Streamable HTTP 不开 SSE 流，没有推送的通道，`listChanged` 仍为 `false`；客户端要看到变化就重新 `tools/list`。
- `tools/list`（不分页）：
  - `inputSchema` = 操作的请求 Schema（`OperationSchema.Request`，`type` 须为 `object`，否则 `{"type":"object"}`）；
  - `outputSchema` = 响应 Schema，仅当其 `type` 为 `object`；
  - `title` / `description` = 消息目录里 `<操作 ID>.title` / `<操作 ID>.description`（ID 里的 `-` 换成 `_`）按调用方区域的文案，没有就不给；
  - `annotations.readOnlyHint` / `destructiveHint` / `idempotentHint` 按契约：只读契约（`get` / `list`，或声明了只读的非标准动词，RFC-0011）只读且幂等，`update` 幂等，`delete` 破坏性且幂等，`create` 既不破坏也不幂等，其他动词按 MCP 默认（可能破坏、不幂等）。
- `tools/call`：`arguments`（缺省为 `{}`，必须是对象）就是 XGI 载荷。成功：`content[0]` 为 `text`，文本是响应 JSON；响应为对象时同时给 `structuredContent`。操作失败（校验、未授权、冲突……）：`isError: true`，`content[0].text` = `<错误码>: <文案>`，文案按调用方区域翻译；不是协议错误。
- JSON-RPC 错误：`error.data.code` 携带框架错误码。

| 情形 | `error.code` | `error.data.code` | HTTP |
| --- | --- | --- | --- |
| 请求体（stdio 是一行）不是 JSON，或没过 RFC-0001「JSON 文本」的共同检查；stdio 的一行不是合法的 UTF-8 或超过 `MaxStdioLineBytes` | -32700 | `PROTOCOLS_VALIDATION_001` | 400 |
| 不是 JSON-RPC 2.0 请求（非对象、`jsonrpc` 不是 `2.0`、`method` 缺失、`id` 为 `null`、`params` 非对象） | -32600 | `PROTOCOLS_VALIDATION_001` | 400 |
| `MCP-Protocol-Version` 头不受支持 | -32600 | `PROTOCOLS_VALIDATION_002` | 400 |
| HTTP：请求带 `Origin`，它不在 `AllowedOrigins` 里 | -32600 | `PROTOCOLS_DENIED_001` | 403 |
| HTTP：`Content-Type` 不是 `application/json` | -32600 | `PROTOCOLS_VALIDATION_015` | 415 |
| HTTP：请求体超过 `MaxRequestBodyBytes` | -32600 | `PROTOCOLS_VALIDATION_016` | 413 |
| 方法不受支持 | -32601 | `PROTOCOLS_NOTFOUND_001` | 200 |
| `tools/call` 缺 `name` | -32602 | `PROTOCOLS_VALIDATION_001` | 200 |
| tool 未登记 | -32602 | `PROTOCOLS_NOTFOUND_002` | 200 |
| `arguments` 不是对象 | -32602 | `PROTOCOLS_VALIDATION_003` | 200 |

- JSON 文本的共同检查（2026-11-27 写明，ADR-0331；以前 .NET 只按 System.Text.Json 解析：任何一层重复的成员取最后一个照常处理，字符串里非法的 UTF-8 在 HTTP 上以 500 `KERNEL_UNEXPECTED_001` 的 Problem Details 结束，`method` 与 `id` 里转义出的孤立代理项在 HTTP 上同样是 500、在 stdio 上让会话以未处理的异常结束，`arguments` 里的重复成员与孤立代理项要到 `tools/call` 的 Validate 阶段才以 `isError` 结果（`KERNEL_VALIDATION_001`）报出；嵌套超过 64 层本来就是解析错误）：两种传输交来的每条消息先整条过 RFC-0001「JSON 文本」的检查——RFC 8259 的语法（含开头的 BOM，stdio 输入开头的 UTF-8 BOM 见「生命周期与传输」）、非法的 UTF-8、转义出的孤立代理项、任何一层重复的成员名、嵌套超过 64 层（消息对象是第 1 层）。没过即上表第一行：-32700，`data.code` 为 `PROTOCOLS_VALIDATION_001`，`id` 为 `null`（不从没过检查的文本里取 `id`），HTTP 400，不进入 JSON-RPC 的处理，不执行任何 tool；stdio 接着读下一行，会话不结束。`arguments` 是消息的一部分，它里面的这些问题同样在这里拒绝，不再成为 `tools/call` 的 `isError` 结果。

## 生命周期与传输

- `initialize`：答复 `protocolVersion`（固定为本服务端版本；客户端请求其他版本时也如此，由客户端决定是否继续）、`capabilities.tools.listChanged = false`、`serverInfo`（`name` 默认应用名、`version` 默认应用的版本（入口程序集的信息版本，去掉构建元数据；2026-11-12 修订，ADR-0209：以前是框架版本，`initialize` 匿名可调，它告诉访问者该找哪个版本的已知缺陷），可由 `XiHan:Protocols:Mcp:ServerName` / `ServerVersion` 覆盖）、可选 `instructions`（`XiHan:Protocols:Mcp:Instructions`）。
- `ping` → `{}`。
- 通知（没有 `id` 的消息，如 `notifications/initialized`）与客户端发来的响应（有 `result` / `error` 而无 `method`）不答复：HTTP 202，无正文。
- `POST <pattern>`（默认 `/mcp`）一条消息一个答复，`Content-Type: application/json; charset=utf-8`；不开 SSE 流，不建会话（不发 `Mcp-Session-Id`）；`GET` / `DELETE` 为 405。
- 节点角色（2026-11-30 写明，ADR-0370）：本节点没有 `http` 角色（RFC-0002「节点角色」）时 `MapXiHanMcp()` 不映射端点，返回不含端点的路由组；没有装配 MCP 协议特性照样在映射时报出。没有配置节点角色时照常映射。
- 入口校验（2026-11-12 修订，ADR-0199；以前都不校验，本机开着的 MCP 服务能被任意网页用 `text/plain` 的简单请求调用匿名 tool，借 DNS 重绑定还能读到结果）。按下面的顺序，任一不过即以表中的错误答复，不读或不再读请求体、不进入 JSON-RPC：
  1. `Origin`：请求带 `Origin` 头时，它必须是 `XiHan:Protocols:Mcp:AllowedOrigins` 列出的源之一，否则 403（MCP 规范要求服务端校验 `Origin`）。源按 `scheme://host[:port]` 比较（不分大小写，缺省端口省略）；`null` 与解析不了的 `Origin` 一律拒绝。不带 `Origin` 的请求（非浏览器客户端）不受影响。缺省列表为空：浏览器里的客户端（如 MCP Inspector）要把它的源配进去。
  2. `Content-Type` 必须是 `application/json`（不分大小写，忽略参数），否则 415：浏览器的简单请求（`text/plain`、表单）因此调用不了。
  3. 请求体不超过 `XiHan:Protocols:Mcp:MaxRequestBodyBytes`（正整数，缺省 4 MiB），否则 413；`Content-Length` 已经超过的不读，没有声明长度的边读边计数，读到上限多一个字节即停。
- `initialize` 与 `tools/list` 不要求认证：匿名客户端能看到全部 tool 的名字与 Schema。不想公开时给整个端点加要求（`MapXiHanMcp().RequireXiHanAuthentication()`），凭据在外层认证（ADR-0209）。
- Streamable HTTP 的请求凭据由宿主在外层认证：凭据无效时整个请求以 Problem Details 拒绝（401 `SECURITY_DENIED_003`，带 `WWW-Authenticate` 质询，见 `protocol/http.md`），不进入 JSON-RPC；应用未就绪时 503。按契约的授权在每个 `tools/call` 的管道里判定，未授权是 `isError` 结果。
- stdio：stdin 每行一条消息（空行跳过），答复是一行紧凑 JSON 写到 stdout，通知与客户端发来的响应不答复；stdin 关闭即结束会话，命令以 0 退出。日志只写 stderr。消息顺序处理，一条处理完再读下一条。`mcp` 命令把 stdin 的字节按 UTF-8 解码（开头的 UTF-8 BOM 不算内容），与控制台代码页无关——Windows 上重定向的标准输入若按控制台输入代码页（如 936、437）解码，非 ASCII 的参数会成乱码。读法是先按字节分行、再把每一行严格解码（RFC-0001「写出与转交」；2026-11-27 修订，ADR-0320；以前 .NET 先按宽松的 UTF-8 把整个 stdin 解码成文本再分行，非法的字节换成 U+FFFD，`tools/call` 照常执行）：
  - 一行以 LF、CR 或 CR LF 结束，行尾不算内容；最后一行可以没有行尾。只有空白（RFC-0001「空白字符」）的行跳过。
  - 一行里有非法的 UTF-8（编码成 UTF-8 的代理项、截断的序列、过长编码、不可能出现的字节如 `0xFF`）即这一行不是 JSON：答复解析错误（-32700，`data.code` 为 `PROTOCOLS_VALIDATION_001`，`id` 为 `null`，与上表「请求体不是 JSON」相同），这一行不处理，接着读下一行，会话不结束。
  - 不先换成 U+FFFD 再处理：换出来的仍是合法的 JSON，`tools/call` 会以另一份参数执行。
  - 一行不超过 `XiHan:Protocols:Mcp:MaxStdioLineBytes` 个字节（正整数，缺省 4194304 即 4 MiB，与 HTTP 入口 `MaxRequestBodyBytes` 的缺省相同，同一条消息经两种传输都收得下；行尾不算，输入开头的 UTF-8 BOM 不算）。超过的一行读不进：已经读到的部分不再保留，其余的字节读到行尾为止丢弃、不缓冲，答复与非法的 UTF-8 同一个解析错误（-32700，`PROTOCOLS_VALIDATION_001`，`id` 为 `null`），这一行不处理，接着读下一行，会话不结束；输入在这一行里结束时同样答复一次，再结束会话。刚好等于上限的一行照常处理（2026-11-27 写明，ADR-0331；以前一行的长度不设上限，整行缓冲进内存，ADR-0320 备选 20）。
  - 每一行解码之后照上面「JSON 文本的共同检查」处理。
- stdio 的答复：答复只含 ASCII 字符（JSON 里的非 ASCII 字符一律转义为 `\uXXXX`），按任何兼容 ASCII 的控制台输出代码页写出都是同样的字节，即合法的 UTF-8（ADR-0083）。
