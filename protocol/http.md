# HTTP 载体

> 规范性。参考实现：`XiHan.Framework.Hosting.AspNetCore`（上下文与错误信封）、`XiHan.Framework.Protocols.Http`（操作映射）。

## 上下文映射（RFC-0003）

| 字段 | 请求头 | 说明 |
| --- | --- | --- |
| Trace | `traceparent` | W3C：trace-id、parent-id 与 trace-flags（上游「不采样」原样保留）；缺失或不合法时并入宿主当前的请求 Activity（ASP.NET Core 的请求 Span），也没有时生成新的 trace-id（RFC-0003 规则 7） |
| Baggage | `baggage` | W3C；只保留已登记的 `xihan.` 键，其中 `xihan.tenant` 与 `xihan.principal` 不收（ADR-0121）：调用方的租户与主体只来自认证 |
| Deadline | `xihan-deadline` | 绝对截止时间的文本，文法见 RFC-0003 规则 8；读不出当作没有这个头（见表后） |
| Locale | `Accept-Language` | 没有显式 `xihan.locale` Baggage 时按权重协商写入 |
| Credential | `Authorization` | 原样进入凭据，由 Authenticate 阶段解释 |

`xihan-deadline`（2026-11-24 写明，ADR-0276；以前只写「RFC 3339，UTC」，参考实现用通用的日期解析，比文法宽得多，见 RFC-0003 规则 8）：

- 值按 RFC-0003 规则 8 的文法整串匹配。宿主拿到的是 HTTP 解析器交来的值（首尾的可选空白已按 RFC 9110 §5.5 去掉），不再裁剪，也不换别的日期格式再试。
- 它是单值头：出现多次时各个值以逗号并成一个文本（RFC 9110 §5.3），逗号不在文法里，所以读不出。
- 读不出（不合文法、越界、空值、出现多次）当作没有这个头：请求照常处理，不因此报错；gRPC 的 `grpc-timeout` 这时照常生效（`protocol/grpc.md`）。
- 值不为空而读不出时，宿主应当记一条告警，并对它限频（2026-11-24 增补，ADR-0279；以前宿主不留任何痕迹，调用方用了读不出的写法只能从截止时间没有生效反推）：
  - 告警不带头的原值：它是调用方写的，原样进日志可以伪造日志行，也可以把日志撑大。可以带原值的长度、匹配到的操作 ID 这类宿主自己掌握的信息。
  - 限频：同一类告警在一个固定的窗口里最多记一条，窗口过后的下一条带上这期间被压掉的条数。限频的状态大小固定，不按调用方或原值分别计数。.NET 的窗口是 1 分钟，一个请求只算一次。
  - 值为空不记：调用方没有要截止时间。记不记告警都不改变调用的结果，请求仍按没有截止时间处理。
- 读出的时刻已经过去也照样作为截止时间：调用进入 Resilience 阶段时以 `KERNEL_TIMEOUT_001` 结束（RFC-0004「Resilience 阶段」），HTTP 状态 504。
- 向量 `conformance/vectors/context/http-deadline.json`：请求头到截止时间；文法本身的合法与不合法文本在 `conformance/vectors/plugin/deadlines.json`。

## 操作映射（RFC-0011）

