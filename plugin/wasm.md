# Wasm 插件 ABI v1

> 规范性（Experimental）。协议 `xihan.plugin.v1`（`plugin.proto`，RFC-0017、RFC-0018）。参考实现：`XiHan.Framework.Plugins.Wasm`；一致性：`XiHan.Framework.Plugins.Conformance` 的 `WasmPluginConformance`。

Wasm 插件与进程外插件共用同一套消息；本文只定义载体：模块形态、内存约定、导出与导入、沙箱、生命周期映射与中间件钩子。

Wasm 插件可以贡献操作、事件处理器与中间件，不能贡献协议适配器、宿主与 Provider。ABI v1 以 Experimental 发布：只增不改，但不承诺同一大版本内不升版本。

> 2026-11-24：原先只写在 RFC-0018 里的几条规则并入本文（ADR-0276），内容不变：可贡献的范围与 ABI 的演进（上一段）、可用的 WebAssembly 提案（§1）、握手应答的核对（§3）、单条日志的上限、`net.outbound:` 声明即被拒与再入计入嵌套深度（§4）、表的元素数上限、健康轮询与崩溃细节的写法（§5）。RFC-0018 在这些地方改为引用本文。

## 1. 模块形态

- 目标 `wasm32`，WASI preview 1（`wasi_snapshot_preview1`）reactor：可选导出 `_initialize`（有则实例化后调用一次）；导出 `_start` 的命令式模块不被接受。
- 必须导出线性内存 `memory`。
- 清单 `isolation` 为 `wasm`，`entry` 指向插件目录里的 `.wasm`（二进制格式）；宿主可额外接受 `.wat` 文本，文本格式不是规范性内容。
- 一个插件一个模块；宿主在加载时编译，每个插件一个长期存活的实例。
- 宿主不启用 threads、SIMD 以外的实验性提案；bulk memory、multi-value、reference types 按 wasmtime 默认开启。

## 2. 编码与内存约定

- 所有消息按 proto3 JSON 映射编码为 UTF-8 文本：字段名 lowerCamelCase，`bytes` 为 base64，枚举为名字，缺省值可省略，未知字段忽略。
- 宿主按严格的 UTF-8 解码客体写来的消息（导出函数的响应与导入函数的请求，RFC-0001「JSON 文本」）：有非法的 UTF-8 字节序列的消息与不是合法 proto3 JSON 的消息同样处理，未知字段里的也算，不先把非法的字节换成 U+FFFD 再解析（2026-11-26 写明，ADR-0312；以前 .NET 宽松解码，换出来的消息照常读入）。宿主写给客体的消息总是合法的 UTF-8。
- 客体写来的每条消息还要整条过 RFC-0001「JSON 文本」的共同检查：字符串与成员名里没有孤立代理项的转义，任何一层（未知字段的值也算）没有重复的成员名，嵌套不超过 64 层（最外层的对象是第 1 层）。没过的消息与不是合法 proto3 JSON 的消息同样处理，与上一条有非法 UTF-8 的消息同一处置，整条消息不合法，不挑出其中读得出的字段，与进程外插件的 protobuf 消息读不进是同一个结果（2026-11-27 写明，ADR-0345；以前 .NET 照 proto3 JSON 解析器的缺省读入：重复的成员后一个覆盖前一个，映射的键同此，未知字段里的不看，层数到解析器自己的上限为止，同一条消息在不同的读者那里可能读成不同的字段；孤立代理项的转义本来就读不出）：
  - 导出函数的响应：这次调用以 `PLUGINS_UNEXPECTED_001` + `plugins.process.failed` 结束（`phase` 为导出函数名，如 `xihan_invoke`，`reason` 为 `the response is not a valid JSON message`）。运行期的调用（操作、事件、健康与中间件钩子）随之按崩溃处理，实例按 §5 退避重建；中间件钩子的应答读不出时失败即关闭（§6），调用以这个错误结束。启动与发现阶段的响应读不出照 §5 那一阶段的失败处理。
  - 导入函数的请求：只让这次回调失败，不陷阱，实例照常服务。`invoke` 以 `Status.error` 为 `PLUGINS_VALIDATION_005` + `plugins.module.invalid` 应答（`reason` 为 `xihan.invoke received an invalid InvokeRequest`）；`publish` 不发布任何一项，结果只有一项这样的错误（`reason` 为 `xihan.publish received an invalid PublishRequest`）。
