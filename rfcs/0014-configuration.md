# RFC-0014 远程配置与密钥

> 状态：已采纳（2026-10-26 修订：Nacos Provider；2026-11-01 修订：加载与重读的失败语义；2026-11-01 修订：宿主的配置源顺序；2026-11-01 修订：Nacos 凭据随绑定属性覆盖；2026-11-01 修订：选项打印遮蔽凭据；2026-11-01 修订：访问密钥 ID 也遮蔽；2026-11-01 修订：登录用户名也遮蔽；2026-11-02 修订：用户名的遮蔽范围定为不扩到系统账户与驱动消息；2026-11-24 修订：密钥库批量读取返回同序的结果列表；同日再修订：一致性向量；同日第三次修订：代理的用户名与口令同样遮蔽；同日第四次修订：Nacos 的两种文档格式逐条写明，展平后重复的键不合法；2026-11-27 修订：命名空间与 Nacos 的 `Group`、`Tenant` 不含孤立的代理项；2026-12-03 修订：Nacos Provider 支持 3.x 的 v3 客户端接口，按地址探测接口版本） | 日期：2026-10-23 | 对应 ADR：ADR-0019（Nacos）、ADR-0068（失败语义）、ADR-0075（配置源顺序）、ADR-0082（凭据属性）、ADR-0086（选项打印遮蔽凭据）、ADR-0089（访问密钥 ID 也遮蔽）、ADR-0090（登录用户名也遮蔽）、ADR-0093（用户名遮蔽范围已定）、ADR-0257（密钥库批量读取的返回形态）、ADR-0277（一致性向量）、ADR-0281（代理的登录凭据）、ADR-0286（Nacos 的文档格式）、ADR-0321（命名空间与 Nacos 选项里的孤立代理项）、ADR-0374（Nacos 3.x 的 v3 接口） | 参考实现：`XiHan.Framework.Configuration.Abstractions`、`XiHan.Framework.Configuration.Nacos` | 一致性：`XiHan.Framework.Configuration.Conformance`，向量 `conformance/vectors/configuration/` | 一致性档：`configuration`

## 摘要

配置子系统不另造配置模型：应用仍然读 `Microsoft.Extensions.Configuration` 的 `IConfiguration`。本 RFC 只定义两个 Provider 契约与把它们接进 `IConfigurationBuilder` 的适配器：远程配置客户端（Nacos、Apollo、Consul 等）与密钥库（Vault、Key Vault、KMS 等）。默认实现是 .NET 原生的文件与环境变量，不设默认包。

## 配置源顺序

宿主（`Hosting.AspNetCore`、`Hosting.CommandLine`）用 .NET 的默认构建器，`AddXiHan` 只多插一层挂载的配置目录（RFC-0016「挂载的配置目录」）。从低到高，后者覆盖前者：

1. `appsettings.json`
2. `appsettings.{环境}.json`
3. `XIHAN_CONFIG_PATH` 目录里的 JSON 文件（目录里 `appsettings.json` 最先，其余按文件名序数）
4. 用户机密（仅开发环境）
5. 环境变量
6. 命令行参数
7. 应用自己添加的配置源，按添加顺序（本 RFC 的远程配置与密钥适配器在此）

框架的选项与资源绑定在 `AddXiHan` 时读取，远程配置与密钥的配置源必须在它之前加入。资源绑定给出的连接信息覆盖 Provider 配置节里的同类键（RFC-0016「资源绑定与配置节」）。

## 能力

| 能力 | 含义 | 契约 |
| --- | --- | --- |
| `configuration.remote@1` | 远程配置：按命名空间取整份文档，带版本，可轮询或长轮询 | `IRemoteConfigurationClient` |
| `configuration.secrets@1` | 密钥：按名字批量读取，只读 | `ISecretStore` |

## 远程配置