- 路由推导见 `conventions/operation-ids.md`；操作可以在契约上以 `HttpRoute` 声明自己的路由（2026-12-14 增补，ADR-0388），部署的显式覆盖优先于它，写在 `XiHan:Protocols:Http:Routes:<操作 ID>`，统一前缀 `XiHan:Protocols:Http:RoutePrefix`。
- 请求体在 Validate 阶段（Authorize 之后）才读（ADR-0176）：只有 `POST`、`PUT`、`PATCH` 读请求体；有请求体时 `Content-Type` 必须是 `application/json` 或 `+json` 结尾的类型，否则 `PROTOCOLS_VALIDATION_012`（浏览器跨站的简单请求 `text/plain`、表单因此不能调用操作）；超过 `XiHan:Protocols:Http:MaxRequestBodyBytes`（缺省 4 MiB）即 `PROTOCOLS_VALIDATION_011`，有 `Content-Length` 时不读请求体，没有时读到上限即停。两者都是 400。
- 请求载荷 = 路由值 ∪ JSON 请求体 ∪ 查询串，合并成一个 JSON 对象；同名时路由值 > 请求体 > 查询串。路由值与查询串按请求类型序列化元数据里的属性类型写入：布尔、整数、浮点与数值枚举写成 JSON 字面量，集合属性写成数组（单值也是一元数组），其余写字符串；属性名不分大小写匹配并改写成序列化名。没有类型化元数据（插件代理）或找不到属性时按字符串写入，多值写成字符串数组；解析不了的值按字符串写入，由反序列化报出载荷不合法。
- 成功：`create` 201，其余 200；正文为响应类型的 JSON，`Content-Type: application/json; charset=utf-8`。
- 失败：RFC 9457 Problem Details（`application/problem+json`）：`type` = `urn:xihan:error:<错误码>`，`title` = KIND 段，`status` 由 KIND 映射（VALIDATION 400、NOTFOUND 404、CONFLICT 409、DENIED 403 / 认证失败 401——`SECURITY_DENIED_001` 未认证与 `SECURITY_DENIED_003` 凭据无效 / 过期 / 签名不符（RFC 6750 §3.1 的 `invalid_token`）、`SECURITY_DENIED_007` 需要二次验证（RFC 9470，2026-11-30 增补，ADR-0365）、UNAVAILABLE 503 / 限流 429——`KERNEL_UNAVAILABLE_002` 是调用方用超了额度（RFC 6585 §4，2026-11-29 修订，ADR-0360；以前同为 503），并发上限与熔断仍是 503、TIMEOUT 504、CANCELLED 408、其他 500；401 带 `WWW-Authenticate`：凭据无效时只质询被拒的方案，Bearer 为 `Bearer error="invalid_token"`、其他方案只写方案名，没有凭据时逐个质询已装配认证处理器的方案、不带错误码，ADR-0042；需要二次验证时只质询出示的凭据的方案，方案是 Bearer 时为 `Bearer error="insufficient_user_authentication", max_age="<秒>"`（RFC 9470 §3，`max_age` 取 `details.maxAge`）、其他方案只写方案名，ADR-0365），`detail` 为本地化文案，`code`、`traceId` 为扩展字段；`Content-Language` 为文案命中的区域。VALIDATION 种类的错误另带扩展成员 `errors`：对象，键是请求属性的序列化名（camelCase，嵌套用点分路径与下标，如 `lines[0].sku`；根级为空串），值是该字段的本地化消息数组（内核校验器的违规经 `kernel.validation.*` 消息键按调用方区域翻译，与 `detail` 同一通道；应用自校验的文案原样）。所有错误按需带扩展成员 `details`：对象，只收 `Error.Details` 里的字符串、布尔、数值、UUID 与时间等标量（如 `id`、`capacity`、`retryAfter`），集合与对象不输出。
- `Retry-After`（2026-11-29 新增，ADR-0360）：状态码为 429 或 503、`Error.Details` 的 `retryAfter` 是非负数值（秒）时写 `Retry-After: <秒>`（RFC 9110 §10.2.3 的 delay-seconds），带小数的向上取整，不让客户端提前重试；没有、为负或不是数值时不写，其余状态码不写。内核的限流（`KERNEL_UNAVAILABLE_002`）与熔断（`KERNEL_UNAVAILABLE_004`）都带 `retryAfter`。
- 不发布：`Expose` 不含 `Http` 的操作、`Stability.Internal` 的操作。
- 端点跟随登记表（2026-11-23 修订，ADR-0251；以前在映射时取快照，此后登记的操作没有路由，撤回的操作的路由留着并答复 `KERNEL_NOTFOUND_001`）：`MapXiHanOperations()` 映射一个随 `OperationRegistry` 变化的端点集合（变更令牌，RFC-0011）。此后登记的操作（插件运行期加载、首次握手失败后重试成功）立即有路由；撤回的操作随之没有路由，请求按宿主对未匹配地址的处理答复（通常是 404）。已经在执行的请求照常完成。映射的返回值上加的约定作用于每个操作端点，含此后出现的。
- 路由冲突：两个操作得到同一条路由时（方法相同，模板相同或只差路由参数的名字与字面段的大小写，后两种匹配的是同一批请求，2026-12-14 写明，ADR-0388；以前只比模板文本，这两种启动成功、请求到来才以 500 失败），映射时已登记的启动失败（`PROTOCOLS_CONFLICT_002`）；此后登记的经 `EnforceAdditions` 核对，与已登记的或同一组里的重复即整组不登记，返回同一错误码，已有的路由不变。
- 节点角色（2026-11-30 写明，ADR-0370）：本节点没有 `http` 角色（RFC-0002「节点角色」）时 `MapXiHanOperations()` 与 `MapXiHanOpenApi()` 都不映射端点，返回不含端点的路由组；路由冲突照样在映射时报出、此后的登记照样核对，各节点的结论相同。没有配置节点角色时照常映射。

