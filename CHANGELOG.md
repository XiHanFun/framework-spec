# 变更记录

按 RFC-0024「版本」：PATCH 不改规范性内容；MINOR 只增或写死以前不作规定的行为；MAJOR 改已经写明的行为、删除或线上不兼容。`v1.0.0` 之前的 rc 之间允许任何改动。每条注明对应的 XiHan.Framework ADR。

## v1.7.1（2027-01-02）

- PATCH：`plugin/plugin.proto` 的版权头改用统一写法，消息与字段都不变，不影响互通。

## v1.7.0（2026-12-29）

- MINOR：RFC-0005 增加常用读取（读全、取第一条、有没有、按标识取成字典）与不限条数的查询，增加两项可选能力：按条件更新与清除（`UpdateWhereAsync`、`PurgeWhereAsync`，返回行数，修改时间、并发戳、租户与过滤器条件由 Provider 维护）、锁行读取（`FindForUpdateAsync`、`FindManyForUpdateAsync`）；`conventions/batch-first.md` 写明按条件写入没有逐项结果。以前写的是不提供按条件的更新与删除，由 Provider 专属包按需提供；已有的方法与行为都不变，没有实现的 Provider 报 `PERSISTENCE_UNAVAILABLE_008`，不影响互通（ADR-0406）。

- PATCH：RFC-0005 的 SqlSugar 一行写明仓储对文本主键与写入的文本按参数传。以前写的是 MySQL 上的已知限制、由应用避开反斜杠；改的是参考实现的做法，不影响互通（ADR-0100）。

## v1.6.1（2026-12-27）

- PATCH：规范仓库只留文档、JSON 与 proto，去掉 Go 一致性模块、黑盒运行器 `xihan-conformance` 与 `tools/speccheck`。插件的黑盒核对改用 XiHan.Framework 的命令 `xihan plugin verify`，用例相同；向量与档表留在原处，期望值、线上格式与认领的档都不变。RFC-0024 去掉 Go 的 `go.mod` 钉规范模块的要求，Go 的消费方改为从 submodule 读向量；`v1.6.0` 及更早的标签照旧可以取用（ADR-0404）。

## v1.6.0（2026-12-27）

- MINOR：RFC-0022 增加「外部 MCP 工具」：新能力 `ai.mcp`，应用以 MCP 客户端的身份连接别人的 MCP 服务，把选定的工具交给模型，写明连接配置、连接与失败的行为、返回内容的取法与两个上限、密钥与出站的缺省；聊天请求增加 `ExtraTools`（目录之外、只给这次请求用的工具）；新错误码 `AI_TIMEOUT_002`、`AI_UNAVAILABLE_003`。以前没有规定；只在进程内与对外部服务的调用上起作用，不影响互通（ADR-0402）。

## v1.5.0（2026-12-26）

- MINOR：RFC-0022 的 Provider 配置增加 `EmbeddingBatchSize`（≥ 1 的整数，默认 10），「知识库」写明一篇文档的块按它分成几次嵌入批调用、依次执行，任何一批失败即这篇文档的嵌入失败。以前没有规定一次发多少条，参考实现整篇一次发出，超过厂商的单次上限就失败；不影响互通（ADR-0399）。

## v1.4.0（2026-12-19）

- MINOR：RFC-0004「Resilience 阶段」写明熔断器怎么计取消：按触发的令牌归因，下游抛出与写成 `KERNEL_CANCELLED_001` 结果相同。截止令牌已触发算失败；只有调用方取消时既不算失败也不算成功，半开态让出试探名额。以前没有规定，.NET 把抛出的一律算失败、写成结果的一律算成功；熔断器只在进程内起作用，不影响互通（ADR-0391）。
- MINOR：RFC-0005 的 SqlSugar 一行改写分表实体的更新与删除：先跨分表找到行，再到所在的表上加行锁重读，以重读的行比对并发戳；分表字段改到别的表时报 `PERSISTENCE_CONFLICT_001`。以前写的是不加行锁、靠并发戳，两个事务同时改同一行时后提交的会盖掉先提交的，不合「更新时比对」的契约；改的是参考实现的做法，不影响互通（ADR-0393）。
- MINOR：RFC-0021 的推演写明再次到达走过的节点时跳过，其余路径走完；都没有走到结束、终止或故障节点而有路径绕回自己的上游时才是 `Looped`，几条并行路径汇到同一个节点不算。以前写的是「再次到达走过的节点」，没有汇合节点的并行流程能正常执行完，推演却报循环，与「按引擎的规则选边」不合；推演只在进程内起作用，不影响互通（ADR-0394）。
- MINOR：RFC-0021 的书签种类增加 `ChildCallback`：子实例到达终态而父实例的锁几次都等不到时，回调存成父实例上的书签，由轮询送达。以前没有规定送不到时怎么办，参考实现记一条日志就放弃，父实例一直等下去（ADR-0395）。
- MINOR：`packaging/app-manifest.md` 的 Aspire 数据库资源改名为 `<name>-database`，库名仍是 `<app>`，并写明资源名怎么取、重复时怎么改名。以前写的是 `AddPostgres(<name>).AddDatabase(<app>)`，数据库与应用项目同名，照它生成的 AppHost 一启动就失败；注入应用的绑定值不变，不影响互通（ADR-0397）。
- MINOR：`packaging/app-manifest.md` 写明 Aspire 不接受的资源名怎么改写：连续的 `-` 并成一个、结尾的去掉、超长的截短（64 个字符，另建口令参数的三种绑定是 55 个），并写明取名的先后。以前没有规定，这样的绑定名或应用名生成的 AppHost 一启动就失败；注入应用的绑定值不变，不影响互通（ADR-0397）。
- MINOR：`packaging/app-manifest.md` 写明 Kustomize 产物里 Kubernetes 不接受的值怎么改写：绑定的卷名与缺省的 Secret 名、取自 `image.tag` 的标签 `app.kubernetes.io/version`、`config.files` 在 ConfigMap 里的键。以前没有规定，照清单原样写出的产物被 `kubectl apply` 拒绝；Kubernetes 接受的值都不变，挂载目录、镜像引用与容器里的文件名也不变，不影响互通（ADR-0398）。

## v1.3.0（2026-12-14）

- MINOR：RFC-0011 的契约增加 `HttpRoute`：操作声明自己的 HTTP 路由，文本是 `/template` 或 `METHOD /template`；`conventions/operation-ids.md` 写明取用的次序是部署配置的覆盖、契约的声明、推导。没有声明的操作路由不变；生成器诊断增加 `XHG008`、`XHG009`（ADR-0388）。
- MINOR：`protocol/http.md`「路由冲突」写明只差路由参数名或字面段大小写的两条路由也算同一条，以 `PROTOCOLS_CONFLICT_002` 启动失败；以前启动成功，请求到来才以 500 失败（ADR-0388）。

## v1.2.0（2026-12-10）

- MINOR：RFC-0021「用户任务」新增减签 `RemoveAssigneesAsync`、撤销本人的一票 `RevokeAsync`、退回发起人（`UserTaskReturn.ToStarter`）与重新提交 `ResubmitAsync`，`UserTask` 加 `Resubmit`；新增事件主题 `workflow.task.removed`、`workflow.task.revoked`（向量 `workflow-event-topics.json` 改为 27 个）与错误码 `WORKFLOW_CONFLICT_006`（不能撤销）；`WORKFLOW_VALIDATION_002`、`WORKFLOW_NOTFOUND_003` 补上对应的原因。能力 `workflow.execution@1` 新增推演 `IWorkflowSimulator`：按变量与假定的结果走出路径与每个用户任务的指派人，不建实例（ADR-0387）。

## v1.1.0（2026-12-04）

- MINOR：RFC-0005「读写分离」写明 SqlSugar 特性建的每个连接不论配没配从库，每个作用域都用一份配置副本：SqlSugar 的分表写入在执行中途临时置空配置上的 `AopEvents.DataExecuting`，共用时别的作用域在这期间的新增、更新与软删除跳过应用的回调。以前写的是没配从库时作用域共用特性建的那份；改的是同一进程里各作用域之间的隔离，不影响互通（ADR-0384）。
- MINOR：RFC-0014「Nacos Provider」支持 Nacos 3.x：新增选项 `ApiVersion`（`Auto` 默认、`V1`、`V3`），`Auto` 按地址不带凭据探测 `/v3/admin/core/state/liveness`，404 为 v1、v3 信封为 v3；v3 取配置 `/v3/client/cs/config`（`groupName`、`namespaceId`）、登录 `/v3/auth/user/login`，`code` 20004 是不存在，没有监听接口、带已知版本时取一次比较 MD5；多地址只在连不上、超时与探测不出版本时换地址（ADR-0374）。
- MINOR：`packaging/app-manifest.md` 的 Nacos 依赖服务升到 `nacos/nacos-server:v3.3.1`：三个鉴权开关都关、令牌与身份键值取本地固定值，健康检查改为 `/nacos/v3/admin/core/state/readiness`，注入应用的绑定值不变（ADR-0374）。
- MINOR：RFC-0024「版本」第 3 条写明随镜像升级而改变的健康检查与依赖服务自身的环境变量同样算 MINOR（ADR-0374）。
- MINOR：`packaging/app-manifest.md` 的依赖服务镜像升到最新：PostgreSQL `19-alpine`（数据卷改挂 `/var/lib/postgresql`）、Redis `8-alpine`、RustFS `1.0.7`、Kafka `4.4.0`、Nacos `v2.5.5`；已有的 PostgreSQL 数据卷要导出后换镜像再导入（ADR-0373）。
- MINOR：RFC-0024「版本」第 3 条写明打包的依赖服务镜像标签与随之改变的数据卷挂载点只是本地联调的缺省值，升级它们算 MINOR；换产品或改注入的绑定值仍按三级判定（ADR-0373）。

## v1.0.1（2026-12-01）

- PATCH：Go 一致性模块挪到仓库根：模块路径由 `github.com/xihanfun/framework-spec/conformance` 改为 `github.com/xihanfun/framework-spec`，包的导入路径不变，每个版本只打 `vX.Y.Z`、不再打 `conformance/vX.Y.Z`；Go 的消费方把 `go.mod` 里的依赖换成 `github.com/xihanfun/framework-spec`，安装运行器要写明版本，`@latest` 会解析到已停用的子目录模块（ADR-0372）。

## v1.0.0（2026-12-01）

- MINOR：RFC-0005「批量」写明后端对一条命令有上限（参数个数、`IN` 列表长度等）时 Provider 把这次写入分成几条命令依次执行，仍在同一事务里、对调用方透明；SqlSugar 一行写明批量写入与按主键取行分段：取行每段最多 500 个主键，写入每段的行数是参数预算除以实体的列数、最多 500 行，任何一段失败都按这次写入的全部项核对与报告、工作单元回滚，分表实体与差异日志每段各自执行。以前写的是各一次调用，几百上千行在 SQL Server 上超过一次请求 2100 个参数的上限（ADR-0371）。

## v1.0.0-rc.5（2026-12-01）