- 文档 `ConfigurationDocument(Version, Values)`（构造时把键值复制成不区分大小写的只读副本，只差大小写的重复键抛出，2026-11-11 修订，ADR-0161）：`Values` 的键已是 `IConfiguration` 的键形式（`A:B:C`），Provider 负责把自己的格式（JSON、YAML、properties）展平；`Version` 非空，每次变化都不同（ETag、修订号或内容哈希）。
- 命名空间（`RemoteConfigurationOptions` 的构造参数）不能只有空白，也不能有孤立的代理项（RFC-0001「孤立的代理项」），不合时构造抛出 `ArgumentException`（孤立的代理项 2026-11-27 修订，ADR-0321；以前只拒空白：Provider 把命名空间编进请求，Nacos 的 `dataId` 经 URL 的百分号编码，只差在孤立代理项上的两个命名空间取的是同一份文档）。
- `FetchAsync(namespace, knownVersion)`：`knownVersion` 为空时总是返回文档；非空且远端未变化时返回无值。实现可以长轮询：阻塞到变化或自己的窗口到期，收到取消时返回无值而不是抛出。命名空间不存在 → `CONFIGURATION_NOTFOUND_001`；不可达 → `CONFIGURATION_UNAVAILABLE_001`；远端文档不是声明的格式（JSON 不合法等）→ `CONFIGURATION_VALIDATION_001`。
- 适配器 `AddXiHanRemoteConfiguration(client, options)`：构建配置时同步加载一次（`IConfigurationProvider.Load` 是同步契约，受 `LoadTimeout` 约束）。首次加载的失败有三种：客户端返回失败结果（错误码照用）、超时（`CONFIGURATION_UNAVAILABLE_001`，原因 `load timeout`）、客户端抛出任何异常（`CONFIGURATION_UNAVAILABLE_001`，原因取异常消息）；三种一样处理——先回调 `OnError`，`Optional` 为假则抛出带该错误码的 `FrameworkException` 让启动失败（客户端抛出的异常作为内部异常），为真则该源为空。不论首次加载成败，`PollInterval`（默认 30 秒，`null` 关闭）非空时都按周期带已知版本轮询（首次失败时已知版本为空，第一次成功的轮询装入整份文档；计时用 `Clock`，默认系统时钟，测试换成可推进的时钟由用例触发轮询），拿到新版本就替换整份数据，键值有变化才触发重载令牌；轮询中客户端返回失败或抛出异常都回调 `OnError` 并保留最后一份成功的数据。`Prefix` 把文档挂到某个节下。
- 客户端的归属：`AddXiHanRemoteConfiguration(client, options)` 传入的客户端由调用方持有，配置根释放时不释放它；`AddXiHanRemoteConfiguration(clientFactory, options)` 由配置源按工厂创建客户端，每次构建 Provider（构建配置根，或 `ConfigurationManager` 重建全部源）新建一个、归这个 Provider 所有，Provider 释放时先停轮询再释放它（实现 `IDisposable` 时）。
- `OnError` 是唯一的报告渠道（配置在日志之前构建），它自己抛出的异常没有更上一层可报告，被丢弃：不改变首次加载按 `Optional` 得出的结果，也不终止轮询或重读。密钥配置同此。

## 密钥

- 名字 `SecretName`：`^[A-Za-z0-9][A-Za-z0-9._/-]{0,255}$`，不含 `..`、`//`，不以 `/` 结尾。
- `GetAsync(names[])` 批量返回逐项结果 `Result<SecretValue>` 的列表，与入参同序、等长，重复项各自作答，空集合返回空（2026-11-24 修订，ADR-0257；以前逐项返回带键的记录 `SecretLookup(Name, Result<SecretValue>)`，与 `conventions/batch-first.md` 规则 4 不符）；不存在 → `CONFIGURATION_NOTFOUND_002`，无权限 → `CONFIGURATION_DENIED_001`，不可达 → `CONFIGURATION_UNAVAILABLE_002`。
- `SecretValue.ToString()` 固定返回遮蔽文本，防止进入日志。
- 适配器 `AddXiHanSecrets(store, options)`：`Mappings` 把配置键映射到密钥名（构造选项时复制成只读副本，键不区分大小写地不重复，密钥名不能是 `default`），构建时一次批量读取。失败分两类：逐项失败（不存在、无权限等）每项回调一次 `OnError`；整体失败——超时（原因 `load timeout`）、密钥库抛出任何异常（原因取异常消息）、返回的条数与请求不一致——是一个 `CONFIGURATION_UNAVAILABLE_002`，回调一次。首次读取有失败时，`Optional` 为假则随后抛出 `FrameworkException`（逐项失败列出失败的配置键，整体失败带密钥库抛出的异常作为内部异常），为真则跳过失败的项（整体失败时该源为空）。不论首次读取成败，`RefreshInterval` 非空时都周期性重读（计时用 `Clock`，同上）：逐项失败的项保留旧值，整体失败（含条数不一致）回调 `OnError` 并保留全部旧值；重读到的值有变化才触发重载，同样的内容不触发（订阅者不会因轮询反复重绑）。

## Nacos Provider