## OpenAPI

- `MapXiHanOpenApi(options?, pattern)` 发布 OpenAPI 3.1 文档（默认 `/openapi.json`，`application/json`），按需从 `OperationRegistry`、权限码注册表、已装配的认证处理器与宿主的全部端点生成并缓存；登记表或分组来源变了（变更令牌）即丢掉缓存，下一次请求重新生成（2026-11-23 修订，ADR-0251；以前第一次请求生成之后不再变）。端点绕过内核管道，不鉴权。`info.title` / `info.version` / `servers` 由应用的 `OpenApiOptions` 指定，缺省标题取应用名、版本取框架版本、不写 `servers`。
- 认证方案：装配了以 `Bearer` 方案工作的 `security.authentication@1` Provider（`Security.Jwt`、`Security.OpenIdConnect`）时发布 `components.securitySchemes.bearer`（`type: http`、`scheme: bearer`、`bearerFormat: JWT`）并挂全局 `security: [{ bearer: [] }]`；没有权限也没有策略要求的操作与端点标 `security: []`。权限码与策略名只走 `x-xihan-*`，不进 scope。其他方案（ApiKey）不发布。
- 操作文案（ADR-0052）：`summary` 取消息目录里 `<操作 ID>.title`（短标题），`description` 取 `<操作 ID>.description`（详细说明）；ID 的 `-` 换 `_`，与 MCP `tools/list` 的 `title` / `description` 同两个键。各自没有就不写，不互相顶替。
  - 授权要求由生成器按区域附在 `description` 末尾一行（文案在框架目录 `protocols.http.openapi_*`）：权限是「需要权限 <码>（<显示名>）」，显示名取消息目录 `permissions.<权限码>.name`（`-` 换 `_`），没有时取权限定义的显示名，都没有时只有码；命名策略是「需要策略 <名>」；只要求登录（`authenticated`）是「需要登录」。没有说明时这一行就是 `description`。各包的文案不再手写权限要求。
  - 装配了本地化时按 `Accept-Language` 协商出的区域分别生成与缓存，响应带 `Content-Language`，缺省区域是本地化选项的默认区域（`en-US`）；没有装配本地化时只有一份文档，没有这些文案。
- 标签（ADR-0052）：顶层 `tags` 列出文档里用到的每个标签（操作的资源段与普通端点的标签），按名字序数排序。
  - `name` 是资源码，不随文案变。
  - `x-displayName` 取 `openapi.tags.<资源段>.name`，`description` 取 `openapi.tags.<资源段>.description`（资源段的 `-` 换 `_`）；没有就不写。