- 传入：宿主调用 `xihan_alloc(len)` 取得偏移，写入请求，再调用导出函数 `(ptr, len)`；写入的内存由插件处理完请求后自行回收。
- 传出：导出函数返回 `i64`，`(ptr << 32) | len` 指向客体内存里的响应；宿主复制后调用 `xihan_free(ptr, len)`。返回 `0` 表示插件无法给出响应，宿主按崩溃处理。
- `xihan_alloc` 失败返回 `0`，宿主按 `PLUGINS_UNAVAILABLE_002` 处理。

## 3. 导出（插件实现）

| 导出 | 签名 | 必需 | 消息 |
| --- | --- | --- | --- |
| `memory` | memory | 是 | — |
| `xihan_abi_version` | `() -> i32` | 是 | 返回 `1` |
| `xihan_alloc` | `(size: i32) -> i32` | 是 | — |
| `xihan_free` | `(ptr: i32, size: i32)` | 是 | — |
| `xihan_handshake` | `(ptr: i32, len: i32) -> i64` | 是 | `HandshakeRequest` → `HandshakeResponse` |
| `xihan_configure` | 同上 | 是 | `ConfigureRequest` → `ConfigureResponse` |
| `xihan_start` | 同上 | 是 | `StartRequest` → `StartResponse` |
| `xihan_stop` | 同上 | 是 | `StopRequest` → `StopResponse` |
| `xihan_health` | 同上 | 是 | `HealthRequest` → `HealthResponse` |
| `xihan_invoke` | 同上 | 是 | `InvokeRequest` → `InvokeResponse` |
| `xihan_handle_event` | 同上 | 声明了订阅时 | `HandleEventRequest` → `HandleEventResponse` |
| `xihan_middleware` | 同上 | 清单 `contributes.pipeline` 非空时 | `MiddlewareRequest` → `MiddlewareResponse` |

- `xihan_abi_version` 返回宿主不支持的版本、缺少必需导出、签名不符、导入了宿主不提供的函数，都是 `PLUGINS_VALIDATION_005`。
- 没有 `WatchHealth` 与 `InvokeStream`：健康只轮询；声明 `streaming: true` 的操作在握手时按 `PLUGINS_VALIDATION_004` 拒绝。
- 未声明的操作：`xihan_invoke` 返回 `Status.error` 为 `KERNEL_NOTFOUND_001` 的应答（没有 gRPC `Unimplemented`）。
- 握手请求的 `hostEndpoint` 为空：回调经 §4 的导入函数。
- 握手应答的核对规则与 `handshake.md` §3 相同（清单一致、操作在 `contributes.operations`、健康项在 `contributes.health`、中间件在 `contributes.pipeline`）。

## 4. 导入（宿主提供，模块名 `xihan`）

| 导入 | 签名 | 权限 | 语义 |
| --- | --- | --- | --- |
| `log` | `(level: i32, ptr: i32, len: i32)` | 无 | 一行日志；`level` 0–5 = trace / debug / information / warning / error / critical；来源 `plugins.<清单 ID>` |
| `invoke` | `(ptr: i32, len: i32) -> i64` | `capability:kernel.pipeline` | `InvokeRequest` → `InvokeResponse`，语义同 `Host.Invoke` |
| `publish` | `(ptr: i32, len: i32) -> i64` | `capability:messaging.queue` | `PublishRequest` → `PublishResponse`，语义同 `Host.Publish` |