`Configuration.Nacos` 实现 `IRemoteConfigurationClient`，直接用 Nacos 的 HTTP 接口，不依赖 SDK：Nacos 1.x、2.x 的 v1 配置接口，与 3.x 的 v3 客户端接口（3.x 2026-12-03 增补，ADR-0374；以前只用 v1，而 3.2 起的主发行包去掉了 v1，连 3.x 服务器取配置得到 404）：

- 接口版本 `ApiVersion`：`Auto`（默认）、`V1`、`V3`，从配置读取时按成员名、不分大小写，不收数字写法（ADR-0374）。写死时一律用它；`Auto` 逐个地址探测：第一次向某个地址发请求（含登录）之前，不带凭据 `GET` 该地址上下文路径下的 `/v3/admin/core/state/liveness`（3.x 的公开接口），答 404 为 v1；答 2xx 且应答是 JSON 对象、带数字的 `code` 为 v3；其余状态与应答说明不了版本，这一次按该地址连不上处理（换下一个地址），结果不记住、下次再探测。探测出的版本在客户端的生命期内按地址记住，一个客户端的各个地址可以是不同的版本（升级中的集群）。
  - v1：取配置 `GET /v1/cs/configs`（查询参数 `dataId`、`group`、`tenant`），不存在答 404；长轮询监听 `POST /v1/cs/configs/listener`；登录 `POST /v1/auth/login`。
  - v3：取配置 `GET /v3/client/cs/config`（查询参数 `dataId`、`groupName`，`Tenant` 非空时加 `namespaceId`）；登录 `POST /v3/auth/user/login`（表单与应答同 v1：`username`、`password` 换 `accessToken`、以秒计的 `tokenTtl`）。应答是 `{code, message, data}`：`code` 为 20004 是不存在，不论 HTTP 状态是 200（3.3 的写法）还是 404；`code` 为 0 时 `data.content`（字符串）是内容、`data.md5` 是服务端存的内容 MD5；其余非 2xx 是不可达；2xx 而 `code` 是别的值、`data.content` 不是字符串或应答不是 JSON，同样是不可达，原因只带状态码或 `code`。3.x 没有 HTTP 的监听接口（只经 gRPC 长连接推送变化），见下文「版本」。
  - 多个地址按序尝试：连接失败、超时与探测不出版本换下一个地址，全部如此是不可达；服务端作答了（非 2xx、不认得的应答）不换地址。登录同样按序，任何失败都换下一个地址。