- 分组（ADR-0052）：`OpenApiOptions.Groups` 声明分组：名字（`^[a-z][a-z0-9-]*$`，唯一）、排序、所属特性的清单 ID、可选的额外标签。
  - 运行期的分组（2026-11-23 修订，ADR-0251）：应用可在容器里登记 `IOpenApiGroupSource`（当前的分组与变更令牌），给运行期才有的归属（插件的清单 ID）分组。生成文档时，选项里的分组在前、各来源的按登记顺序在后，合在一起按同样的规则核对（组名唯一且不是 `all`，一个归属只属于一个组），不合规则即生成失败（`ArgumentException`，这是应用的编程错误）。
  - 操作按归属特性（`OperationDescriptor.OwnerId`）入组，一个特性只能属于一个组；普通端点按标签入组，组的标签是组内操作的资源段加额外标签。
  - 全量文档（`pattern`，缺省 `/openapi.json`）在声明了分组时带 `x-tagGroups`：按排序、再按名字列出各组（`name` 是组的显示名）与组内标签；一个标签只出现一次，几个组都有的（资源的操作分属几个特性）归排序靠前的那一组；没进任何组的标签归入最后一组，名字是「其他」（`protocols.http.openapi_ungrouped`）。
  - 每组另发一份文档 `<pattern 去掉 .json>/<组名>.json`（缺省 `/openapi/<组名>.json`）：只含组内的操作与端点、它们引用的组件与权限码。`info.title` 取 `openapi.groups.<组名>.name`（没有取组名），`info.description` 取 `openapi.groups.<组名>.description`（组名的 `-` 换 `_`）。这条地址按请求时的分组答复，不是当时的组名为 404。
  - `GetXiHanOpenApiDocuments(options, pattern)` 列出调用时的全部文档（名字、缺省区域的标题、地址），全量文档在前、各组按排序在后，供宿主登记到文档界面（如 Scalar 的 `AddDocument`）；之后来源新增的分组不会补进已经登记的界面。