- 导入函数的响应由宿主经 `xihan_alloc` 写入客体内存并返回 `(ptr << 32) | len`。
- `log` 一条最多读 16384 字节，超过的部分不读，宿主另记一条告警（ADR-0186）。
- 权限判定同 `invocation.md` §5：须在清单声明且已被授予，授予而未声明的不放行；未声明或未授予不陷阱，返回 `Status.error = PLUGINS_DENIED_002`。
- 租户判定同 `invocation.md` §5：调用串行，`invoke` 元数据的 `xihan.tenant` 与 `publish` 信封的 `xihantenant` 只能是当前调用的租户，没有当前调用（实例化期间的 `_initialize`）时不能带租户；越界不陷阱，返回 `PLUGINS_DENIED_002`（2026-11-12 修订，ADR-0195）。
- 回调在当前调用的截止时间内完成，并随当前调用取消：`invoke` 发起的新调用，截止时间取请求 `metadata.deadline` 与当前调用截止时间中较早者（请求没给时就是当前调用的截止时间），取消令牌随当前调用；`publish` 同样以当前调用的截止时间与取消约束。当前调用是宿主进入模块的那次导出调用（操作与事件为调用上下文的截止时间，没有时取调用时限；中间件为中间件时限；生命周期调用为宿主的调用时限），再入不另设截止时间。到期时宿主不再等待，导入函数返回 `KERNEL_TIMEOUT_001`（截止时间到达之前被取消为 `KERNEL_CANCELLED_001`；回调的计时器已触发或时钟已过截止时间即超时，当前调用同时被取消也一样，不再等待与回调已返回两条路径同一判断）：`invoke` 为 `Status.error`，`publish` 为尚未完成的各项。嵌套深度上限 8，超过返回 `PLUGINS_UNAVAILABLE_002`。
- WASI：时钟与随机数可用；stdin 为空；stdout / stderr 写入即丢弃（2026-11-12 修订，ADR-0186；以前写到插件工作目录下的 `stdout.log` / `stderr.log`，文件大小没有上限），日志走 `xihan.log`；`poll_oneoff` 与 `clock_time_get` 由宿主实现：睡眠最多到当前调用的截止时间，调用被取消时立即醒来，没睡到订阅的时刻就以 epoch 中断结束这次调用（`KERNEL_TIMEOUT_001`），文件描述符订阅立即就绪；无参数；环境变量只有 `XIHAN_PLUGIN_PRIMITIVES`、`XIHAN_PLUGIN_PROTOCOL_VERSIONS`、`XIHAN_PLUGIN_INSTANCE`、`XIHAN_PLUGIN_LOCALE`。
- 文件系统：`fs.read:<客体路径>` / `fs.write:<客体路径>` 各预开放一个目录（只读 / 可写）；宿主侧目录由宿主配置映射，未映射视为未授予（`PLUGINS_DENIED_001`）。
- 网络：ABI v1 不提供套接字；`net.outbound:` 永不授予，清单声明了它即加载失败（`PLUGINS_DENIED_001`）。
- 再入：插件回调宿主期间，宿主可能在导入函数返回前再次调用该模块的导出（它自己贡献的中间件、操作或事件处理）；再入在同一线程上同步完成、受外层调用的截止时间约束，再入的嵌套深度计入回调的嵌套深度上限。模块跨导入调用不得持有不可重入的借用或锁。

## 5. 实例、沙箱与生命周期