- 命名空间参数即 Nacos 的 `dataId`；`Group`（默认 `DEFAULT_GROUP`）与 `Tenant`（Nacos 命名空间 ID，默认公共）来自选项。三者都进取配置的查询串与 v1 监听请求的正文，按 UTF-8 编码：`Group` 不能只有空白，`Group` 与 `Tenant` 都不能有孤立的代理项，不合即启动失败，选项的初始化器与从配置读取都抛出 `ArgumentException`（孤立的代理项 2026-11-27 修订，ADR-0321）；`dataId` 见「远程配置」。
- 版本是内容的 MD5（小写十六进制），与 Nacos 监听接口的约定一致：监听时服务端拿报来的值与它存的内容 MD5（按 UTF-8 编码计算）逐字比较。v1 取配置响应的 `Content-MD5` 头（HTTP 上它是内容头）原文，v3 取应答的 `data.md5`；没有或为空时按同样的算法自己算，不得换成别的摘要，否则监听永远报告变化、退化成普通轮询。`knownVersion` 非空时，v1 先以该 MD5 长轮询监听（`LongPollTimeout`，默认 30 秒），服务端报告变化才取整份文档，窗口到期或取消返回无值；v3 取一次配置、版本与 `knownVersion` 相同返回无值，不阻塞，变化多快被看到由适配器的 `PollInterval` 决定，`LongPollTimeout` 不用（ADR-0374）。
- 文档格式 `Format`：`Json`（默认）或 `Properties`，把整份内容展平成配置的键值（2026-11-24 写明，ADR-0286；以前只有「对象按 `A:B` 展平、数组按下标、`null` 保留为空值」与「`a.b=c` → `a:b`，`#` / `!` 行是注释」两句，其余的取法只在 .NET 的代码里）。
  - 两种格式共同的：键不区分大小写（配置系统的规则；.NET 按 `OrdinalIgnoreCase` 比较），展平后同一个键出现两次——含只差大小写的——文档不合法（`CONFIGURATION_VALIDATION_001`），不取其中任何一个（2026-11-24 修订，ADR-0286；以前 .NET 悄悄取最后一个，与 .NET 自带的 JSON 配置提供程序、`ConfigurationDocument` 对重复键的处理都不一致）。展平出的键为空同样不合法：文档的键不能为空（上文「远程配置」）。不合法的原因进错误的详情：键重复时只带键名，键为空时只带行号（Properties）或不带位置（Json），都不带配置的值。
  - `Json`，读法与 .NET 的 `Microsoft.Extensions.Configuration.Json`（读 `appsettings.json` 的那一个）相同：
    1. 顶层必须是对象。语法按 JSON，另照收 `//` 到行尾与 `/* … */` 的注释，以及对象、数组里最后一项之后的一个逗号；对象与数组最多嵌套 64 层。不合这些的文档不合法。
    2. 对象的成员名以 `:` 接在上一层的键之后，数组的元素以从 0 起的下标接上。成员名原样拼接、不转义：`{"A:B":1}` 与 `{"A":{"B":1}}` 展平出同一个键；顶层的成员名是空串时展平出的键为空，文档不合法。
    3. 叶子的值：字符串取还原转义之后的值；数字取文档里的原文（`1.50`、`1e3` 不改写）；布尔写成 `True` / `False`（首字母大写）；`null` 保留为空值。空对象与空数组不产生键（.NET 自带的提供程序会给这个键一个空值或空串，这里不给）。
    4. 重复按展平后的键判断：`{"a":{"b":1},"a:b":2}` 重复；`{"a":"1","a":{"b":"2"}}` 展平成 `a` 与 `a:b`，不重复。
  - `Properties`，每行一个键值：
    1. 按 `\n` 分行，每行去掉两侧的空白（RFC-0001「空白字符」；行尾的 `\r` 因此去掉）。空行与以 `#` 或 `!` 起头的行跳过。
    2. 行里第一个 `=` 或 `:` 是分隔符：之前是键，之后是值，各自再去掉两侧的空白；之后的 `=` 与 `:` 都留在值里。没有分隔符的行整行是键、值是空串。键为空的行不合法。
    3. 键里的每个 `.` 换成 `:`，键里面的空白保留。不认反斜杠转义、`\uXXXX` 与续行，值里的 `#` 与 `!` 也不是注释。
- 配置构建期的入口 `AddXiHanNacos(options, remote)` 经工厂重载自建客户端（自带 `HttpClient`），随配置根释放；运行期由特性登记进容器的客户端归容器。
- 配置了 `UserName` / `Password` 时先登录取 `accessToken`（登录接口随该地址的接口版本，见上文），到期前自动续；`ServerAddresses` 可以是多个地址，按序尝试。凭据与令牌的传输（2026-11-13 修订，ADR-0220）：令牌经请求头 `Authorization: Bearer <令牌>` 发送，不进查询串（查询串会进 Nacos、网关与代理的访问日志；Nacos 1.x、2.x 与 3.x 的缺省鉴权插件都认这个头）；探测接口版本的请求不带令牌；配置了凭据时，非本机（不是回环地址）的 `http` 地址要显式 `AllowInsecureHttp = true`，否则建客户端时抛出 `ArgumentException`：登录把口令以表单明文发出，令牌随每个请求发出；请求失败时原因只带状态码与动作，不带响应正文。可选绑定 `nacos`（`configuration:remote`）的主值覆盖 `ServerAddresses`，属性 `username` / `password` 覆盖 `UserName` / `Password`（各自逐项，空白不算给出），其余键照读配置节（RFC-0016「资源绑定与配置节」）。
- 地址的路径是 Nacos 的上下文路径（`server.servlet.contextPath`，经网关转发时连同网关的前缀），接口路径（上文 v1、v3 的各个接口与探测用的 `/v3/admin/core/state/liveness`）接在它后面；地址没有路径（或只有 `/`）时用 Nacos 的缺省上下文路径 `/nacos`。`http://host:8848` 与 `http://host:8848/nacos` 等价。

## 选项里的凭据

选项与其他公开记录常被整个打印进日志、异常消息或调试输出（记录的 `ToString()` 缺省列出全部公开属性），凭据因此不能以明文出现在 `ToString()` 里：