- MINOR：RFC-0002「节点角色」第 5 条与 RFC-0021「能力」写明没有 `worker` 角色的节点不轮询工作流的到期书签：内存实现不起轮询循环，`Workflow.Database` 不起循环、不竞争轮询领导权，周期什么也不做，手动调用的 `PollOnceAsync`、`HousekeepAsync` 照常；RFC-0009「投递」第 8 条写明发件箱的投递循环是发布的后半段，在每个节点上照常运行、不看节点角色（ADR-0370）。
- MINOR：RFC-0006「等待获取、自动续期与失锁通知」新增第 5 条：本地到期、自动续期、失锁通知与失锁之后续约即返回 `false` 只用于带选项获取的句柄；不带选项获取的句柄保持 `v1.0.0-rc.4` 的约定，续约返回 `false` 或抛出都不改变句柄，之后照常续约、访问存储，失锁通知永不触发（撤回同在「未发布」里的 2026-11-30 增补对它的改动）；「一致性」补上对应用例（ADR-0369）。
- MINOR：`protocol/webhooks.md`「端点」写明没有 `http` 角色的节点不映射入站端点，与其他 HTTP 端点同一规则（ADR-0370）。
- MINOR：RFC-0005 新增「实体过滤器」：应用按实体登记 `IEntityFilter<TEntity>`，每个作用域解析一次，仓储的查找、列表、计数与更新、删除取行时施加，范围外的行视为不存在（写返回 `PERSISTENCE_NOTFOUND_001`）；过滤器失败时调用以它的错误结束；按名暂停要带原因、记日志并通知观察者；SqlSugar 的直查入口 `VisibleAsync<TEntity>(filters, ct)` 施加同一组条件。`conventions/error-codes.md` 的 `PERSISTENCE_NOTFOUND_001` 写明含不满足实体过滤器（ADR-0367）。
- MINOR：RFC-0009 新增「延迟投递」与能力 `messaging.delayed@1`：`IMessageScheduler` 批量排期（信封加 `NotBefore`），不早于 `NotBefore` 投递、不保证准点与顺序、不提供取消，工作单元内经发件箱，没有提供它的 Provider 时能力解析失败、不退化成立即投递。四个代理都提供：内存是有上限的最小堆加一个计时器，Redis 是与流同槽的有序集合、按服务端时间以 Lua 搬进流，RabbitMQ 是按档位的 TTL 队列加死信交换机，Kafka 是按档位预建的延迟主题。发件箱加 `NotBefore` 列，索引带上 `NextAttemptAt`，健康项只数该投递的行、等待时间从 `NotBefore` 起算（以前排在以后的消息也算积压）。新增 `MESSAGING_UNAVAILABLE_006`、向量 `messaging/delay-tiers.json` 与 `messaging/outbox-backlog.json`（`messaging` 档），一致性模块新增 `rules.DelayTier`、`rules.ParseDelayTiers` 与 `rules.OutboxBacklog`（ADR-0366）。
- MINOR：RFC-0008 新增「二次验证」：操作契约的 `StepUpMaxAge`（秒）与权限码或策略一同在 Authorize 阶段判定；主体未认证为 `SECURITY_DENIED_001`，带 `act` 声明（模仿等代为操作的身份）一律为 `SECURITY_DENIED_008`，`auth_time` 没有、不合文法或距今超过有效期为 `SECURITY_DENIED_007`（`details.maxAge`）。RFC-0011 的契约增加 `StepUpMaxAge`；`protocol/http.md` 把 `SECURITY_DENIED_007` 映射为 401 并带 RFC 9470 的 `insufficient_user_authentication` 质询，OpenAPI 带 `x-xihan-step-up-max-age`；`protocol/grpc.md` 映射为 `Unauthenticated`；`KERNEL_VALIDATION_006` 同样覆盖声明了二次验证的操作。新增向量 `security/step-up.json`（`security` 档）（ADR-0365）。
- MINOR：RFC-0002 新增可选成员 `nodeRoles` 与「节点角色」一节：节点在 `XiHan:Hosting:Roles` 以列表声明角色，没有配置就是全部角色，与以前相同；声明了 `nodeRoles` 的特性只在角色相交的节点上启动，其余节点照常装配、不启动。框架认识两个角色：没有 `http` 的节点不映射协议适配器的端点，没有 `worker` 的节点不消费消息、调度引擎不轮询也不参与选主；RFC-0009、RFC-0012、RFC-0013 与 `protocol/http.md`、`grpc.md`、`mcp.md`、`cloudevents.md` 各写明这一条。清单 Schema 加 `nodeRoles`（至少一项、不重复、每项 `^[a-z][a-z0-9-]*$` 且不超过 64 个字符），写出排在 `activation` 之后、没有时不写；插件清单写了它在跨字段一步报 `primitives.manifest.node_roles_not_allowed`。新增错误码 `KERNEL_HOSTING_006`（节点角色配置不合法）；向量 `manifest/manifests.json` 加上声明节点角色的合法与不合法清单，`primitives/kernel-messages.json` 加上新的消息键。（ADR-0370）
- MINOR：新增 RFC-0025《入站 Webhook 协议适配》与规范性文本 `protocol/webhooks.md`（`host` 档）：接收方按类型登记，端点不经宿主管道、不认凭据，报文按原样存下后由接收方验签，再以服务身份（认证方案 `Webhook`）经完整管道调用内部操作并按对方格式应答；`Dispatch` 与 `Defer` 两种处理方式；存储钩子与按标识批量重放。术语表与 `package-ids.md` 的 `Protocol` 加入 `Webhooks`，能力 `protocols.webhooks`，RFC-0003 调用来源新增协议 `webhooks`，错误码 `PROTOCOLS_NOTFOUND_005`～`006`、`PROTOCOLS_DENIED_002`～`003`、`PROTOCOLS_VALIDATION_017`～`018`、`PROTOCOLS_UNAVAILABLE_003`～`004`（ADR-0368）。
- MINOR：RFC-0006「分布式锁」新增「等待获取、自动续期与失锁通知」：带选项的获取可以等待（`WaitTime`、`RetryInterval`）与自动续期（`RenewInterval` 小于存活时间的一半），句柄记本地到期时刻，续期失败、令牌不匹配或本地到期没续上即触发失锁通知 `Lost`、不重试；等待超时返回新登记的 `CACHING_CONFLICT_004`；「一致性」的 `CacheStoreConformance` 增加对应用例（ADR-0369）。
- MINOR：RFC-0005 的 SqlSugar 一行写明 PostgreSQL 连接的会话时区固定为 UTC：`Apply` 在连接串写 Npgsql 的 `Timezone=UTC`，连接串已写成 UTC 以外时区的装配即失败。以前会话时区随服务器缺省，不是 UTC 时 `DateTimeOffset` 存下的时刻差出这个时区的偏移（ADR-0364）。
- MINOR：`plugin/invocation.md` §4 写明宿主只在配置阶段向消息代理订阅：应用可以在配置阶段为运行期才加载的插件预先订阅（主题，方式）；配置阶段之后才登记的插件，握手里宿主没订阅的收不到、记一条警告；插件状态带上握手声明的订阅（ADR-0363）。
- MINOR：`plugin/invocation.md` §2 写明宿主写给插件的 `xihan.principal` 是这次调用的主体：主体已认证时取它的 ID，没有认证时原样传递调用携带的值。以前 .NET 只复制携带的 Baggage，经 HTTP、gRPC 与 MCP 认证的调用到了插件不带主体（ADR-0362）。
- MINOR：RFC-0006 新增「限流」，标题改为《缓存、分布式锁、幂等与限流》。内容如下：
  - `caching.distributed` 的 Provider 可选地提供限流存储 `IRateLimitStore`，算法是 GCRA，以微秒计。内存实现的分区数有上限，Redis 实现用服务端时间。
  - 规则配置在 `XiHan:Caching:RateLimiting:Rules`，按操作、来源地址、租户、主体分区，分区键由规范串的 SHA-256 派生。
  - 判定分两处：只用操作与地址的规则在 Resilience 阶段末尾，用到租户或主体的在 Authorize 阶段开头。不放行的结果是 `KERNEL_UNAVAILABLE_002`。
  - 新增向量 `caching/rate-limits.json`（`caching` 档）与一致性模块的 `RateLimits`。`conventions/error-codes.md` 的 `KERNEL_UNAVAILABLE_002` 写明两个来源。（ADR-0361）
- MAJOR（`v1.0.0` 之前允许）：RFC-0004「Resilience 阶段」的熔断器不再把下游写下的 `KERNEL_UNAVAILABLE_002` 算作失败：既不算失败也不算成功，半开态让出试探名额。「不在内核范围」一句改为指向 RFC-0006「限流」（ADR-0361）。
- MAJOR（`v1.0.0` 之前允许）：`protocol/http.md`「操作映射」中限流 `KERNEL_UNAVAILABLE_002` 的状态码由 503 改为 429；新增：429 与 503 的错误带 `details.retryAfter` 时写 `Retry-After`。`conventions/error-codes.md` 的 `KERNEL_UNAVAILABLE_002`～`004` 写明状态码（ADR-0360）。
- MAJOR（`v1.0.0` 之前允许）：`plugin/wasm.md` §6「失败即关闭」更正钩子失败的码，与 §5 和 §2 对操作调用写的一致：陷阱或返回 `0` 为 `PLUGINS_UNEXPECTED_002`，超时为 `KERNEL_TIMEOUT_001`，应答读不出为 `PLUGINS_UNEXPECTED_001`，插件不可用才是 `PLUGINS_UNAVAILABLE_001`；`conventions/error-codes.md` 的 `PLUGINS_UNAVAILABLE_001` 说明同步。.NET 一直照 §5，线上行为不变（ADR-0355）。
- PATCH：向量 `plugin/plugin-messages.json` 里 `plugins.process.failed` 的 `when` 写明 `phase` 一律小写只说 SDK 一侧，宿主一侧的中间件名照清单原样（ADR-0355）。

## v1.0.0-rc.4（2026-11-29）