- 每插件一个实例，调用串行；并发到达的调用排队，排队时间计入截止时间。
- 内存与栈有上限（宿主配置；参考实现默认 64 MiB / 1 MiB）；超限表现为 `memory.grow` 失败或陷阱。每个表的元素数也有上限（宿主配置；参考实现默认 100000），`table.grow` 超过即失败（返回 -1）（ADR-0186）。
- CPU：宿主按截止时间中断（epoch 中断）：生命周期调用用宿主的调用时限，中间件用中间件时限，操作与事件用调用上下文的截止时间（没有时取调用时限）；中断后调用方得到 `KERNEL_TIMEOUT_001`，实例重建。
- 状态机同 `lifecycle.md`：实例化（含 `_initialize`）+ `xihan_handshake` → `Resolved`；`xihan_configure` → `Configured`；`xihan_start` → `Started` → `Ready`；健康轮询 `xihan_health`；`xihan_stop` 后丢弃实例 → `Stopped`。
- 健康：宿主按配置的间隔轮询 `xihan_health`，连续失败达到阈值视为失效。
- 崩溃：任何陷阱（含栈溢出、内存超限与未处理的 panic）或 `xihan_*` 返回 `0`：插件 `Failed`（`PLUGINS_UNEXPECTED_002`；细节 `trap` 只写陷阱种类或异常类型，陷阱原文只进日志，ADR-0115），宿主 `Degraded`，按 `lifecycle.md` §6 退避重建实例并重走握手、配置、启动；重建后的握手声明必须与首次一致。
- 启动阶段的失败（2026-11-27 写明，ADR-0337；以前 .NET 不在后台重试，留给下一次调用按需再试）：宿主装配时启动 `onStartup` 的插件、运行期加载（`LoadAsync`）后启动插件，组装 `Configure` 请求（`lifecycle.md` §2）、`xihan_configure` 或 `xihan_start` 失败：丢弃实例，插件 `Failed`，与进程外插件相同（`lifecycle.md` §6）按退避重启实例并重走握手、配置、启动，计入 `RestartLimit`；运行期加载的这类失败照样返回给调用方，插件保持 `Failed` 并按策略重试，直到 `UnloadAsync`。重启时的实例化、握手与核对失败同样接着退避。退避期间的调用与投递以 `PLUGINS_UNAVAILABLE_001` 失败，不按需抢在退避之前重建，与崩溃之后的重建相同。发现阶段（按目录发现与运行期加载时的实例化与握手）失败的插件不重试；懒激活插件在首次调用时启动失败照 `lifecycle.md` §6：该次调用失败，下一次调用再尝试启动。
- 发现时被拒（清单、权限、模块文件不存在）同 `lifecycle.md` §1：以 `Failed` 登记、是健康条目、记日志、不重试。
- 消息目录、代理操作与清单声明的权限码的登记同 `invocation.md` §1：一个插件的目录、权限码与操作全进或全不进，同名目录的模板冲突、声明的权限码与已登记的重复、与已有操作重名、引用了未登记的权限码或不存在的策略，配置阶段发现的启动失败，运行期 `LoadAsync` 返回失败、不留下任何目录、权限码与代理操作。卸载（`UnloadAsync`）按归属撤回插件登记的代理操作、权限码、消息目录与贡献的中间件，之后可以直接再加载（`invocation.md` §1、本文 §6）。
- 激活：`onStartup` 加载时实例化并启动；`onOperation:` / `onEvent:` 在加载时实例化、握手后丢弃实例，首次调用或投递时再实例化。
- 宿主进程：wasmtime 的陷阱处理与 Windows 用户态影子栈（CET）冲突，影子栈强制时陷阱会让进程 fail-fast；.NET 宿主的可执行项目必须设置 `<CETCompat>false</CETCompat>`，宿主在创建引擎前检测并以 `PLUGINS_UNAVAILABLE_003` 拒绝。
- 每个插件是宿主的健康条目 `plugins.<清单 ID>`。

## 6. 中间件钩子

清单 `contributes.pipeline[]`（`middleware`、`stage`、`before`、`after`）的每一项在宿主管道的对应阶段插入一个中间件，归属为插件清单 ID，排序同 RFC-0004；`stage` 不得是 `handle`。宿主以 `<清单 ID>:<middleware>` 为名登记它。`before` / `after` 的每一项先按本插件 `contributes.pipeline` 里的 `middleware` 解析为本插件的中间件；否则原样作为宿主管道里的中间件名（RFC-0004 第 7 条）：另一个插件的 `<清单 ID>:<middleware>`，或只登记一次的宿主中间件的类型全名。配置阶段发现的插件，目标与按类型声明的约束一样在宿主排序管道时解析（构建或打印管道时）；运行期 `LoadAsync` 的插件在登记时立即解析（RFC-0004「运行期改动」）。未登记、有歧义或不在同一阶段为 `KERNEL_PIPELINE_003`，成环为 `KERNEL_PIPELINE_001`，都是配置错误。每次调用，宿主在进入下游前后各调用一次 `xihan_middleware`（消息见 `plugin.proto` 的 `MiddlewareRequest` / `MiddlewareResponse`）：

