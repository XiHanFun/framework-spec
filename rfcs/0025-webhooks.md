# RFC-0025 入站 Webhook 协议适配

> 状态：已采纳 | 日期：2026-11-30 | 对应 ADR：0368 | 参考实现：`XiHan.Framework.Protocols.Webhooks` | 规范性文本：`spec/protocol/webhooks.md` | 一致性档：`host`

## 摘要

新增协议适配器 `Protocols.Webhooks`：第三方回调按接收方类型进来，报文按原样存下、由接收方验签，再以服务身份经完整内核管道调用一个内部操作，最后按对方要求的格式应答；存下的报文可以按标识批量重放。术语表与包 ID 文法的 `Protocol` 闭集加入 `Webhooks`，能力 `protocols.webhooks@1`，调用来源协议 `webhooks`。

## 动机

- 操作的 HTTP 请求体只收 JSON（`protocol/http.md`）：浏览器跨站能发的简单请求（表单、`text/plain`）因此调不到操作。这条防跨站的规则不放宽。
- 第三方回调却常常是表单或原始文本，签名在报文里，还要按对方的格式应答（纯文本 `success`、对方规定的 JSON）。没有适配器时，应用只能逐个写绕过管道的端点，每个都要自己处理限长读取、验签、进管道、应答，事务、审计与追踪也接不上。
- CloudEvents 入站（`protocol/cloudevents.md`）只收 CloudEvents，信封里的租户与主体由发送方给出，端点要由宿主加权限，不适合第三方。

## 设计

逐条规则在 `protocol/webhooks.md`，本节只留要点与取舍。

### 1. 接收方

一种回调一个接收方，按类型登记（类型是路由段）。接收方声明请求体上限与处理方式，实现验签、派发与应答三步。类型在登记时给出，不是接收方实例的属性：接收方因此可以是作用域服务（验签要查数据库里的密钥），同一个实现也可以按不同类型登记多次，与消息处理器按主题登记同一做法。

### 2. 端点与安全

- `MapXiHanWebhooks(prefix)`，缺省 `/webhooks`；`GET` 与 `POST`，`{kind}` 之后的子路径交给接收方。
- 端点不经宿主的内核管道：不认 `Authorization` 与 `Cookie`，不产生主体；能证明发送方身份的只有验签。端点上的授权要求不会被判定，挂了即启动失败。
- 来源地址钩子（白名单等）在读请求体之前判定；请求体按接收方的上限有界地读，超过即拒绝；第三方的 `baggage`、`Accept-Language`、`xihan-deadline` 不进调用上下文。
- 来源限流复用 RFC-0006 的分区限流：内层调用的来源协议是 `webhooks`、来源地址是请求的对端地址。

### 3. 存储与重放

存储是钩子：写下原始报文、回写验签与处理结果、按标识批量取。缺省实现是有上限的内存环形缓冲；持久化（报文管理、保留期、打码）由应用提供。重放用存下的报文再走一遍接收方，重新验签，所以验签的时效以报文的接收时刻为准。处理方必须幂等。

### 4. 处理方式

沿用 CloudEvents 入站的两种：`Dispatch` 在请求内调用操作、处理结果决定应答；`Defer` 交给有上限的后台队列后立即应答。`Defer` 不经消息代理：报文已经在存储里，进程内的队列只负责尽快处理，进程停止时没处理完的以重放补上，适配器因此不依赖消息子系统。

### 5. 服务身份

内层调用的主体是认证方案 `Webhook`、ID 为接收方类型的服务主体，调用不带凭据。全局要求登录的应用照常放行；租户由接收方在派发时给出，没给即平台调用。关联 ID 是报文的标识，日志、审计与存储里的记录能对上。

## 错误码

`PROTOCOLS_NOTFOUND_005`、`PROTOCOLS_NOTFOUND_006`、`PROTOCOLS_DENIED_002`、`PROTOCOLS_DENIED_003`、`PROTOCOLS_VALIDATION_017`、`PROTOCOLS_VALIDATION_018`、`PROTOCOLS_UNAVAILABLE_003`、`PROTOCOLS_UNAVAILABLE_004`，含义见 `conventions/error-codes.md` 与 `protocol/webhooks.md`「错误码」。

## 一致性

属于 `host` 档。适配器的行为都在 HTTP 与存储钩子上，没有跨语言的编码或文法要回放，暂不设向量；.NET 参考实现以集成测试覆盖表单、JSON、原始文本三种请求体，超限，验签失败，处理失败的应答，两种处理方式与同一报文的重放。

## 与 .NET 的映射

| 概念 | .NET |
| --- | --- |
| 特性 | `WebhooksProtocolFeature`（`xihan.protocols.webhooks`，提供 `protocols.webhooks@1`，依赖 `kernel.hosting@1`） |
| 登记接收方 / 来源地址钩子 | `services.AddWebhookReceiver<TReceiver>(kind)`、`services.AddWebhookSourceFilter<TFilter>()` |
| 接收方 | `IWebhookReceiver`：`MaxBodyBytes`、`Processing`、`VerifyAsync`、`DispatchAsync`、`WriteAckAsync` |
| 原始报文、派发、应答 | `InboundWebhook`、`WebhookDispatch`、`WebhookAck` |
| 存储 | `IInboundWebhookStore`（`SaveAsync`、`RecordVerificationAsync`、`RecordProcessingAsync`、`FindManyAsync`），缺省 `InMemoryInboundWebhookStore` |
| 重放 | `WebhookReplayer.ReplayAsync(ids)` |
| 来源协议、服务主体 | `InvocationProtocols.Webhooks`、`WebhookIdentity.Scheme` |

## 非目标与未决

- 不提供各家平台的接收方实现（支付、短信、代码托管等）：验签算法与应答格式属于应用或单独的包。
- 不替发送方去重：处理方幂等，框架不加幂等键。
- 后台处理不跨进程、不持久化队列；需要至少一次语义时由持久化存储配合重放，或由被调用的操作把工作交给消息子系统。