- MAJOR（`v1.0.0` 之前允许）：RFC-0013「领导选举」与 RFC-0001「孤立的代理项」写明调度的节点 ID 与 Kubernetes 的持有者标识拒收孤立的代理项，构造选项或从配置读取即启动失败（ADR-0348）。
- MINOR：`plugin/invocation.md` §5 写明 SDK 回调宿主之前核对写进 `metadata` 的 Baggage 值，有孤立的代理项（字节串的实现里是不合法的 UTF-8）即不发请求，结果是 `PLUGINS_UNEXPECTED_001` + `plugins.process.failed`，`reason` 与宿主一侧相同，排在截止时间之后、载荷与 `data` 的编码之前；`plugin-messages.json` 登记这条 `reason`（两个方向）（ADR-0347）。
- MINOR：新增向量 `plugin/error-text-writing.json`（`plugin` 档）：写进插件协议的 `Error` 文案按最大子部分换成 U+FFFD，UTF-16、码点、字节三组输入，期望值由 .NET 算出；一致性模块新增 `ErrorTextWriting` 与 `rules.WriteErrorText`、`WriteErrorTextUTF16`、`WriteErrorTextCodePoints`，认领 `plugin` 档的实现须回放（ADR-0346）。
- MINOR：`plugin/wasm.md` §2 写明 Wasm 宿主读客体写来的每条消息整条过 RFC-0001「JSON 文本」的共同检查（孤立代理项的转义、重复成员、64 层，未知字段里的也算），没过与有非法 UTF-8 的消息同一处置；RFC-0001「JSON 文本」的读取范围加上 Wasm 的协议消息（ADR-0345）。
- MINOR：RFC-0012「S3 Provider」写明批量删除的错误项缺错误码时的 `reason`；「一致性」补上非 ASCII 元数据值的往返（ADR-0344）。
- PATCH：`conventions/error-codes.md` 的 `OBJECTSTORAGE_UNAVAILABLE_001` 说明补上解不成合法值的原样字节（ADR-0343）。
- MAJOR（`v1.0.0` 之前允许）：RFC-0012「S3 Provider」中，整个是 encoded-word 形状的 ASCII 元数据值改为写入前以 `OBJECTSTORAGE_VALIDATION_009` 拒收，`MetadataTooLarge` 映射为 `OBJECTSTORAGE_VALIDATION_008`，读回原样写进头的 UTF-8 字节严格按 UTF-8 解出，「Amazon S3 已知缺口」改为规则（ADR-0343）。
- MINOR：RFC-0012「契约」写明存储收不下的元数据（`OBJECTSTORAGE_VALIDATION_008`）与会改写的元数据值（`OBJECTSTORAGE_VALIDATION_009`），`conventions/error-codes.md` 登记这两个码（ADR-0343）。
- MINOR：RFC-0023「内核的遥测」第 3 条写明 Span 与指标的结果以调用方拿到的为准，XGI 入口在管道之后写不出响应计入失败；RFC-0011 规则 10「编码」同步（ADR-0341）。
- MINOR：`plugin/invocation.md` §3 写明 `Error` 的文案编不成 UTF-8 的部分按最大子部分换成 U+FFFD 写出；RFC-0001「写出与转交」的范围说明补上这一类（ADR-0339）。
- MINOR：`plugin/wasm.md` §5 写明启动阶段的失败按 `lifecycle.md` §6 退避重启实例，发现阶段的失败不重试（ADR-0337）。
- PATCH：`conventions/error-codes.md` 的 `WORKFLOW_TIMEOUT_001` 说明不限于实例锁（ADR-0336）。
- MAJOR（`v1.0.0` 之前允许）：RFC-0013 写明代码登记的作业不合法即失败，登记时判定得出的（孤立的代理项、触发器名重复）由 `AddJob` 抛出参数异常，日历未登记在调度器启动时以 `SCHEDULING_VALIDATION_001` 失败，不再每个周期重试（ADR-0335）。
- MAJOR（`v1.0.0` 之前允许）：`plugin/invocation.md` §2 写明宿主写 `baggage` 时已登记键的值有孤立的代理项即这一次不交给插件（`PLUGINS_UNEXPECTED_001` + `plugins.process.failed`）；RFC-0021 的发起人与 `Workflow.Database` 的 `HolderId`、RFC-0023 的服务名、RFC-0015 的显式动作（另拒控制字符）拒收孤立的代理项，RFC-0001 的表、`baggage-keys.md` 与 `error-codes.md` 同步（ADR-0334）。
- MINOR：RFC-0012「S3 Provider」写明自定义元数据的值照 RFC 2047 编码写入、解码读回（只认 UTF-8、B 与 Q，解不了即 `OBJECTSTORAGE_UNAVAILABLE_001`），批量删除在 SDK 抛 `DeleteObjectsException` 时照样逐项报告，写坏的 XML 与放弃分片上传、建桶的解析失败按不合规的应答处理，整读的内容对不上 `ETag` 只在读到末尾时报告、没读到末尾就释放不抛出（ADR-0333）。
- MINOR：RFC-0012「范围读取、分片上传与预签名」写明列出分片交出不比这一页起点大的编号即 `OBJECTSTORAGE_UNAVAILABLE_001`，重复的先按重复报告（ADR-0333）。
- PATCH：RFC-0012「一致性」的「向量不收的」补上元数据值的编解码；`conventions/error-codes.md` 的 `OBJECTSTORAGE_UNAVAILABLE_001` 补上这几处（ADR-0333）。
- MAJOR（`v1.0.0` 之前允许）：`protocol/cloudevents.md` 的 binary 头值照 HTTP 绑定 1.0.2 §3.1.3.2 处理：出站编码空格与双引号，入站先解开 quoted-string 再做一轮百分号解码，坏的 quoted-string 即 `header_invalid`。RFC-0009 与 `cloudevents.md` 写明 `subject` 出现时不能是空串，binary 的空 `ce-subject` / `ce-time` 头不合法，插件协议的空串仍表示没有。`cloudevents-envelopes.json` 新增「subject 为空」，`rules.DecodeCloudEvent` 同步（ADR-0332）。
- MINOR：RFC-0009「框架事件的数据模式」写明可从数组配置节 `XiHan:Messaging:DataSchemas` 登记，规则与冲突照代码登记（ADR-0332）。
- MAJOR（`v1.0.0` 之前允许）：`protocol/mcp.md` 写明两种传输的每条消息先过 RFC-0001「JSON 文本」的共同检查，没过即 -32700 / `PROTOCOLS_VALIDATION_001` / HTTP 400；stdio 一行不超过 `XiHan:Protocols:Mcp:MaxStdioLineBytes`（缺省 4 MiB），超过的一行读到行尾丢弃并答复同一个解析错误；RFC-0001「JSON 文本」加上 MCP 的消息（ADR-0331）。
- MAJOR（`v1.0.0` 之前允许）：RFC-0008「资源名」写明 ID 段不含控制字符（U+0000–U+001F 与 U+007F–U+009F），向量 `security/resource-names.json` 补用例，`rules.IsResourceName` 同步（ADR-0330）。
- MINOR：RFC-0011「校验」第 1 步与 RFC-0001「写出与转交」写明为 Schema 校验编码的类型化请求，浮点是 NaN 或无穷、超过深度上限与原始调用同为 `KERNEL_VALIDATION_001`，64 层、最里层有值的编得出（ADR-0329）。
- MINOR：`plugin/invocation.md` §5 写明 SDK 释放回调客户端之后的回调不发请求、不重新连接，结果是 `plugins.host.unavailable`，排在本地核对与载荷、`data` 的编码之后，编不成的仍报编码错误（ADR-0328）。
- MINOR：`plugin/invocation.md` §7 写明套件与运行器核对插件一侧的两条：`unsubscribed` 逐条投递 `envelope-times.json` 的 `invalid` 与 `sdk-envelope-times.json` 的 `unreadable`、都须 `InvalidArgument`；新增运行器用例 `event-envelope` 与选项 `--envelopes`（`Options.EnvelopeOperation`），经被测插件声明的回显信封的操作核对 `data_schema` 原样交给作者，没有指明时跳过（ADR-0327）。
- MAJOR（`v1.0.0` 之前允许）：RFC-0021「目录」写明改写已有定义的操作（`UpdateAsync`、`PublishAsync`、`DisableAsync`、`ArchiveAsync`、`DeleteAsync`）按定义 ID 取锁、持有到作用域结束，拿不到的那一项以取锁的错误失败；「锁」的锁键加上目录；`Workflow.Database` 的查询列回填改写定义行也在这把锁内，不再要求没有人编辑定义时运行（以前定义的写入不加锁）；「一致性」的引擎套件加一条用例（ADR-0326）。
- MINOR：`protocol/commandline.md` 写明，没有发起调用就返回的失败（用法错误、`HOSTING_NOTFOUND_001`、`mcp` 的会话选项）的 `detail` 也按 `--locale` 翻译（ADR-0325）。
- MINOR：`plugin/handshake.md` §4 写明，宿主校验回调的会话令牌按常数时间比较（散列查找后比较原令牌），RFC-0017 状态行同步（ADR-0325）。
- MINOR：RFC-0006「幂等」第 2 条写明，响应编不出时用编不出的错误替换标记并作为本次调用的结果，重试回放同一个错误、不再执行（ADR-0324）。
- MAJOR（`v1.0.0` 之前允许）：`protocol/cloudevents.md` 的 binary 入站 `ce-*` 头值按 CloudEvents 的百分号解码严格读（`%` 后不是两位十六进制、字节不是合法 UTF-8、值里有孤立代理项即信封不合法，消息键 `protocols.cloudevents.header_invalid`），空的 `ce-dataschema` 头不合法，声明为 JSON 的数据照 structured 读同一个事件核对；出站 binary 照结构化 JSON 的写出核对数据；RFC-0009「信封」的写出补数据里不合法的 UTF-8，「各传输上的 dataschema」写明与插件协议空串的区别（ADR-0323）。
- MINOR：RFC-0009 新增「框架事件的数据模式」，应用按 CloudEvents `type` 登记 `dataschema`，领域事件、调度（RFC-0013）与工作流（RFC-0021）发布的信封带上它；取值照「信封」并另拒孤立代理项，同值只记一次，异值与超过 10000 个 `type` 是装配错误（ADR-0323）。
- MAJOR（`v1.0.0` 之前允许）：RFC-0012「标识」规定自定义元数据的值不能含孤立的代理项；`blob-metadata.json` 补孤立与成对的代理项，孤立的以 `utf16` 按名写出码元，Go 新增 `BlobMetadataCase.UTF16` 与 `Values()`，`rules.IsBlobMetadata` 拒收不是合法 UTF-8 的值（ADR-0322）。
- MAJOR（`v1.0.0` 之前允许）：RFC-0012「范围读取、分片上传与预签名」规定列出分片里同一编号出现两次即 `OBJECTSTORAGE_UNAVAILABLE_001`，替代「累计超过 10000 片」（ADR-0322）。
- MINOR：RFC-0012「S3 Provider」写明读取与 `Head` 缺 `Content-Length`、列举的对象缺 `<Size>`、任一步 SDK 解析不了的应答都返回 `OBJECTSTORAGE_UNAVAILABLE_001`，整读内容对不上 `ETag` 时内容流抛出携带该码的异常，整读 `ETag` 不是十六进制的识别不靠调用栈；「S3 的条件写入探测」写明上传分片缺 `ETag` 时不发完成、尽力放弃、不另退避（ADR-0322）。
- PATCH：RFC-0012「契约」写明写入结果要服务端时刻就再 `Head`；`conventions/error-codes.md` 的 `OBJECTSTORAGE_UNAVAILABLE_001` 补这几处（ADR-0322）。
- MAJOR（`v1.0.0` 之前允许）：RFC-0001 新增「孤立的代理项」与原语 `UnicodeText`；Baggage 的值、资源名的 ID 段、审计细节的键、工作流的关联 ID、知识库的文档 ID、作业与触发器的说明与数据、下发的绑定的主值与属性值、Redis / 消息 / Nacos 的前缀后缀与名字都不能含孤立的代理项（RFC-0006、0008、0009、0013、0014、0015、0021、0022，`conventions/baggage-keys.md`，`plugin/lifecycle.md` §2）；`baggage-keys.json` 补 `acceptableUtf16`、`unacceptableUtf16`，新增 `security/resource-names.json`，Go 新增 `rules.IsResourceName`，`IsBaggageValueAcceptable` 拒收不是合法 UTF-8 的值（ADR-0321）。
- MINOR：RFC-0001「写出与转交」写明 Result 与 Error 的线上编码、插件协议的 `Error.details` 与为 Schema 校验编出的类型化请求严格编码：线上编码写不出即写出的一方报错、整段文本过共同检查；细节写不出即不带细节；请求编不成即 `KERNEL_VALIDATION_001`（`reason` 为 `$`）。末段改写成范围说明，诊断输出、类型化存储、写给外部服务的文本与读进来的第三方或应用文本照缺省。RFC-0011「校验」第 1 步（只在有 Schema 时编码）与 `plugin/invocation.md` §3 同步（ADR-0320）。
- MINOR：`protocol/mcp.md` 修订 stdio 按字节分行（LF、CR、CR LF）再严格解码，非法的 UTF-8 答复解析错误、接着读下一行；RFC-0001「写出与转交」里这一项挪到「以字节收到」一条（ADR-0320）。
- MINOR：RFC-0011 规则 2「载荷的文本」与规则 10「编码」写明类型化响应写出的整段文本要过 RFC-0001「JSON 文本」的共同检查，嵌套超过 64 层（从响应的根算起）或任何一层有重复成员即写不出，为 `KERNEL_UNEXPECTED_001` + `kernel.invocation.unhandled_exception`，不带 `inner`，宿主与 SDK 相同；Python 的 `str` 里任何代理项码点都写不出，成对的两个也一样。RFC-0001「写出与转交」与 `plugin/invocation.md` §1「插件一侧写出应答」同步（ADR-0319）。
- MINOR：`plugin/invocation.md` §1 与 RFC-0001「写出与转交」写明插件交回的空成功载荷表示没有响应体、不按 JSON 文本核对，只有空白的照样核对；RFC-0006「幂等」第 2、4 条写明记下没有响应体、回放时按描述解码空载荷（ADR-0318）。
- PATCH：`protocol/commandline.md` 写明字段选项的用法错误用消息键 `hosting.commandline.invoke_field_invalid`，错误码与退出码不变（ADR-0318）。
- PATCH：`plugin/invocation.md` §1 更正 ADR-0315 时关于 TypeScript 应答编码的注记（ADR-0318）。
- MINOR：RFC-0011 规则 2「载荷的文本」与规则 10「编码」写明类型化响应写不成合法的 JSON 文本即写不出，为 `KERNEL_UNEXPECTED_001` + `kernel.invocation.unhandled_exception`，不带 `inner`，宿主与 SDK 相同；写不成指孤立的代理项，或以字节存放字符串的语言里不是合法的 UTF-8。RFC-0001「写出与转交」新增这一条，末句改为逐项列出仍不在规则里的写出；`plugin/invocation.md` §1「插件一侧写出应答」同步（ADR-0318）。
- MINOR：`protocol/cloudevents.md`「出站」与 RFC-0009「信封」的写出写明 binary 模式写头之前核对属性里的孤立代理项，为 `MESSAGING_VALIDATION_002`，消息带属性名，请求不发出（ADR-0318）。
- PATCH：`conventions/error-codes.md` 的 `OBJECTSTORAGE_UNAVAILABLE_001` 补「整读的 `ETag` 不是十六进制」，`OBJECTSTORAGE_UNAVAILABLE_004` 补「累计 10 次缺上传标识后不再探测、修好后重启才恢复」（ADR-0317）。
- MAJOR（`v1.0.0` 之前允许）：RFC-0012「S3 的条件写入探测」写明发起分片上传的应答缺上传标识时，按连续次数从 `HealthProbeIntervalSeconds` 起加倍、最长 1 小时，其间写入不就地探测，累计 10 次后不再探测（尚未确认、缺省实例健康项为 Failed、重启才再探测），探测桶要配放弃未完成分片上传的生命周期规则；以前与连不上同一节奏、不设上限（ADR-0317）。
- MINOR：RFC-0012「S3 Provider」写明整读的应答里 `ETag` 不是十六进制（AWS SDK for .NET 4.0 当 MD5 解码不了）时返回 `OBJECTSTORAGE_UNAVAILABLE_001`、不重发；范围读取、`Head`、列举与写入不核对（ADR-0317）。
- MAJOR（`v1.0.0` 之前允许）：RFC-0006 与 `provider/caching-distributed.md` §2：缓存键与前缀不能含孤立的代理项，代数缓存区散列按 WTF-8 取字节，适配器严格编码键；`cache-keys.json` 同补，Go 新增 `conformance.CodeUnits` 与用例的 `Input()`（ADR-0316）。
- MAJOR（`v1.0.0` 之前允许）：RFC-0012「标识」：对象键、查询前缀、保存的文件名与上传标识不能含孤立的代理项，宿主代签的规范串严格编码成 UTF-8；`blob-keys.json`、`download-file-names.json` 补孤立与成对的代理项，孤立的以 `utf16` 写出码元，Go 规则拒收不是合法 UTF-8 的文本（ADR-0316）。
- PATCH：技能文件（conformance、spec-authoring）的向量约定同 `AGENTS.md` 写明插件一侧的例外（ADR-0310）。
- MINOR：`plugin/invocation.md` §1 写明宿主核对插件交回的应答载荷（没过为 `PLUGINS_UNEXPECTED_001` + `plugins.process.failed`，不按崩溃处理、计入熔断、空载荷照旧、幂等回放同一检查），SDK 以字符串交回的应答编不成为 `KERNEL_UNEXPECTED_001`；§5 写明 `Host.Publish` 字符串 `data` 编不成的那一项本地 `MESSAGING_VALIDATION_002`、其余照发；`plugin/lifecycle.md` §2 写明配置节有孤立代理项即配置失败；`plugin-messages.json` 加两条宿主一侧的 `reason`（ADR-0315）。
- MINOR：RFC-0001「写出与转交」扩到 SDK 以字符串交回的应答载荷与发布的 `data`、宿主转交的插件应答载荷，以及写进 JSON 的命令行字段选项、插件配置节与信封属性（有孤立代理项即按那一处不合法的输入处理），末句只排除上面列出之外的写出器；RFC-0009「信封」的写出与 `protocol/commandline.md` 同步（ADR-0315）。
- MINOR：RFC-0012「范围读取、分片上传与预签名」写明宿主代收的上传端点照 RFC 9110 §5.5 先去掉 `Content-Type` 首尾的空格与制表符，再比较、核对与取用，去掉之后为空即当作没给（ADR-0314）。
- PATCH：`conventions/error-codes.md` 的 `OBJECTSTORAGE_UNAVAILABLE_001` 说明补「服务的应答不合规同此」（ADR-0313）。
- MINOR：RFC-0012「S3 Provider」写明批量删除的错误项认不出键时这一批要删的项各以 `OBJECTSTORAGE_UNAVAILABLE_001` 失败，列举截断却无可用续页标记、对象缺 `ETag` 或修改时间时整页失败，读取、`Head` 与写入的应答缺 `ETag` 或修改时间即失败（`PutObject` 本来没有修改时间、取本机时钟）；「S3 的条件写入探测」写明发起缺上传标识同其余服务端错误；「范围读取、分片上传与预签名」写明列出分片的分页不前进或超过 10000 片即失败；「契约」写明写入结果的修改时间不要求与读出的相同（ADR-0313）。
- PATCH：`AGENTS.md` 的向量约定写明例外：插件一侧（`plugin` 档）没有 .NET 实现的向量，期望值由 Go 一致性模块的规则函数算出，并用 .NET 能用的部分与各语言标准库交叉核对，在 `$comment` 注明（ADR-0310）。
- MINOR：`plugin/invocation.md` §5 写明 SDK 以字符串给出的 `Host.Invoke` 载荷发出前严格编码，编码不成即本地 `KERNEL_VALIDATION_001` + `kernel.operation.invalid_payload`（`reason` 为 `$`），排在权限、租户、截止时间之后（ADR-0312）。
- MINOR：RFC-0001「JSON 文本」新增「写出与转交」，字符串与 UTF-8 之间严格转换、不换成 U+FFFD；`plugin/wasm.md` §2 写明宿主严格解码客体消息，`protocol/commandline.md` 写明 `--json` 严格编码，RFC-0016 写明 `xihan setup` 的非法 UTF-8 是不合法的 JSON（ADR-0312）。
- PATCH：RFC-0017 的 .NET 映射里绑定核对的入口由 `Kernel.Plugins.PluginBindingRules` 改名 `Kernel.Hosting.BindingRules`，规则不变（ADR-0311）。
- MAJOR（`v1.0.0` 之前允许）：RFC-0016「资源绑定与配置节」新增第 11 条，根目录下以 `.` 开头的子目录不是绑定，不读、不计入第 10 条的 128 个，解析全部与点名都如此，以前照样读成绑定；同条写明绑定目录里的子目录不是属性、符号链接按目标读、名字取目录项自己的（ADR-0311）。
- MINOR：插件协议 `Envelope.time` 的 SDK 一侧收进向量：新增 `plugin/sdk-envelope-times.json`（档 `plugin`），按纳秒、100 纳秒、微秒、毫秒四种精度给出写出的文本与读出的时刻，另补 18 条必须读不出的文本，越界年份不收；`plugin/envelope-times.json` 也进 `plugin` 档；Go 一致性模块新增 `SDKEnvelopeTimes`、`rules.TruncateEnvelopeTime`、`rules.FormatSDKEnvelopeTime`（ADR-0310）。
- MAJOR（`v1.0.0` 之前允许）：RFC-0021「长度与上限」的表里 `len` 读是字符串或数字的实参（以前只读数字），`isNullOrEmpty` 只读到能判定为止，非空的字符串记 1，空串、数字、布尔与容器不读（以前读数字的全文、不读字符串）；`expression-limits.json` 的 `budgets` 改 5 条、补 9 条（ADR-0309）。
- MINOR：RFC-0012「范围读取、分片上传与预签名」写明 S3 上传分片的应答没有可用的 `ETag`、列出分片的应答里分片缺可用的编号或 `ETag` 或长度为负时返回 `OBJECTSTORAGE_UNAVAILABLE_001`，上传不重发、列出不跳过（ADR-0308）。
- PATCH：RFC-0012「S3 Provider」照 RustFS 1.0.6 实测写明 SigV4 签名按合并空白之后的值计算：`;` 两侧空格写法不同的验签失败，只差在连续空格的验签通过而被存成改写后的值；`OBJECTSTORAGE_VALIDATION_007` 的判定不变（ADR-0308）。
- MAJOR（`v1.0.0` 之前允许）：RFC-0012「标识」的内容类型不能以空格结尾（RFC 9110 §5.5 的字段值不含首尾空白），文法改为 `^<token>/<token>( *;([\x20-\x7E]*[\x21-\x7E])?)?$`，修订 ADR-0295；`blob-content-types.json` 有 4 条挪到 invalid，valid 补 3 条、invalid 补 6 条；Go 规则 `IsBlobContentType` 同步（ADR-0308）。
- MAJOR（`v1.0.0` 之前允许）：插件协议 `Envelope.time` 的 SDK 一侧：宿主写来的文本按 RFC-0003 规则 8 读成各语言的时间类型（更细的小数截断、不进位），读不出（含时间类型表示不了）以 gRPC `InvalidArgument` 拒绝投递、排在找订阅之前；作者发布时给时间类型，SDK 换算成 UTC、以 `Z` 结尾、去掉小数末尾的 0 写出，年份越界照写、由宿主拒绝，越界的写法不作规定；以前写明 SDK 原样交出与原样写出文本。不加向量（ADR-0306）。
- MINOR：信封承载 CloudEvents 的可选属性 `dataschema`（非空字符串，与 `source` 一样不核对 URI 语法），RFC-0009 写明各传输上的映射，`protocol/cloudevents.md` 的 binary 读写 `ce-dataschema`，带 `dataschema` 的文档又读得出；`cloudevents-envelopes.json` 的 expected 加 `dataschema`，新增有、没有与不合法的用例（ADR-0305）。
- MINOR：插件协议 `Envelope` 新增 `data_schema`（字段 11，同一协议版本），`plugin/invocation.md` §4 写明空串为没有、原样传递与较早对端的兼容（ADR-0305）。
- MINOR：RFC-0021「默认实现与 Provider」写明 `Workflow.Database` 的查询列回填（ADR-0304）。
- MAJOR（`v1.0.0` 之前允许）：RFC-0021「长度与上限」的读取量里数字由 0 改成它的写法的长度（变量里的按原文、算出的按数字的文本），加法、比较、相等、数字函数与下标读数字，`len`、`isNullOrEmpty` 读数字；「值」写明表达式得出的数字写成 JSON 是数字的文本；`expression-limits.json` 新增 `numerals` 与 8 条用例，原有读到数字的用例重算；Go 新增 `WorkflowExpressionNumeral`（ADR-0303）。
- MINOR：RFC-0021 写明关键字的折叠与 `upper` / `lower` 的结果以实现所带的 Unicode 数据为准（依据 Case Pair Stability），向量只用 Unicode 9.0 及更早就已分配、映射没有变过的字符（ADR-0303）。
- MAJOR（`v1.0.0` 之前允许）：RFC-0021 的 `upper` / `lower` 由「U+0130 与 U+0131 实现自定」改成逐个码位的 Unicode 简单大小写映射，与关键字的折叠同一份；`expression-functions.json` 补 16 条用例；Go 规则包新增 `LowerWorkflowText`、`UpperWorkflowText`（ADR-0303）。
- MINOR：RFC-0012「范围读取、分片上传与预签名」写明发起分片上传的应答没有可用的上传标识时返回 `OBJECTSTORAGE_UNAVAILABLE_001`、不重发；「S3 Provider」的映射写明应答成功却缺必需内容同样是服务端错误（ADR-0302）。
- MAJOR（`v1.0.0` 之前允许）：RFC-0012「S3 Provider」写明服务端点与绑定 `objectstorage` 的主值不能带用户信息，凭据只走 `AccessKey`、`SecretKey`、`SessionToken` 与绑定的同名属性，带了是配置错误、只报键名；「一致性」写明 S3 配置的写法不收向量（ADR-0302）。
- MINOR：RFC-0001「JSON 文本」写明以字符串交来的文本先严格编码成 UTF-8，孤立代理项不合法（ADR-0301）。
- MAJOR（`v1.0.0` 之前允许）：`plugin/lifecycle.md` §2 与 RFC-0016 第 6 条：进程内插件的宿主与插件用应用指定的绑定根目录，以前写明取环境变量（ADR-0301）。
- MAJOR（`v1.0.0` 之前允许）：RFC-0016 新增第 10 条：根目录下最多 128 个绑定、一个绑定目录最多 128 个文件（以 `.` 开头的不计），先数后读，超限 `KERNEL_HOSTING_005`；插件宿主的 `reason` 为 `binding '<绑定名>' has more than 128 files`；`binding-properties.json` 的 `limits` 加 `maxBindingFiles`、`maxBindings`，`plugin-messages.json` 加一条，Go `rules` 加两个常量（ADR-0301）。
- MAJOR（`v1.0.0` 之前允许）：RFC-0016 第 8 条与 RFC-0002：装配特性时的绑定核对与插件宿主同一套规则，只给了类型的必需绑定算没给，可选绑定也核对类型；`KERNEL_HOSTING_001` 说明扩写，`lifecycle.md` §2 与清单 Schema 的说明同步（ADR-0301）。
- MAJOR（`v1.0.0` 之前允许）：RFC-0009 的 Redis Provider：被放弃的条目退回投递次数时，空闲时间设到 `ClaimIdleTimeSeconds`（原来更久的保留原值），别的实例下一次维护即可回收；以前写明 `IDLE` 照原样（ADR-0298）。
- MINOR：RFC-0009 的 Redis Provider 写明，停止信号一到，消费循环就不再发起新的 `XAUTOCLAIM` 与 `XREADGROUP`，没读走的条目留在流里（ADR-0298）。
- MAJOR（`v1.0.0` 之前允许）：RFC-0009「信封」的扩展属性名排除保留名（CloudEvents 1.0 的规范属性名与结构化 JSON 格式的成员名），构造信封时就拒绝；`protocol/cloudevents.md` 的 `ce-data` 头不合法。`envelope-extensions.json` 新增 `names.reserved`；Go 规则 `IsEnvelopeExtensionName` 排除保留名（ADR-0298）。
- MAJOR（`v1.0.0` 之前允许）：RFC-0013 新增「计划的文本形式」，写明分隔、四种写法、间隔与次数的写法、时刻按规则 8 读、选项次序与不能重复、时区名是 IANA 名且本机查不到即不合法。新增向量 `scheduling/schedule-texts.json`，进 `scheduling` 档。Go 规则包新增 `ParseJobSchedule` 等（ADR-0297）。
- MAJOR（`v1.0.0` 之前允许）：RFC-0013 的 cron 步长不超过这一段能写的最大值，超过不合法；以前是 1 到 2147483647。`cron-expressions.json` 里原先合法的 4 条大步长挪到 `invalid`，补各段上限两侧的用例；Go `ParseCron` 跟着改（ADR-0297）。
- MINOR：RFC-0021「活动」写明 `Delay.Until`、`UserTask.DueAt` 与按时间读的值按「表达式」的「时间」文法读、换算成 UTC（ADR-0296）。
- MAJOR（`v1.0.0` 之前允许）：RFC-0021「关键字」的折叠由「不变文化的小写」改成逐个码位的 Unicode 简单小写映射，新增「关键字的小写」；`keyword-matching.json` 补 10 条规范化、5 条匹配用例（ADR-0296）。
- MAJOR（`v1.0.0` 之前允许）：RFC-0021「长度与上限」由「没有另设求值步数的上限」改成工作量的计数规则与上限 16777216，新增消息键 `workflow.expression.budget_exceeded`；`expression-limits.json` 新增 `maxWork`、`stepWork`、`arrays` 与 33 条 `budgets`；一致性模块新增 `WorkflowExpressionArray`、`WorkflowExpressionBudget`、`MaxWorkflowExpressionWork`、`WorkflowExpressionStepWork`，消息键名单 26 个（ADR-0296）。
- MINOR：RFC-0021「内置函数」新增 `format(x, n)`；`expression-functions.json` 补 39 条成功、15 条失败的用例；`rules` 的内置函数名单加上 `format`（ADR-0296）。
- MINOR：RFC-0012「契约」写明内容类型原样存取，存储客户端写不出原值的以新登记的 `OBJECTSTORAGE_VALIDATION_007` 失败；「S3 Provider」写明 .NET 经 AWS SDK 的两类改写与读取一侧的已知缺口；「一致性」补内容类型用例（ADR-0295）。
- MAJOR（`v1.0.0` 之前允许）：RFC-0012「标识」的内容类型照 RFC 9110 §5.6.6 收空参数（ADR-0295，修订 ADR-0282）。`;` 之后可以为空，OWS 仍只收空格，参数不解析引号，文法 `^<token>/<token>( *;[\x20-\x7E]*)?$`；`blob-content-types.json` 有 9 条挪到 valid，valid 与 invalid 另补 5 条。
- MINOR：`packaging/app-manifest.md` 的 Kustomize 绑定 Secret 样板为 `blob` 列出 `sessionToken`（ADR-0294）。
- MAJOR（`v1.0.0` 之前允许）：RFC-0012「S3 Provider」与「命名存储实例」（ADR-0294）。命名实例在设置里配代理要运营方打开 `XiHan:ObjectStorage:S3:NamedInstancesAllowProxy`（缺省 `false`），没打开即 `OBJECTSTORAGE_VALIDATION_003`；缺省实例只给一项密钥是配置错误，在绑定覆盖之后核对（以前走默认凭据链）；配置错误的消息带出的原值只限数值与布尔值，服务端点不合法时只报键名。
- MAJOR（`v1.0.0` 之前允许）：插件协议：`Envelope.time` 与 RFC-0009 信封同一条文法，插件写来的不合文法即那一项 `MESSAGING_VALIDATION_002` + `messaging.envelope.invalid_time` 不发布；新增向量 `plugin/envelope-times.json`（档 `host`）（ADR-0293）。
- MAJOR（`v1.0.0` 之前允许）：绑定：目录来源的文件有大小上限（一个文件 524288 字节、一个绑定合计 1048576 字节，超限启动失败 `KERNEL_HOSTING_005`），下发给插件之前按清单核对必需与来源的类型、整个 `ConfigureRequest` 按 protobuf 编码不超过 2097152 字节，进程内宿主加载前做同样的必需与类型核对；`plugin-messages.json` 加五条 `reason`，`binding-properties.json` 改一条、加十二条用例（ADR-0292）。
- PATCH：RFC-0001「JSON 文本」的 .NET 映射里检查的入口由 `JsonText.Check` 改名 `JsonText.FindProblem`，写明返回 `Maybe`、问题是 `JsonTextProblem { Kind, Path }` 与五个种类（ADR-0291）；规则与向量不变。
- PATCH：RFC-0012「S3 Provider」的 `MaxAttempts` 写明不计 SDK 判定连接池里的连接已被对端关闭后重发的请求（ADR-0281）；规则不变。
- MAJOR（`v1.0.0` 之前允许）：RFC-0021「表达式」：数字的文本只取决于数值（不带结尾的零）；`now()` 与 `date()` 的结果是与截止时间同一写法的字符串，时间文本只认文法；数组与对象的文本是成员按名字排序的紧凑 JSON；二元运算符与函数先求值全部操作数再核对；结果放不下是新消息键 `workflow.expression.number_out_of_range`；模板渲染出的文本不超过 4194304；错误里带出的文本一律最多 200 个码元；成员名一律按序数比较（ADR-0287）。
- MINOR：RFC-0021「表达式」逐条写明词法、文法、每个运算符与内置函数的语义、数字文本与数字的范围（96 位整数、0 到 28 位小数、一半取偶）、模板的渲染、上限（长度按 UTF-16 码元计）与错误；`workflow` 档新增向量 `expression-syntax.json`、`expression-operators.json`、`expression-functions.json`、`expression-templates.json`、`expression-limits.json`，期望值由 .NET 算出；一致性模块新增对应的类型化入口与 `rules` 里的上限、名单、`WorkflowExpressionLength`、`EchoWorkflowExpression`、`IsWorkflowNumberText`、`IsWorkflowTimeText`（ADR-0287）。
- MINOR：RFC-0023「平台读取路径」逐条写明 Linux 与 Windows 各项的取法（`/proc/stat` 的空闲含 `iowait`、总计取前八列，`/proc/meminfo` 乘以 1024、缓存是 `Buffers` + `Cached`，`/proc/uptime` 按十进制小数读，挂载表、处理器、显卡与 `pci.ids`），`host-usage.json` 新增 `linux` 一节，规则包新增 `hostlinux.go`（ADR-0286）。
- MINOR：RFC-0010 写明取文案先按区域、再按目录，`catalog-resolution.json` 补三条能区分两种读法的用例（ADR-0286）。
- MAJOR（`v1.0.0` 之前允许）：RFC-0013 的 cron 只按空格与制表符分段、别的空白出现即不合法，搜索上限改按下一次的墙上时间判定（相差不超过 1830 天）；同时写明名字的大小写、单个值带步长、步长与年份的范围、`L-n` 的上限（MINOR），`cron-expressions.json` 补 110 条用例（ADR-0286）。
- MAJOR（`v1.0.0` 之前允许）：RFC-0014 的 Nacos 文档展平后重复的键（含只差大小写的）与空的键不合法；同时逐条写明 Json 与 Properties 两种格式的读法（MINOR），`remote-documents.json` 补 54 条用例（ADR-0286）。
- MINOR：RFC-0022 写明提示词模板的渲染规则与缺少参数时的错误、工具名的文法与超长时去掉前缀结尾的 `_`、固定窗口分块按码位计并去掉每块首尾的空白，`tool-names.json`、`knowledge-chunks.json`、`prompt-templates.json` 补用例并新增成员（ADR-0286）。
- PATCH：RFC-0008「授权」里授权要求的写法由 `AuthorizationRequirement(policy, resource?)` 改成 `AuthorizationRequirement { Policy, Resource? }`（ADR-0288：.NET 的 `SecurityContext`、`TenantContext`、`PermissionGrant`、`AuthorizationRequirement` 改成初始化器形状）；规则不变。
- MAJOR（`v1.0.0` 之前允许）：RFC-0009「投递」第 3 条（ADR-0284）：被放弃的投递再到达时的尝试号不得因为这次放弃而超过上限，靠代理一侧的计数得出尝试号的代理在放弃时把这一次退掉，来不及退的照旧计入；Redis 由「回收让投递次数加一」改为「仍是原来的尝试号」，停止时读到或认领到却没派发的条目同样退回。「一致性」的套件加「最后一次尝试上被停止打断」的用例。只影响 .NET 的消息代理，线上与各 SDK 不变。
- MAJOR（`v1.0.0` 之前允许）：RFC-0009「信封」的读取收紧（ADR-0283）：文档先过 RFC-0001「JSON 文本」的共同检查，任何一层重复的成员不合法（含 `data` 内部）；`time` 与截止时间的文本同一条文法（RFC-0003 规则 8 的读法），读出 UTC 时刻，不合文法即信封不合法；`data` 与 `data_base64` 互斥；文档带 `data_base64` 而不写 `datacontenttype` 时内容类型是 `application/octet-stream`；扩展属性的值是字符串、数字或布尔（数字与布尔保留 JSON 原文，`null` 视为没有，对象与数组不合法）；写出的文档必须读得回来。以前这些不作规定或只写「读不成时刻」，.NET 用通用的日期解析（没有偏移的按本机时区读）、重复成员取最后一个。`protocol/cloudevents.md` 的 `ce-time` 用同一条文法。`messaging/cloudevents-envelopes.json` 新增 39 条；`rules.DecodeCloudEvent` 先过 `CheckJSONText`、`time` 用 `ParseDeadline`。只有 .NET 认领 `messaging` 档（六个 SDK 都不读结构化信封）。
- MINOR：RFC-0009「发件箱」写明退避对任何尝试次数、任何一对间隔与上限都饱和在 `MaxRetryDelay`，不截断指数（ADR-0283）；以前 .NET 把指数截在 30。`messaging/outbox-backoff.json` 新增 10 条（上限是间隔的 2 的 30 次方倍以上）。
- PATCH：RFC-0001 的「JSON 文本」适用范围加上消息信封，.NET 映射补 `TimestampText` 与内核的 `JsonText.Check`；RFC-0003 规则 8 写明它同时是消息信封 `time` 的文法（ADR-0283）。
- MAJOR（`v1.0.0` 之前允许）：RFC-0012「标识」与预签名（ADR-0282）。内容类型的每个 `;` 两侧可以有空格、之后必须有参数（不含 `;` 的可打印 ASCII 与空格，以非空格字符开头，不解析引号），`text/plain;`、结尾多出的 `;` 与连续的 `;` 不再合法；以前 `;` 之后可以为空。同时写明（MINOR）：对象键与查询前缀按 UTF-8 编码后不超过 1024 字节、保存的文件名不超过 255 字节且不全是空白，以前只写「个字符」；查询前缀的文法。`objectstorage/blob-keys.json` 的 `maxLength` 改名 `maxBytes`、每条标出 `utf8Bytes` 与 `utf16Units`、新增 `prefixes`，新增 `objectstorage/download-file-names.json`，`blob-content-types.json` 补参数的各种写法；Go 规则包新增 `IsBlobKeyPrefix`、`IsBlobDownloadFileName`，`MaxBlobKeyLength` 改名 `MaxBlobKeyBytes`。只有 .NET 认领 `objectstorage` 档。
- MINOR：RFC-0012「S3 Provider」新增「客户端的设置」（ADR-0281）：`SessionToken`、`RequestTimeoutSeconds`（不超过 86400）、`MaxAttempts`（1 到 10，含首次）与 `ProxyHost` / `ProxyPort` / `ProxyUserName` / `ProxyPassword`，配置节与命名实例的设置里都有，都不写时与以前相同，成组的设置只给一部分是配置错误；命名实例配了代理时过出站地址策略的是代理的地址。RFC-0016 的 `blob` 绑定属性补 `sessionToken`，RFC-0014「选项里的凭据」把 `ProxyUserName` 列入登录用户名。只影响 .NET 的 S3 Provider，线上与各 SDK 不变。
- MINOR：`plugin/plugin.proto` 的 `Binding` 新增 `map<string, string> properties = 4`，下发给隔离运行的插件的绑定带上属性（`plugin/lifecycle.md` §2 与 §7.2、RFC-0016「资源绑定与配置节」第 7 条、RFC-0017，ADR-0285）：属性与宿主进程里的特性读到的相同、原样下发，属性名区分大小写；只给了属性、没有主值的绑定照常下发、`value` 为空，主值与属性都没有的不下发。下发时属性名是 1 到 253 个 ASCII 字母、数字、`.`、`_`、`-` 且不以 `.` 开头，一个绑定最多 64 个属性、属性名与属性值合计不超过 262144 个 UTF-8 字节，不合即配置这一步失败（`PLUGINS_UNEXPECTED_001` + `plugins.process.failed`，三条固定 `reason`），不少发、不截断。权限仍只凭 `binding:<绑定名>`，属性值不进日志。协议版本不变：较早的插件忽略新字段、较早的宿主不发。本节 ADR-0268 那条写的「属性不下发，没有主值的绑定不下发」随之改写（没有随任何标签发布过）。新增向量 `plugin/binding-properties.json`（档 `plugin` 与 `host`，期望值由 .NET 算出），`plugin-messages.json` 的固定 `reason` 补三条；规则包新增 `rules.IsBindingPropertyName`、`rules.BindingPropertyViolation`、`rules.DeliverBindings`。认领 `plugin` 档的六个 SDK 要重新生成协议代码、给公开的绑定类型加属性成员并回放新向量的 `reading`。
- MINOR：`protocol/grpc.md`、`protocol/commandline.md`「操作映射」：稳定性是 `Deprecated` 的操作，`.proto` 里的 `rpc` 带 `option deprecated = true;`（实现另外发布方法描述时同样带上）；命令行照常调用、stdout 与退出码不变，进管道之前在 stderr 按调用方区域写一行提示，`operations` 的稳定性一列是 `Deprecated`，带 `--help` 指向弃用的操作时帮助之后写同一句（ADR-0280）。只增，调用语义不变，各 SDK 不用改。
- MINOR：`protocol/http.md`「上下文映射」、`protocol/grpc.md`、`plugin/invocation.md` §2：调用方给的截止时间不为空而读不出时，宿主应当记一条不含原值的告警并限频（固定窗口最多一条、下一条带被压掉的条数、状态大小固定），值为空不记，调用的结果不变（ADR-0279）。以前不作规定；各 SDK 不用改。
- PATCH：RFC-0001 的 .NET 映射补上两个原语类型（ADR-0278）：`DeadlineText`（`TryParse` / `Format`，截止时间文本的解析与写出，HTTP 载体与插件协议共用）与 `Manifests.ActivationEvent`（`IsValid`，激活事件的文法）；RFC-0003 规则 8 写明 .NET 的两处载体由 `DeadlineText` 读写，状态行的参考实现补上 `TraceParent` 与 `DeadlineText`。规则不变，各 SDK 不用改。
- MINOR：`protocol/http.md`「OpenAPI」：稳定性是 `Deprecated` 的操作在操作对象上另带 OpenAPI 标准的 `deprecated: true`，其余级别不写这个字段；`x-xihan-stability` 照旧，弃用的操作两个字段都有（ADR-0273）。以前弃用只写在扩展字段里。只改文档的内容，路由与执行不变，其余协议不变。
- MAJOR（`v1.0.0` 之前允许）：RFC-0006「类型化缓存」：`GetOrCreateAsync` 在同一个缓存实例上对同一个键、同一种结果类型的并发未命中只回源一次（ADR-0271）；以前写的是未命中时各自执行工厂、不合并并发。先到的调用在自己的上下文里用自己的令牌执行工厂，其余调用等它的结局；等待的调用取消只结束自己的等待，领头的调用取消时工厂随它取消、由等待的调用里先到的一个接手；工厂失败时当时在等的调用收到同一个异常、不缓存；回源期间经本实例写入或删除这个键即脱钩，结果不写回；不跨实例合并。「两级缓存」随之修订：两级缓存自己合并，L1 未命中的并发调用只读一次 L2，对 L2 分开读写、不再调用它的 `GetOrCreate`，L2 存储的变更通知也让在途的回源脱钩。只影响 .NET 的缓存实现与自写的 `ICache`，存储契约、远程 Provider 的操作集与各 SDK 不变。
- MINOR：RFC-0006 跟上 .NET 把键长度改按 UTF-8 字节计（ADR-0274；规则本身已随 ADR-0276 写明）：「一致性」写上行为套件 `CacheStoreConformance` 新增的用例——含多字节字符、恰好 512 字节的键完整往返，两个只差最后一个字节的最长键是两个条目；「代数缓存区」里区名上限的 .NET 常量名改为 `GenerationCache<T>.MaxRegionBytes`（原名 `MaxRegionLength`）。规则不变，各 SDK 不用改。
- PATCH：RFC-0013 里 .NET 的调度器与存储的查询方法改名，补上动词（ADR-0270）：`IJobScheduler` 的 `RunsAsync` → `ListRunsAsync`、`StatusesAsync` → `FindStatusesAsync`，扩展方法 `StatusAsync` → `FindStatusAsync`（未登记的为无值，按 RFC-0001「查找的命名」用 `Find`）；`IJobStore` 的 `TriggersAsync`、`RunsAsync`、`RunningAsync`、`LastRunsAsync`、`CancelRequestedRunsAsync`、`NodesAsync` → `ListTriggersAsync`、`ListRunsAsync`、`ListRunningRunsAsync`、`ListLastRunsAsync`、`ListCancelRequestedRunsAsync`、`ListNodesAsync`；登记表里 `SCHEDULING_VALIDATION_002` 的措辞随之改。参数、返回、行为与错误码都不变，线上与各 SDK 不变。
- MAJOR（`v1.0.0` 之前允许）：内核的遥测与插件调用的 Span（ADR-0269）。RFC-0023 新增「内核的遥测」：源与仪表的名字 `XiHan.Framework`，Span `xihan.invoke`（Internal）与 `xihan.plugin.invoke`（Client），计数器 `xihan.invocations`（`{invocation}`）与直方图 `xihan.invocation.duration`（`ms`），标签 `xihan.outcome`、`xihan.operation`、`xihan.plugin.id`；操作调用的 Span 与两个指标带操作 ID（创建 Span 时给出），不是操作调用时不带这个标签、不以占位值顶替，没有监听器时不创建、不记录——这些以前没有写。`plugin/invocation.md` §6 修订 `xihan.plugin.invoke`：种类 Client，父级按 RFC-0003 规则 7 取，`HandleEvent` 不带 `xihan.operation`（以前写的是三种调用都带两个标签），失败时状态为 Error，覆盖等插件可用与调用本身，`trace_parent` 以它为父级。只影响宿主一侧的遥测：按结果取单条指标序列的查询要先聚合，有监听器时写给插件的 `trace_parent` 的 parent-id 换成这条 Span 的；`plugin.proto` 不变，各 SDK 不用改。
- MINOR：下发给隔离运行的插件的绑定写明来源与解析时机（`plugin/lifecycle.md` §2、RFC-0016「资源绑定与配置节」第 6 条，ADR-0268）：宿主在每次组装 `Configure` 请求时按与内核相同的规则解析（`SERVICE_BINDING_ROOT` 目录与 `XiHan:Bindings:<名字>`，同名时配置节整体覆盖目录，根目录与应用用的是同一个），只读、只下发清单声明的绑定；`type` 取来源声明的、来源没有声明时取清单声明的，属性不下发，没有主值的绑定不下发；清单声明的绑定读失败按配置这一步失败处理（`PLUGINS_UNEXPECTED_001` + `plugins.process.failed`，`phase` 为 `configure`）。以前只写「只含清单声明的绑定」，.NET 只读配置节，只经 Service Binding 目录给出的绑定到不了插件。`plugin.proto` 与线上不变，各 SDK 不用改。
- MAJOR（`v1.0.0` 之前允许）：RFC-0009「投递」（ADR-0275）：派发被管道以 `KERNEL_HOSTING_004` 拒绝（判断时应用在服务状态、调用进管道时已经不在，处理器没有执行）不计入尝试上限，回到等待，应用再进入服务状态时以原尝试号重新派发，停止信号到来按放弃了结；以前计一次尝试，赶上最后一次尝试时竞争订阅进死信、广播订阅丢弃。同时写明无法解码的消息的了结是全部代理的规则（不派发、不重试、不等应用进入服务状态，竞争订阅原样进死信，广播订阅丢弃），Redis 没有 `envelope` 字段的条目按空文档解码；「一致性」要求 Provider 的测试提供读死信的入口 `ReadDeadLettersAsync`，套件据此核对用完尝试次数的投递带原信封进死信、停止打断的投递不进死信并在重新开始消费后重新投递。只影响 .NET 的消息代理与继承套件的测试类，线上与各 SDK 不变。
- MINOR：RFC-0009「发件箱」新增健康项与死信重投，登记四个错误码（ADR-0272）。健康项 `messaging.outbox.backlog` 按 `HealthProbeInterval`（默认 15 秒）在默认库与每个分片库上数未投递的行与死信行：未投递的条数超过 `HealthMaxPending`（默认 1000）或最老一条等过 `HealthMaxPendingAge`（默认 5 分钟）以 `MESSAGING_UNAVAILABLE_004` 降级，死信的条数超过 `HealthMaxDeadLettered`（默认 0）以 `MESSAGING_UNAVAILABLE_005` 降级，任何一个库读不出时以 `KERNEL_UNAVAILABLE_005` 降级、不报告不完整的数字。死信重投入口（.NET：`OutboxDeadLetters.RedriveManyAsync(ids)`）批量、逐项结果：死信行回到待投递且 `Attempts` 归零，哪个库里都没有的行是 `MESSAGING_NOTFOUND_001`，不在死信里的行是 `MESSAGING_CONFLICT_001`；原先「把 `DeadLetteredAt` 置空、`NextAttemptAt` 设为现在即重新投递」的手工办法改为指向这个入口。`OutboxConformance` 补重投用例。只影响 .NET 的发件箱，线上与各 SDK 不变；发件箱表里已有死信的部署升级后这个健康项降级。
- MINOR：`ai` 档有了向量（RFC-0022，ADR-0277；以前这个档一个向量都没有）。新增 `ai/ai-names.json`（Provider 名、提示词名与集合名的文法）、`ai/tool-names.json`（由操作 ID 推出工具名：`-` 与 `.` 换 `_`，超过 64 个字符时前 55 个字符加 `_` 加全名 SHA-256 的前 8 位十六进制；描述的消息键）、`ai/knowledge-chunks.json`（固定窗口分块：重叠裁到窗口减一、换行统一成 LF、空白块丢弃；记录 ID `<documentId>#<chunkIndex>`；带租户的调用的默认集合 `<Collection>.<租户 ID>`，超过 64 个字符即 `AI_VALIDATION_001`）、`ai/provider-defaults.json`（默认聊天与默认嵌入 Provider 名怎样由配置得出）、`ai/prompt-templates.json`（`{name}` 占位符与 `{{`、`}}` 转义）；规则包新增 `rules/ai.go`。都是正文已经写明的规则；正文没有写而 .NET 有自己做法的地方不收，列在 RFC-0022「一致性」。认领 `ai` 档的实现要回放这五个文件或登记缺口。
- MINOR：`observability` 档有了向量（RFC-0023，ADR-0277；以前这个档一个向量都没有，也没有行为套件）。新增 `observability/host-usage.json`：系统 CPU 使用率（1 − 空闲增量 / 总增量）、进程 CPU 使用率（处理器时间增量 /（经过时间 × 逻辑核心数））、网卡速率（累计字节增量 / 经过时间），计数变小、总增量为零或没有读到时为空，百分比限制在 0–100、不取整；内存与磁盘由总量算出的已用与使用率；采样间隔的缺省值与 (0, 3600] 秒的范围。规则包新增 `rules/observability.go`。都是正文已经写明的规则。RFC-0023 新增「一致性」一节，写明这个档其余的内容（各平台的读取路径、导出器的装配）读的是所在机器与运行中的后端，由各实现按平台写用例核对。认领 `observability` 档的实现要回放这个文件或登记缺口。
- MINOR：`workflow` 档有了向量（RFC-0021，ADR-0277；以前这个档一个向量都没有）。新增 `workflow/workflow-names.json`（定义名、节点与转移的 ID、活动类型三条文法）、`workflow/status-order.json`（定义 `Draft` → `Published` → `Disabled` → `Archived`、实例 `Running` → `Suspended` → `Completed` → `Canceled` → `Faulted` → `Terminated` 的次序）、`workflow/keyword-matching.json`（列表查询的关键字：去首尾空白、小写折叠、U+001F 换成空格，按字面包含、不跨字段）、`workflow/workflow-event-topics.json`（25 个事件主题与 `source`）；规则包新增 `rules/workflow.go`。都是正文已经写明的规则。表达式小语言没有收，RFC-0021「一致性」写明了原因。认领 `workflow` 档的实现要回放这四个文件或登记缺口。
- MINOR：`auditing` 档有了向量（RFC-0015，ADR-0277；以前这个档一个向量都没有）。新增 `auditing/exclusions.json`（排除列表的项是操作 ID 或以 `*` 结尾的操作 ID 前缀，合法与不合法的样例；操作是否命中，精确与前缀都按序数比较）、`auditing/event-selection.json`（`Protected` / `All` / `None` 三种选择规则，显式声明的动作优先且不受排除影响，没有动作就不记，结果取管道里写入的、否则抛出记 `KERNEL_UNEXPECTED_001`、取消记 `KERNEL_CANCELLED_001`、正常返回视为成功，`IncludeSuccesses` 为假只记失败；事件的主体与租户先取安全上下文，租户只在 Tenant 阶段没有裁定过时回退到 Baggage）；规则包新增 `rules/auditing.go`。都是正文已经写明的规则。认领 `auditing` 档的实现要回放这两个文件或登记缺口。
- MINOR：`persistence` 档有了向量（RFC-0005，ADR-0277；以前这个档一个向量都没有）。新增 `persistence/index-names.json`（索引名的推算：`IX_` / `UX_` 加表名加每列的缩写，缩写是属性名每个词的前两个字符，表名里字母、数字、`_` 以外的字符换成 `_`，超过 63 个字符是声明错误，显式名字的文法）、`persistence/snowflake-ids.json`（雪花标识的位布局：41 位毫秒数、10 位机器位、12 位序列，缺省 epoch `2026-01-01T00:00:00Z`，合成与还原，机器位租约的锁资源名）；规则包新增 `rules/persistence.go`。都是正文已经写明的规则。这个档其余的规范性内容要有数据库才能验证，仍由 `Persistence.Conformance` 的行为套件核对，RFC-0005「一致性」写明了这一点。认领 `persistence` 档的实现要回放这两个文件或登记缺口。
- MINOR：`configuration` 档有了向量（RFC-0014，ADR-0277；以前这个档一个向量都没有）。新增 `configuration/secret-names.json`（密钥名的文法：不含 `..`、`//`，不以 `/` 结尾，256 个字符的上限两侧）、`configuration/remote-documents.json`（远程配置文档展平成配置键值：JSON 的对象按 `:` 展平、数组按下标、`null` 保留为空值，properties 的 `.` 换成 `:`、`#` 与 `!` 起头的行是注释；Nacos 的内容版本是 UTF-8 的 MD5 小写十六进制；不合声明格式的文档是 `CONFIGURATION_VALIDATION_001`）；规则包新增 `rules/configuration.go`。都是正文已经写明的规则；正文没有写的写法不收，列在 RFC-0014「一致性」。认领 `configuration` 档的实现要回放这两个文件或登记缺口（没有 Nacos 客户端的实现登记 `remote-documents.json`）。
- MINOR：`localization` 档有了向量（RFC-0010，ADR-0277；以前这个档一个向量都没有，模板与消息键的向量在 `core`）。新增 `localization/locale-names.json`（区域名的文法与 35 个字符的上限两侧、规范形式、语言子标签、内置的 10 种区域）、`localization/locale-negotiation.json`（协商：精确命中先于按语言命中、都不命中取默认区域、不合文法的候选忽略；回退链：请求区域、同语言的区域、默认区域、`en-US`）、`localization/catalog-resolution.json`（同名目录合并取并集、同一键同一区域不同即 `LOCALIZATION_CONFLICT_001`，不同名的目录先注册的优先，按回退链查找到文案与实际命中的区域）；规则包新增 `rules/localization.go`。都是正文已经写明的规则；正文没有写的地方不收，列在 RFC-0010 新增的「一致性向量」一节。认领 `localization` 档的实现要回放这三个文件或登记缺口。
- MINOR：`scheduling` 档有了向量（RFC-0013，ADR-0277；以前这个档一个向量都没有）。新增 `scheduling/job-names.json`（名字的文法，与主题相同）、`scheduling/cron-expressions.json`（cron 的各种写法与从起点依次推算的触发时刻：5、6、7 段，列表、范围、步长、名字、`?`、`L`、`L-n`、`nW`、`LW`、`nL`、`n#k`，星期 0 与 7 都是周日，日与星期取并集，时区的墙上时间，夏令时跳过的时刻不运行、重复的时刻只运行第一次，搜索上限之内没有匹配的；必须拒绝的表达式）、`scheduling/retry-delays.json`（重试前的等待与重试策略的取值范围）、`scheduling/event-topics.json`（9 个事件主题与 `source`）；规则包新增 `rules/scheduling.go` 与 `rules/cron.go`（cron 是与 .NET 独立的实现）。都是正文已经写明的规则；cron 里正文没有写的写法（名字的小写、单个值带步长、年份的范围等）不收，列在 RFC-0013「一致性」。认领 `scheduling` 档的实现要回放这四个文件或登记缺口。
- MINOR：`objectstorage` 档有了向量（RFC-0012，ADR-0277；以前这个档一个向量都没有）。新增 `objectstorage/container-names.json`（容器名的文法）、`objectstorage/blob-keys.json`（对象键的文法：分段、`.` 与 `..`、空白、控制字符、反斜线、1024 个字符的上限两侧，保留前缀 `.xihan`）、`objectstorage/blob-metadata.json`（元数据名的文法、值里的控制字符、名与值合计 2048 个 UTF-8 字节的上限两侧）、`objectstorage/blob-content-types.json`（内容类型的文法与 255 个字符的上限两侧）、`objectstorage/blob-ranges.json`（范围读取的实际范围与不可满足的范围）、`objectstorage/multipart-parts.json`（分片编号的范围、最小字节数与完成清单的编号次序）、`objectstorage/store-definitions.json`（命名存储实例名的文法、内置的 Provider 名、两个定义是不是同一个定义）；规则包新增 `rules/objectstorage.go`。都是正文已经写明的规则，没有写死新的行为；对象键的长度单位等正文没有写的地方不收，列在 RFC-0012「一致性」。认领 `objectstorage` 档的实现要回放这七个文件或登记缺口。
- MINOR：`multitenancy` 档有了向量（RFC-0007，ADR-0277；以前这个档一个向量都没有）。新增 `multitenancy/tenant-ids.json`（租户 ID 的文法：只用小写、64 个字符的上限两侧）、`multitenancy/tenant-resolution.json`（Tenant 阶段的裁定：声明在前、Baggage 在后，多个声明值不同即 `MULTITENANCY_VALIDATION_004` 且默认租户不顶替，默认租户、要求带租户、平台调用，文法先于存储，到租户、无租户或错误码）、`multitenancy/tenant-shards.json`（默认分片解析器从租户属性推出连接串、小写的提供者名与去前缀的透传属性）；规则包新增 `rules/multitenancy.go`。都是正文已经写明的规则，没有写死新的行为。认领 `multitenancy` 档的实现要回放这三个文件或登记缺口。
- MINOR：`messaging` 档有了向量（RFC-0009，ADR-0277；以前这个档一个向量都没有，各语言只能对照 .NET 的行为套件）。新增 `messaging/topics.json`（主题文法、128 个字符的上限两侧、死信后缀的缺省值与死信主题）、`messaging/envelope-extensions.json`（扩展属性名的文法、扩展属性与 Baggage 键的对应、承载追踪与分区键的扩展、不进入消息的 Baggage 键）、`messaging/instance-ids.json`（实例标识的文法与 64 个字符的上限两侧）、`messaging/outbox-backoff.json`（发件箱的退避间隔与进死信的时机）、`messaging/cloudevents-envelopes.json`（信封的结构化 JSON 编码：读得出的文档与读出的信封、必须拒绝的文档）；规则包新增 `rules/messaging.go`。RFC-0009「信封」写明结构化 JSON 文档不合法的情形：不是 JSON 对象、`specversion` 不是 `1.0`、`id` / `source` / `type` 缺失或为空字符串、`time` 读不成时刻、扩展属性名不合文法、`data_base64` 不是 Base64（以前只在 `protocol/cloudevents.md` 列了前四类里的名目，没说空字符串与 Base64）。向量只收正文写明的规则，「一致性」一节列出不作规定的写法（RFC 3339 之外的时间写法、扩展属性的非字符串值等）。认领 `messaging` 档的实现要回放这五个文件或登记缺口。
- MAJOR（`v1.0.0` 之前允许）：RFC-0012 对象存储（ADR-0266）：分片上传的 `Abort` 改为批量、逐项结果；命名实例注册表的 `Remove` 改为批量、逐项报告是否存在过，新增登记数上限 `XiHan:ObjectStorage:StoreMaxCount` 与错误码 `OBJECTSTORAGE_UNAVAILABLE_005`；`S3BlobStore` 不再有公开构造，一律按「S3 的条件写入探测」建出。只影响 .NET 的对象存储 Provider 与调用方，线上与各 SDK 不变。
- MAJOR（`v1.0.0` 之前允许）：收调用上下文的处理器契约不另传取消令牌（ADR-0263）：RFC-0009 的 `IMessageHandler.HandleAsync(delivery, context)`、RFC-0008 的凭据处理器 `AuthenticateAsync(credential, context)`、RFC-0007 的 `ITenantResolver.ResolveAsync(context)`，取消与截止时间只在 `context.CancellationToken` 上；RFC-0001「可选参数」写明这条通用规则。只影响 .NET 的签名，线上与各 SDK 不变。
- PATCH：RFC-0008 里两个 .NET 类型改名（ADR-0264）：`IAuthenticationHandler` → `ICredentialHandler`，策略判定的结果 `AuthorizationResult` → `AuthorizationDecision`，避开 ASP.NET Core 的同名类型；规则不变。
- PATCH：能力登记表（`conventions/capability-ids.md`）把没有实现的 ID 标成「保留，尚无实现」并新增一节说明现状，ID 不删：`domain.model`、`persistence.document`、`search.fulltext`、`actors.virtual`、`hosting.aspnetcore`、`hosting.commandline`、`testing`（.NET 与六个 SDK 里都没有清单提供它们）；`configuration.secrets` 有契约与一致性套件、没有内置的 Provider 包，不算保留。`tools/speccheck` 新增测试：标注与「保留」一节一一对应，登记的 ID 合文法且领域在术语表里，不合文法的只能是保留项（ADR-0276）。各实现不用改。
- PATCH：RFC-0018 里只在它那里写着的规则并入 `plugin/wasm.md`，RFC 改为引用，规则本身不变：可贡献的范围与 ABI 的演进（开头）、可用的 WebAssembly 提案（§1）、握手应答的核对（§3）、`xihan.log` 单条 16384 字节的上限、`net.outbound:` 声明即加载失败与再入计入嵌套深度（§4）、表的元素数上限、健康轮询与崩溃细节 `trap` 的写法（§5）。参考实现的选项名与默认值留在 RFC-0018（ADR-0276）。各实现不用改。
- MINOR：定义规范用语（新增 `conventions/normative-language.md`，档 `core`；RFC-0024 新增「规范用语」一节）：「必须」「不得」「应当」「不应当」「可以」的约束力对应 RFC 2119 的 MUST、MUST NOT、SHOULD、SHOULD NOT、MAY，规范性内容里的陈述句与「必须」同等约束，要求落在行为上、只约束认领了所属档的实现。只加定义，已有正文的措辞不动（ADR-0276）。
- MINOR：应用清单 Schema（`packaging/app.schema.json`）收紧到与 `packaging/app-manifest.md` 的字段表一致：`name`、`bindings.<name>.secret` 与 `leader.lease` 改用同一个 DNS 标签定义（`^[a-z]([a-z0-9-]{0,61}[a-z0-9])?$`），以 `-` 结尾的名字不再过得了 Schema；正文写明 `secret` 与 `lease` 是 DNS 标签，新增「Schema 之外的约束」一节列出 Schema 表达不了、由 `xihan pack` 读取时核对的几条（文件存在、`ports.grpc` 不等于 `http`、`startupSeconds` 不小于 `periodSeconds`、`scaling.max` 不小于 `min`、配置文件里的凭据键）。`tools/speccheck` 新增测试：正文禁止的例子过不了 Schema，Schema 表达不了的那几条有例子标明（ADR-0276）。`xihan pack` 的行为不变，它一直这样核对。
- MAJOR（`v1.0.0` 之前允许）：截止时间的文本只有一条文法（RFC-0003 新增规则 8）：HTTP 载体的 `xihan-deadline` 头（gRPC 元数据、MCP 的 Streamable HTTP 同）与插件协议的 `InvocationMetadata.deadline` 共用，文法从 `plugin/invocation.md` §2 移到规则 8、内容不变。HTTP 一侧以前只写「RFC 3339，UTC」，.NET 的 HTTP 入口用通用的日期解析：空格代替 `T`、没有偏移、没有秒、只有日期、偏移不带冒号、首尾空白、HTTP 日期等写法都读得出，更细的小数四舍五入。现在这些都读不出；`protocol/http.md` 写明单值头、整串匹配、读不出当作没有这个头，`protocol/grpc.md` 写明 `xihan-deadline` 读不出时 `grpc-timeout` 照常生效、`grpc-timeout` 的数值 1 到 8 位。新增向量 `context/http-deadline.json`（档 `host`）；`plugin/deadlines.json` 的 `invalid` 补十六条宽松写法；规则包新增 `rules.HTTPDeadline`、`ParseGRPCTimeout`（ADR-0276）。只有 .NET 的 HTTP 入口要改，插件协议一侧与六个 SDK 的读法不变。
- MAJOR（`v1.0.0` 之前允许）：清单 `activation` 里 `onEvent:` 的模式可以带下划线，字符集与主题文法（RFC-0009）一致（`[a-z0-9._*-]`）；以前与 `onOperation:` 同为 `[a-z0-9.*-]`，`order_events` 这样的主题写不进激活事件。`onOperation:` 的模式不变。清单 Schema、RFC-0002 解析规则 2 第 3 步与 `plugin/lifecycle.md` §3 随之修订；`manifest/manifests.json` 新增四条（带下划线的 `onEvent:` 读得出，带下划线的 `onOperation:`、大写的主题与空模式为 `kernel.manifest.invalid`）；规则包新增 `rules.IsActivationEvent`（ADR-0276）。.NET 与六个 SDK 读清单的激活事件文法都要放宽。
- MINOR：操作 ID 不超过 128 个字符写进规范（`conventions/operation-ids.md`、RFC-0011「操作 ID」、RFC-0002 解析规则 2 第 3 步），清单 Schema 的 `contributes.operations[]` 补 `maxLength: 128`；以前只有 .NET 的 `OperationId.MaxLength` 有这个上限，各语言 SDK 与 Schema 不设。新增向量 `primitives/operation-ids.json`（档 `core`）：合法与不合法的 ID，含正好 128 个与 129 个字符的；`manifest/manifests.json` 新增两条（128 个字符的读得出、129 个字符的为 `kernel.manifest.invalid`）；`rules.IsOperationID` 加上限，新增 `rules.MaxOperationIDLength`（ADR-0276）。.NET 不用改，六个 SDK 的操作 ID 判定要加上限。
- MAJOR（`v1.0.0` 之前允许）：缓存键与键前缀的长度按 UTF-8 编码后的字节数计，不超过 512 字节（RFC-0006「存储契约」「键管理」、`provider/caching-distributed.md` §2）；以前写「不超过 512 字符」没说单位，.NET 按 UTF-16 码元计、Go SDK 按字节计。同时写明控制字符指 Unicode 的 Cc 类；代数缓存区直写范围与条目的上限、区名的上限随之改为 128 字节。新增向量 `caching/cache-keys.json`（档 `caching` 与 `provider:caching.distributed@1`）：正好 512 字节、513 字节、UTF-16 码元数不超而字节数超过的键，空白与控制字符；`provider/caching-distributed.json` 的 `invalidKeys` 补一个多字节的超长键；规则包新增 `rules.IsCacheKey` / `IsCacheKeyPrefix`（ADR-0276）。.NET 的 `CacheKey` 与 `GenerationCache` 要改，Go SDK 的判定本来就是字节数。
- MAJOR（`v1.0.0` 之前允许）：RFC-0009「投递」：被代理的停止信号打断的投递不算一次失败（不计尝试、不重试、不进死信、不了结原消息），取消只认停止信号；原位重试的代理（Kafka、Redis）每次尝试前都等应用进入服务状态，排空期间不再接着重试；派发抛出的异常记为 `MESSAGING_UNEXPECTED_001`、`reason` 只写异常类型全名或框架错误码；Redis 回收到的已超上限条目不等服务状态直接进死信。一次投递尝试的判定只有一种写法（.NET：`MessageDeliveryAttempt.RunAsync`）（ADR-0261）。只影响 .NET 的消息代理，线上与各 SDK 不变。
- MINOR：RFC-0005 新增「管道外的工作单元」：单例存储、后台循环与健康探针在新服务作用域里开工作单元时的开始与收尾只有一种写法（.NET：`UnitOfWorkScope.RunAsync`）——成功提交、失败或抛出回滚；回滚与释放作用域自身的失败只记警告，不盖掉已经确定的结果或异常；只有令牌已取消的取消异常算取消；映射成错误时不带异常的消息文本；绑定租户分片在解析工作单元之前做（ADR-0259）。以前只写了用哪些选项，收尾不作规定。
- MAJOR（`v1.0.0` 之前允许）：RFC-0014 密钥库的批量读取 `GetAsync(names[])` 返回与入参同序、等长的 `Result<SecretValue>` 列表，删除带键的结果记录 `SecretLookup`（ADR-0257）；只影响 .NET 的密钥库 Provider 与调用方，线上与各 SDK 不变。
- PATCH：一致性模块与运行器的整理，不改任何期望值：`conformance.TypedVectors()` 给出向量文件表，类型化入口、`xihan-conformance vectors` 与测试共用；运行器的用例收成一张用例表；`plugin.Version` 不再是常量 `0.1.0`，改为取构建信息里一致性模块的版本（握手上报与 `xihan-conformance version` 都用它，取不到时是 `devel`），把它当常量用的代码要改；`rules.HasNoDuplicateMembers` 标为弃用，改用 `rules.CheckJSONText`（ADR-0258）。
- PATCH：重复书写的规则只留一处，其余改为引用：RFC-0018「设计」§1–§6 缩成概览，规则以 `plugin/wasm.md` 为准（RFC 正文漏改的「中间件不能改写 `xihan.tenant`」随之对齐）；RFC-0019「通用模式」与操作集表以 `provider/README.md`、`provider/caching-distributed.md` 为准；RFC-0016「清单」不再重抄 `packaging/app-manifest.md` 的字段约束；`plugin/handshake.md` §2 的空白码位引用 RFC-0001「空白字符」（ADR-0258）。
- PATCH：错误码登记表补全 `KERNEL_NOTFOUND_001`、`PLUGINS_UNEXPECTED_001`、`PLUGINS_VALIDATION_004`、`PLUGINS_DENIED_002`、`PLUGINS_UNAVAILABLE_001` 的含义，都是正文已经写明的用法；RFC-0017 与 RFC-0018 的错误码表改为引用登记表（ADR-0258）。
- PATCH：修正过时与不准确的段落：RFC-0010 的格式说明符示例（只认 `D`、`F`、`N`、`X`）；RFC-0015 排除前缀的正则补上 `\.`；RFC-0002 解析规则里重复的「4.」顺次改为 5–7；RFC-0001 的向量清单补 `json-text.json`；`caching.distributed@1` 的操作数不再写「五个」，清单示例列全（RFC-0006、RFC-0019、`provider/caching-distributed.md`）；RFC-0019 写准操作集文件的命名；RFC-0017 的非目标指向 RFC-0018；RFC-0024 里「随后落地」的三件事改成现状；正文去掉里程碑代号与 wasmtime、RustFS 的版本号（ADR-0258）。