- `before` + `CONTINUE`：合并 `baggage`（未登记的键丢弃，`xihan.principal` 与 `xihan.tenant` 不可改写）后进入下游（2026-11-12 修订，ADR-0195：以前中间件能改写 `xihan.tenant`，Tenant 阶段之前的插件中间件能把调用放进任意启用的租户）。
- `before` + `SHORT_CIRCUIT`：把 `outcome` 写为调用结果，不进入下游；`outcome` 缺失或不是失败时按 `KERNEL_VALIDATION_001` 处理。
- `after`：只观察；`action` 与 `baggage` 忽略。
- 中间件看不到请求与响应载荷，不能改写载荷。
- 失败即关闭：钩子失败时调用以这个失败结束（before 不进入下游；after 在下游成功时把结果改为失败，下游已经失败时保留下游的原因），失败的码与操作调用的同一种失败相同：陷阱或返回 `0` 为 `PLUGINS_UNEXPECTED_002`（§5），超时（中间件时限）为 `KERNEL_TIMEOUT_001`（§5），应答读不出为 `PLUGINS_UNEXPECTED_001` + `plugins.process.failed`（§2），这三种插件都按崩溃处理并重建实例；插件不在可服务状态（退避重建中、已停止）为 `PLUGINS_UNAVAILABLE_001`。2026-11-29 更正（ADR-0355）：以前这一条把陷阱、超时与返回 `0` 都写成 `PLUGINS_UNAVAILABLE_001`，与 §5 不一致；.NET 一直照 §5。
- 按归属登记与撤回（ADR-0088）：插件的中间件归属是它的清单 ID，次序约束只声明在它自己的中间件上。
  - 运行期 `LoadAsync` 贡献中间件的插件：代理操作、声明的权限码与中间件一次登记、全进或全不进——中间件经 `PipelineBuilder.UseOwned` 成组登记并立即排序核对，约束目标未登记、有歧义、跨阶段（`KERNEL_PIPELINE_003`）或成环（`KERNEL_PIPELINE_001`）时 `LoadAsync` 返回该错误，已登记的操作与权限码撤回，管道不变。登记成功之后开始的调用经过它的中间件；插件随后启动失败、保持 `Failed` 时，与配置阶段发现的插件一样，它的中间件失败即关闭，`UnloadAsync` 把它们撤出。
  - 卸载（`UnloadAsync`）先经 `PipelineBuilder.RemoveOwnedBy` 撤回插件的全部中间件，再撤回代理操作与权限码、接着撤回消息目录，最后停止插件。撤回之后开始的调用不再经过它的中间件，经过它原来所在阶段的调用照常进入下游、不因插件已卸载而失败；撤回之前已经进入管道的调用按进入时的管道走完，仍经过它的中间件：插件停止之前照常执行钩子，停止之后钩子以 `PLUGINS_UNAVAILABLE_001` 失败即关闭（before 不进入下游；after 在下游成功时把结果改为失败）。宿主等这些调用离开运行时之后再释放实例。
  - 别的中间件（另一个插件或宿主）以次序约束引用了它的中间件时卸载被拒（`KERNEL_PIPELINE_003`），什么都不撤，插件照常服务；先卸载或撤回引用方。
  - 卸载之后同一插件（同一版本或新版本）可以直接再加载，中间件按排序规则回到对应的位置；换版本不用重启宿主。

## 7. 一致性

- 向量 `conformance/vectors/plugin/wasm-exports.json`：ABI 版本、必需 / 可选导出的名字与签名、导入表。
- 套件 `WasmPluginConformance`：导出表与 ABI 版本、握手一致性、生命周期、未知操作返回 `KERNEL_NOTFOUND_001`、声明的操作都返回 `status`、中间件两阶段与短路、陷阱后可重建。