- 普通端点：宿主 `EndpointDataSource` 里没有 `OperationDescriptor` 元数据、有 `IHttpMethodMetadata`、带 `IAcceptsMetadata` 或 `IProducesResponseTypeMetadata` 之一、没有 `IExcludeFromDescriptionMetadata` 的路由端点进文档（Hub、健康探针、重定向、静态资源没有描述元数据，自然不进，不做名单）。路由模板参数作必填 `path` 参数（`string`，约束、可选标记与通配前缀去掉）；`IEndpointNameMetadata` 作 `operationId`，`IEndpointSummaryMetadata` / `IEndpointDescriptionMetadata` / `ITagsMetadata` 照搬；`RequireXiHanPermission` / `RequireXiHanPolicy` / `RequireXiHanAuthentication` 的要求出 `x-xihan-permission` / `x-xihan-policy`，权限码并入 `components.x-xihan-permissions` 的收录。`Accepts` / `Produces` 按内容类型写：JSON（`application/json` 或 `+json`）只引用已登记操作的根 Schema（`$ref`）；`multipart/form-data` 是含 `format: binary` 属性（`file`，多文件为 `files` 数组）的对象；表单是对象；`text/*` 与 `string` 是字符串；其余二进制按内容类型写成 `format: binary` 的字符串；有类型没写内容类型的响应按 JSON；没有类型也没有内容类型的响应没有正文；失败响应同操作一样引用 `ProblemDetails`。JSON 类型不做第二套 Schema 推导：端点以 `WithXiHanOperationSchema(request:, response:)` 显式声明同哪个操作的请求 / 响应 Schema，没有声明时按 `Accepts<T>` / `Produces<T>` 的 `T` 与已登记操作的请求 / 响应类型自动匹配（取 ID 最小且有 Schema 的操作）；被引用的根 Schema 提升到 `components/schemas/<title>`（没有 `title` 按操作 ID 拼），操作自己也改为引用它；引用不到以 `PROTOCOLS_VALIDATION_010` 生成失败，不做兜底推导。普通端点与操作共用一条路由以 `PROTOCOLS_CONFLICT_002` 生成失败。
- `paths` 按路由模板分组，方法小写；`operationId` = 操作 ID，`tags` = 资源段，非 `Stable` 的操作带 `x-xihan-stability`；`Deprecated` 的操作另带 OpenAPI 标准的 `deprecated: true`，其余级别不写这个字段（2026-11-24 增补，ADR-0273；以前弃用只在扩展字段里，文档界面与客户端生成器不认它）。全量文档与各分组文档相同。
- 授权扩展（ADR-0031）：按权限码授权的操作带 `x-xihan-permission: "<权限码>"`，按策略授权的带 `x-xihan-policy: "<策略名>"`（二选一，都没有不写，与 `x-xihan-stability` 并列）；声明了二次验证的操作另带 `x-xihan-step-up-max-age: <秒>`（整数，RFC-0008「二次验证」，2026-11-30 增补，ADR-0365），`description` 末尾补一句要求的有效期；`components["x-xihan-permissions"]` 列权限定义，键为权限码、序数排序，值为 `{ "code", "displayName", "description" }`（`description` 为空省略；装配了本地化时 `displayName` / `description` 先取消息目录 `permissions.<权限码>.name` / `.description`，`-` 换 `_`，没有再取定义的，ADR-0052），收录范围 = 文档里已发布操作引用的权限码 ∪ 内核 `PermissionRegistry` 已登记的权限；被引用但未登记的只有 `code`。只给 gRPC / MCP 的操作与 `Stability.Internal` 的操作不进文档，它们引用的权限码不算被引用。前端据此隐藏没有权限的入口、按权限定义生成授权界面。
- 参数：路由模板里的 `{name}` 为必填 `path` 参数；GET / DELETE 的请求 Schema 里其余属性为 `query` 参数，`required` 按 Schema；POST / PUT / PATCH 的请求 Schema 整体作为 `requestBody`（`application/json`，必填）。参数的 `description` 取对应属性 Schema 的 `description`，`requestBody` 的取请求根 Schema 的。
- 字段说明（ADR-0052）：Schema 里的 `description` 来自源生成器折进的 XML 文档注释（RFC-0011），是源语言文案。某个区域要换文案时，消息目录里写 `openapi.schemas.<Schema 名>.description`（根与组件本身）与 `openapi.schemas.<Schema 名>.properties.<属性名>`（属性）。
  - Schema 名是组件名或根 `title`，属性名是 JSON 属性名，都转成 snake_case（`ConstraintRuleDto` → `constraint_rule_dto`，`ruleType` → `rule_type`）。
  - 该区域有这个键就替换，没有就保留 XML 文案。
- 响应：成功状态码同操作映射，正文 Schema 为响应 Schema；成功响应的 `description` 取响应根 Schema 的 `description`，没有时是按区域的「成功」，`default` 的是按区域的「错误」（`protocols.http.openapi_success` / `openapi_error`）；`default` 为 `application/problem+json`，引用 `components/schemas/ProblemDetails`（`type`、`title`、`status`、`detail`、`instance`、`code`、`traceId`，以及 `errors`：字段键 → 字符串数组；`details`：名字 → 标量）。
- Schema 里的 `$defs` 提升为 `components/schemas/<名>`（字符串枚举定义也是一个组件，属性与查询参数以 `$ref` 引用），`#/$defs/<名>` 改写为 `#/components/schemas/<名>`；同名定义以先到者为准（封闭泛型的名字带实参名，不同实参不同名）；`$schema` 不进文档。没有 `OperationSchema` 的操作只发布路径、方法与 `operationId`。