1. 凭据成员打印为 `Redaction.Mask`（`***`，RFC-0001），值为 `null` 时照记录的写法打印为空（表示没有配置）。凭据指口令、密钥、访问密钥 ID、API 密钥、私钥、令牌与凭据对象（属性名以 `Password`、`Passphrase`、`Secret`、`SecretKey`、`AccessKey`、`AccessKeyId`、`ApiKey`、`PrivateKey`、`ConnectionString`、`Credential(s)` 结尾，或就是 `Token` / `AccessToken` / `RefreshToken` / `BearerToken` / `SessionToken`），以及名字不带这些词、值却是整串连接串的字段——连接串整串遮蔽，与 RFC-0005「机密」的脱敏范围一致（只遮整串连接串与口令类的值）；还有与这些凭据同在一个记录里的用户名（属性名就是 `User`、`UserName`、`Username`，或代理的 `ProxyUserName`，规则 2）。
2. 访问密钥 ID（S3 的 `AccessKey` 等）是云服务商发给调用方的访问密钥的一半，与密钥一同遮蔽（2026-11-01 修订，ADR-0089）。登录用户名——与口令、密钥等凭据同在一个记录里的 `User`、`UserName`、`Username`，即一对登录凭据里的身份那一半——同样遮蔽（2026-11-01 再修订，ADR-0090）；代理的用户名 `ProxyUserName` 与代理口令是另一对登录凭据，同此（2026-11-24 增补，ADR-0281）。不带凭据的记录里的用户名不是登录凭据（如 `RuntimeInfo.UserName` 是运行进程的系统账户，属于主机诊断数据），照常打印；端点、文件路径（`TokenPath`）与分页游标（`ContinuationToken`）也照常打印：排查连接问题要用到它们。用户名的遮蔽范围到此为止，已定（2026-11-02，ADR-0093）：不扩到 `RuntimeInfo.UserName`（RFC-0023），也不扩到持久化驱动异常消息里连接串的用户名键（`Username=`、`User Id=` 等）——那是 RFC-0005「机密」的脱敏，主机、端口、库名、用户名保留（ADR-0084）。
3. 其余成员照常打印，名字、顺序与格式同编译器生成的写法；字典与列表照记录的缺省只打印类型名，不展开内容（Kafka 的 `Properties` 里的 `sasl.password` 等因此不会出现）。
4. 框架里适用的记录：`RedisCachingOptions`（`Configuration`、`UserName`、`Password`）、`RabbitMQMessagingOptions`（`Configuration`、`UserName`、`Password`）、`RedisMessagingOptions`（`Configuration`、`UserName`、`Password`）、`NacosOptions`（`UserName`、`Password`）、`S3ObjectStorageOptions`（`AccessKey`、`SecretKey`、`SessionToken`、`ProxyUserName`、`ProxyPassword`）、`AIProviderOptions`（`ApiKey`）、`KubernetesSchedulingOptions`（`Token`）、`JwtOptions`（`Secret`）、`HostedBlobUrlOptions`（`Secret`）、`PrincipalRecord`（`ApiKey`）、`TenantShard`（`ConnectionString`）、内核的 `BindingValue`（主值 `Value`）。新加的选项或记录带凭据时同样遮蔽；参考实现以架构测试反射全部公开记录核对（凭据写入哨兵值后 `ToString()` 不含它、凭据打印为 `***`、每个公开属性都仍出现）。

## 一致性

Provider 继承 `RemoteConfigurationClientConformance` 或 `SecretStoreConformance`，实现夹具（客户端或密钥库加写入钩子）并通过全部用例。

向量（档 `configuration`，`conformance/vectors/configuration/`；2026-11-24，ADR-0277，以前这个档没有向量）：

| 文件 | 内容 |
| --- | --- |
| `secret-names.json` | 密钥名文法的合法与不合法样例，含 256 个字符的上限两侧 |
| `remote-documents.json` | 远程配置文档展平成配置键值（「Nacos Provider」的两种格式：布尔与数字的文本形式、注释与尾逗号、嵌套的上限、分隔符与两侧的空白）与 Nacos 的内容版本；不合声明格式的文档，含展平后重复的键 |

两种文档格式的细则已经写明并收进向量（2026-11-24，ADR-0286；ADR-0277 补向量时这些正文没有写，没有收）。向量不收的：ASCII 以外的字母只差大小写的键算不算重复（随实现的配置系统，向量只用 ASCII 字母）；「选项里的凭据」是 .NET 记录的打印约定，由参考实现的架构测试核对；配置源的顺序、适配器的加载、轮询与失败处理（有状态，由 `RemoteConfigurationClientConformance` 与 `SecretStoreConformance` 核对）。

## 错误码

见 `conventions/error-codes.md` 中 `CONFIGURATION_*`。