## v1.0.0-rc.3（2026-11-23）

- MAJOR（`v1.0.0` 之前允许）：插件的消息目录按归属登记与撤回（ADR-0252）。RFC-0010 新增「归属目录」：本地化器从 `MessageCatalogRegistry` 读目录，`AddMessageCatalog(owner, catalog)` 在配置阶段、`Add(owner, catalogs)` 在运行期按归属登记，`RemoveOwnedBy(owner)` 撤回，同名目录照原规则核对冲突。`plugin/invocation.md` §1、`plugin/handshake.md` §3、`plugin/lifecycle.md`、`plugin/wasm.md`：握手的消息目录以清单 ID 为归属，与代理操作、权限码一次登记、全进或全不进，运行期加载的插件也有目录（以前只有配置阶段发现的才有），卸载随之撤回（以前不撤回，再加载时目录变了要重启宿主）；握手一节原先写的「目录名重复时宿主已有的优先并记警告」改为照 RFC-0010 核对冲突。
- MAJOR（`v1.0.0` 之前允许）：协议适配器跟随操作登记表（ADR-0251）。RFC-0011 新增 `OperationRegistry.GetChangeToken()`（登记表的内容每变一次触发一次）与 `EnforceAdditions(check)`（新增的一组与已登记的放在一起核对）。`protocol/http.md`：`MapXiHanOperations()` 的端点随登记表增减，运行期登记的操作立即有路由、撤回即没有路由（以前在映射时取快照，撤回后的路由答复 `KERNEL_NOTFOUND_001`），此后登记的路由冲突整组被拒（`PROTOCOLS_CONFLICT_002`）；OpenAPI 文档在登记表或分组来源变了之后重新生成，新增 `IOpenApiGroupSource` 提供运行期的分组，分组文档的地址按请求时的分组答复。`protocol/mcp.md`：tool 表按处理消息时的登记表，此后登记的 tool 名不合法或重复整组被拒，`listChanged` 仍为 `false`。`plugin/invocation.md` §1、`plugin/lifecycle.md`：运行期加载的代理操作有 HTTP 路由、进文档、是 tool，卸载随之撤回；gRPC 方法与 AI 工具目录仍只在启动时建成。

## v1.0.0-rc.2（2026-11-20）

- MAJOR（`v1.0.0` 之前允许）：RFC-0005「索引声明」：`[EntityIndex]` 可以用 `Name` 显式命名（字母开头、只含 ASCII 字母数字与 `_`），没给照旧按规则推出；SqlSugar 的 `InitTables` 在建表前核对一起建表的实体之间索引不重名；SqlSugar 在 MySQL（8.0.13 起）与 Oracle 上以每列 `CASE WHEN` 的函数索引建软删除实体的部分唯一索引，这两种库以前启动失败，EF Core 在这两种库上仍不支持（ADR-0249）。

## v1.0.0-rc.1（2026-11-20）

首个标签，内容是到这里为止的全部规范：RFC-0001～0024、22 个向量文件、黑盒运行器的 14 个用例。在此之前的修订记在各 RFC 的状态行与 ADR-0001～0243 里，不在这里逐条重列。

- MINOR：插件回调的截止时间：`plugin/invocation.md` §5 写明，发出之前「截止时间已到」指截止令牌已触发或按时钟已过；回调途中截止时间到了一律按 `DeadlineExceeded`，回调客户端不能只凭取消信号已触发就当作调用方取消（ADR-0246）。
- MAJOR（`v1.0.0` 之前允许）：`Error` 的文案不能只有空白，读线上编码时只有空白的 `message` 不合法，读入插件错误时只有空白的 `text` 与空串一样取 `code`；RFC-0001 新增「空白字符」一节，把 25 个码位写死，各语言不用内建的判断；`wire-encoding.json` 与 `error-reading.json` 补上用例（ADR-0245）。
- PATCH：.NET 的 Result 与 Error 线上编码落在内核的 `ResultJson`，参考实现回放 `primitives/wire-encoding.json`，在 `core` 里不再有缺口；RFC-0001 的 .NET 映射与 README 的生态一节随之修订（ADR-0244）。
- MINOR：规范的版本与一致性档（RFC-0024）；档表 `conformance/profiles.json`，Go 经 `conformance.Profiles()` 读取；每个 RFC 的状态行写明所属的档（ADR-0243）。
- MINOR：清单 Schema 与 RFC-0002 一致：`provides` / `requires` 去掉 `uniqueItems`，接口版本设上界 2147483647；登记 `KERNEL_CAPABILITY_006`，新增「已撤销的错误码」一节；新增 `tools/speccheck`（ADR-0242）。
