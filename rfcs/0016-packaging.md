# RFC-0016 应用清单与打包

> 状态：已采纳（2026-11-01 修订：绑定类型词表与 Provider 声明的对照；2026-11-01 修订：挂载配置目录的位置；2026-11-01 修订：资源绑定优先于配置节；2026-11-01 修订：Kafka `stream` 与 Nacos `configuration:remote` 绑定可打包；2026-11-01 修订：工具链的 `xihan mcp` 知识库服务与 `xihan setup`；2026-11-01 修订：绑定的凭据属性覆盖配置节；2026-11-01 修订：Kustomize 不起 Kafka 与 Nacos 定为规则；2026-11-01 修订：`blob` 的依赖服务由 MinIO 换成 RustFS；2026-11-01 修订：连 `blob` 依赖服务要配条件写入的探测桶；2026-11-02 修订：探测桶不存在与凭据被拒启动失败；2026-11-10 修订：`Messaging.Redis` 的绑定；2026-11-24 修订：应用清单 Schema 收紧到与字段表一致，`secret` 与 `lease` 写明是 DNS 标签；同日再修订：下发给隔离运行的插件的绑定按同一套规则、在配置插件时解析；同日第三次修订：下发给隔离运行的插件的绑定带上属性，写明下发时属性名的文法与上限；同日第四次修订：`blob` 绑定的属性补 `sessionToken`；2026-11-25 修订：Kustomize 的绑定 Secret 样板为 `blob` 列出 `sessionToken`；同日再修订：绑定目录的文件有大小上限，下发给插件之前核对来源的类型与清单的必需；同日第三次修订：装配特性时的绑定核对与插件宿主同一套规则；同日第四次修订：绑定目录的绑定数与文件数有上限；同日第五次修订：进程内插件与应用用同一个绑定根目录；2026-11-26 修订：根目录下以 `.` 开头的子目录不是绑定，写明目录项与符号链接的读法；同日写明：`xihan setup` 要合并的配置不是合法的 UTF-8 也是不合法的 JSON；2026-12-19 修订：Aspire 的数据库资源有自己的名字，写明资源名怎么取；同日再修订：写明 Aspire 不接受的名字怎么改写；同日第三次修订：写明 Kubernetes 不接受的名字、标签值与 ConfigMap 键怎么改写） | 日期：2026-10-23 | 对应 ADR：ADR-0075（挂载配置目录的位置、资源绑定优先）、ADR-0076（Kafka 与 Nacos 绑定可打包、xihan mcp / setup）、ADR-0082（凭据属性）、ADR-0083（Kustomize 不起依赖服务）、ADR-0086（`blob` 的依赖服务）、ADR-0089（条件写入探测）、ADR-0093（被拒绝与缺桶启动失败）、ADR-0130（`Messaging.Redis` 的绑定）、ADR-0268（下发给插件的绑定）、ADR-0276（应用清单 Schema 与正文对照）、ADR-0281（`blob` 绑定的 `sessionToken`）、ADR-0285（下发给插件的绑定带属性）、ADR-0292（绑定的大小上限与下发前的核对）、ADR-0294（绑定 Secret 样板的 `sessionToken`）、ADR-0301（装配特性的绑定核对、绑定目录的条目数上限、进程内插件的绑定根目录）、ADR-0311（根目录下以 `.` 开头的子目录、目录项与符号链接）、ADR-0312（`xihan setup` 读配置的严格 UTF-8）、ADR-0397（Aspire 的资源名）、ADR-0398（Kubernetes 的名字、标签值与 ConfigMap 键） | 参考实现：`XiHan.Framework.Cli`（`xihan pack`） | 规范性文本：`spec/packaging/app-manifest.md`、`spec/packaging/app.schema.json` | 一致性档：`host`

## 摘要

应用在仓库里放一份 `xihan.app.json` 描述自己：名字、项目、Profile、镜像、协议端口、资源绑定、配置挂载、探针、停机宽限、资源与伸缩、领导租约。`xihan pack` 只读这份清单，生成可直接使用的部署产物：Dockerfile、Kustomize 清单、Compose 文件与 .NET Aspire AppHost 登记代码。清单是唯一输入；产物每次整份重新生成，不手改。

## 清单

字段、默认值与约束以 `spec/packaging/app-manifest.md`「字段」为准，各字段在产物里的对应以同一文件的「映射」为准，JSON Schema 见 `spec/packaging/app.schema.json`。这里只留那两张表之外的说明：

- `name` 是 DNS 标签，同时作为镜像仓库名、k8s 资源名与 Compose 项目名的默认值。
- `bindings` 的类型限定为六种（词表见 `app-manifest.md`「字段」），与清单 `bindings` 的资源类型一致（RFC-0002）。每个绑定对应一个 k8s Secret（按 Service Binding 规范挂到 `SERVICE_BINDING_ROOT`）、一个 Compose 依赖服务与一个 Aspire 资源。框架 Provider 声明的绑定都落在这六种类型里：持久化（EF Core、SqlSugar）`connection:relational`（绑定名 `db`），`Caching.Redis` `cache:distributed`（`cache`），`Messaging.RabbitMQ` `queue`（`queue`），`Messaging.Redis` `cache:distributed`（`queue`），`ObjectStorage.S3` `blob`（`objectstorage`），`Messaging.Kafka` `stream`（`stream`），`Configuration.Nacos` `configuration:remote`（`nacos`）。类型决定依赖服务与主值的形式，绑定名表示资源在应用里的角色：`Messaging.Redis` 与 `Messaging.RabbitMQ` 都读消息队列的绑定 `queue`，前者的资源是一个 Redis 服务，所以类型是 `cache:distributed`；它不读缓存的 `cache`，消息与缓存要用同一台 Redis 时让两个绑定指向它（ADR-0130）。清单里的绑定名要与 Provider 读取的绑定名相同，Provider 才取得到注入的值。
- `shutdown.graceSeconds`：`terminationGracePeriodSeconds` 比它多 5 秒，让内核先完成 Draining 再被 kubelet 终止。
- `probes` 的 startup / readiness / liveness 探针路径固定为宿主的 `/health/startup`、`/health/ready`、`/health/live`。
- `config`：宿主按 `XIHAN_CONFIG_PATH` 指向的目录装载并监听文件。目录里的文件是部署侧的文件配置，紧接 `appsettings.{环境}.json` 插入，位置见下文「挂载的配置目录」。
- `leader.lease` 是调度器的 Lease 名：生成的 Role 只含 `coordination.k8s.io/leases`，`XiHan:Scheduling:Kubernetes:Lease` 由 `Scheduling.Kubernetes` 读取。

## 资源绑定与配置节

绑定（`SERVICE_BINDING_ROOT` 目录或 `XiHan:Bindings:<名字>`，内核 `BindingResolver` 解析）来自部署环境，Provider 的配置节来自应用。两者给出同一项连接信息或凭据时：

1. 绑定给出的连接信息（主值）与凭据（下表列出的属性）覆盖配置节里的同类键，逐项判定：绑定里有这一项就用绑定的，没有就读配置节的；绑定没给出的键与不是连接、凭据的键（前缀、超时、分组等应用行为）照读配置节。凭据属性与主值互不依赖：绑定只给凭据、连接来自配置节也照样覆盖凭据。
2. 绑定的主值或属性为空或只有空白时不算给出，照读配置节；绑定与配置节都没有连接时装配失败（`ArgumentException`），不静默退回缺省地址。
3. 凭据不进日志、错误与异常消息：Provider 报告连接或凭据不合法时只说明哪一项不合法，不带凭据的值（含连接字符串与 URI 里的密码）。
4. 属性名区分大小写，按下表书写（目录来源是文件名，配置来源是 `XiHan:Bindings:<名字>:<属性>` 的子键，环境变量写作 `XiHan__Bindings__<名字>__<属性>`）。
5. 绑定整体来自一个来源（目录或配置节），同名时配置节整体覆盖目录来源，不逐属性合并（RFC-0002 的绑定解析）。
6. 下发给隔离运行的插件（进程外、Wasm）的绑定按同一套规则解析，用同一个根目录，在配置插件时解析，不用应用装配时解析的那一份（`plugin/lifecycle.md` §2；2026-11-24 写明，ADR-0268，以前 .NET 的插件宿主只读配置节）。应用装配时的那一份此后不变，所以两者可以不同。.NET 的特性经 `FeatureContext.ServiceBindingRoot` 取应用指定的根目录（没有指定时为空，根目录取环境变量）。进程内插件的宿主与插件同样用应用指定的根目录（2026-11-25 修订，ADR-0301；以前两者都只认环境变量）：.NET 的 `InProcessPluginHost` 在构造时收它，插件经 `PluginContext.ServiceBindingRoot` 取（`plugin/lifecycle.md` §2）。
7. 下发给隔离运行的插件的绑定带着它的全部属性（`plugin.proto` 的 `Binding.properties`；2026-11-24 修订，ADR-0285，以前只下发主值）：属性名与属性值原样下发，属性名照第 4 条区分大小写；只给了属性、没有主值的绑定照常下发。下发时属性名必须是 1 到 253 个 ASCII 字母、数字、`.`、`_`、`-` 且不以 `.` 开头，一个绑定最多 64 个属性、属性名与属性值合计不超过 262144 个 UTF-8 字节，不合即配置这个插件失败，不少发、不截断；这些限制只管下发给插件的绑定，宿主进程里的特性读绑定不受它们约束。能不能拿到仍只由清单声明与 `binding:<绑定名>` 的授予决定，属性不单独授权；属性值与主值一样不进日志（第 3 条）。细则见 `plugin/lifecycle.md` §2。
8. 宿主按清单的声明核对解析结果，装配宿主进程里的特性、配置隔离运行的插件与加载进程内插件是同一套规则（2026-11-25 修订，ADR-0292；以前来源声明的类型与清单不同时照样下发来源的类型，清单标为必需的绑定解析不出时不下发、插件照常配置。同日再修订，ADR-0301：装配特性也照这一套；以前装配特性时只核对必需的绑定，只给了类型的必需绑定算给出，可选的绑定不核对类型）。不合的有两种：来源声明了类型、而它与清单声明的类型不同（必需与可选的都核对，按序数比较）；清单标为必需（清单 `bindings[].required`，缺省 `true`，RFC-0002）的绑定解析不出（两种来源都没给，或只给了类型、没有主值也没有属性）。可选的绑定解析不出不算不合：特性自己处理没有它的情形，插件那边不下发。按清单的顺序报第一处不合的，说明是固定的英文文本（`plugin/lifecycle.md` §2「`bindings` 的核对」），只带绑定名与类型，不带主值与属性。不合时，装配特性即启动失败（`KERNEL_HOSTING_001`，消息带特性的清单 ID 与那段固定文本）；配置隔离运行的插件即配置失败，整个 `Configure` 请求另有总上限；进程内插件拿的是整个宿主配置、宿主不下发绑定，宿主在加载插件代码之前同样核对，不合即加载失败。被顶替的节点（RFC-0002 解析规则 4）不装配，也不核对。细则见 `plugin/lifecycle.md` §2。
9. 目录来源的文件有大小上限（2026-11-25 修订，ADR-0292；以前每个文件整个读进内存，没有上限）：一个文件最多 524288 字节（512 KiB），一个绑定目录里读的文件（`type`、`uri` 与其余属性文件；以 `.` 开头的不读，也不计入）合计最多 1048576 字节（1 MiB，与 Kubernetes 一个 Secret 的上限相同），都按文件的原始字节数计（去首尾空白之前）。读的时候就按上限截断：文件按目录的枚举顺序读，每个文件的额度是 524288 与这个绑定剩余的合计额度中较小的一个，最多读到额度再多一个字节，多出来的这个字节说明超限，不先把整个文件读进内存再判断；超限时剩余的合计额度不少于 524288 报单个文件超限，否则报合计超限。超限即解析失败：宿主进程装配特性时是启动失败（`KERNEL_HOSTING_005`，配置错误，消息只带绑定名、文件名与上限，不带文件内容）；配置隔离运行的插件时按那一步失败处理（`plugin/lifecycle.md` §2）。两个上限都不小于第 7 条下发给插件的上限（262144 字节）：一个绑定的属性下发得了，它的文件也读得进来（文件里的首尾空白要另占额度）；读得进来而下发不了的大绑定（证书链等）仍可以给宿主进程里的特性用。配置来源不受这一条约束：配置的值已经由配置系统读进内存。
10. 目录来源的条目数有上限（2026-11-25 修订，ADR-0301；以前绑定的个数与一个绑定目录里的文件数都不限，第 9 条只限字节数：空文件不占字节的额度，照样一个个读进内存，根目录指错到一棵大目录树时每个子目录都当成绑定读）：根目录下的每个绑定都计入（以 `.` 开头的子目录不是绑定、不计入，第 11 条），解析全部绑定时最多 128 个；一个绑定目录里读的文件（以 `.` 开头的不读，也不计入，同第 9 条）最多 128 个。先数、后读：解析全部绑定时先数根目录下的绑定，多于 128 个即解析失败，一个文件也不读；每个绑定先数它的文件，多于 128 个即解析失败，这个绑定的文件一个也不读，之后才按第 9 条读字节。数的时候最多枚举到上限再多一项，不先列出整个目录。只解析点了名的绑定时（插件宿主配置插件，`plugin/lifecycle.md` §2）只读那几个绑定目录，绑定数的上限不适用，文件数的上限照样适用。超限的处理同第 9 条：宿主进程装配特性时是启动失败（`KERNEL_HOSTING_005`，消息只带绑定名与上限，不带路径与文件名）；配置隔离运行的插件时按那一步失败处理。文件数的上限是下发给插件的一个绑定最多 64 个属性（第 7 条）的两倍：除了 `type` 文件，64 个属性都放得下，读得进来而下发不了的绑定仍可以给宿主进程里的特性用（与第 9 条两个字节上限和下发上限的关系相同）；绑定数取同一个数，于是解析全部绑定时读进内存的文件内容不超过 128 × 1048576 字节，条目不超过 128 × 128 个。配置来源不受这一条约束。
11. 目录来源里的目录项（2026-11-26 修订，ADR-0311；以前根目录下以 `.` 开头的子目录照样读成绑定，目录名就是绑定名，并计入第 10 条的 128 个：Kubernetes 把 projected volume 直接挂到根目录时，`..data` 与带时间戳的目录都成了绑定）：根目录下不以 `.` 开头的子目录是绑定，绑定名是这个目录项的名字；以 `.` 开头的子目录不是绑定，不读，也不计入，解析全部绑定与只解析点了名的绑定都如此（清单里的绑定名本来不以 `.` 开头，RFC-0002）。一个绑定目录里不以 `.` 开头的文件是属性（第 4 条），以 `.` 开头的文件不读、不计（第 9、10 条），子目录不是属性，也不读。目录项可以是符号链接：指向目录的按目录，指向文件的按文件，名字取目录项自己的名字（不是链接目标的名字），读的是链接最终指向的内容，大小与条目数也按它计。Kubernetes 的两种挂法因此都读得出卷里当前的内容：projected volume 直接挂到根目录时，根目录下是 `..data`（指向带时间戳的目录的符号链接）、带时间戳的 `..<时间>` 目录，以及每个绑定名一个、指向 `..data/<绑定名>` 的符号链接，前两个以 `.` 开头、不是绑定；Secret 卷挂到一个绑定目录时，目录里的 `..data` 与带时间戳的目录是子目录、不是属性，每个属性文件是指向 `..data/<键>` 的符号链接。配置来源不受这一条约束。

框架 Provider 的对照：

| Provider | 绑定（类型） | 主值覆盖 | 属性覆盖 |
| --- | --- | --- | --- |
| `Caching.Redis` | `cache`（`cache:distributed`） | `XiHan:Caching:Redis:Configuration` | `username`、`password` 覆盖连接字符串里的 `user`、`password`（连接时以 StackExchange.Redis 的选项设置，不改写字符串） |
| `Messaging.RabbitMQ` | `queue`（`queue`） | `XiHan:Messaging:RabbitMQ:Configuration` | `username`、`password` 覆盖 AMQP URI 里的用户信息（连接时以 RabbitMQ.Client 的 `UserName`、`Password` 设置，不改写 URI） |
| `Messaging.Redis` | `queue`（`cache:distributed`） | `XiHan:Messaging:Redis:Configuration` | `username`、`password` 覆盖连接字符串里的 `user`、`password`（同 `Caching.Redis`） |
| `Messaging.Kafka` | `stream`（`stream`） | `XiHan:Messaging:Kafka:BootstrapServers` | `security.protocol`、`sasl.mechanism`、`sasl.username`、`sasl.password` 覆盖 `XiHan:Messaging:Kafka:Properties` 里的同名键（只认这四项，其余绑定属性不透传给 librdkafka） |
| `Configuration.Nacos` | `nacos`（`configuration:remote`） | `XiHan:Configuration:Nacos:ServerAddresses` | `username`、`password` 覆盖 `Username`、`Password` |
| `ObjectStorage.S3` | `objectstorage`（`blob`） | `XiHan:ObjectStorage:S3:ServiceUrl` | `region`、`accessKey`、`secretKey`、`sessionToken`、`forcePathStyle` 覆盖同名键（空白的属性同样不算给出；`sessionToken` 是 2026-11-24 增补，ADR-0281） |

持久化 Provider（EF Core、SqlSugar）不从配置节读连接，绑定原样交给应用传入特性的配置委托。命名存储实例不读绑定（RFC-0012）。

## 挂载的配置目录

宿主（`Hosting.AspNetCore`、`Hosting.CommandLine`）的 `AddXiHan` 在装配内核之前处理 `XIHAN_CONFIG_PATH` 指向的目录：

1. 只取顶层 `*.json`，跳过以 `.` 开头的条目（ConfigMap 的 `..data` 等）；`appsettings.json` 最先，其余按文件名序数随后，后者覆盖前者。目录不存在或环境变量为空时什么都不加。
2. 这些文件以 `reloadOnChange` 装载，紧接构建器里最后一个 appsettings 文件源（`appsettings.json` 或 `appsettings.{环境}.json`，按文件名认，不区分大小写）插入。默认构建器的配置源因此从低到高是：`appsettings.json` → `appsettings.{环境}.json` → 挂载目录里的文件 → 用户机密（仅开发环境）→ 环境变量 → 命令行参数 → 应用自己添加的配置源（远程配置、密钥等）；后者覆盖前者。挂载文件覆盖 appsettings，环境变量与命令行覆盖挂载文件——Dockerfile 与 Deployment 以环境变量写的 `XiHan__Kernel__StopTimeoutSeconds` 不会被 ConfigMap 里的同名键改掉。
3. 构建器里没有 appsettings 文件源（应用关掉了默认配置）时追加在末尾，顺序由应用自己组织。
4. 文件列表在启动时确定，运行中新增的文件要重启才装载；已装载文件的内容变化触发重载令牌。

## 产物

| 产物 | 路径 | 说明 |
| --- | --- | --- |
| Dockerfile | `Dockerfile`、`Dockerfile.dockerignore`（BuildKit 读与 Dockerfile 同目录的同名忽略文件） | 多阶段：`sdk:10.0` 发布 → `aspnet:10.0-noble-chiseled`（AOT 时 `runtime-deps:10.0-noble-chiseled` 并在构建阶段装 clang）；构建阶段另外编译就绪探针 `/xihan/healthprobe`，供 Compose 健康检查探测 `/health/ready`（chiseled 镜像里没有 shell 与 curl，见 `app-manifest.md`「就绪探针」）；非 root（`USER $APP_UID`）；Kestrel 端点与停机超时以环境变量写入 |
| Kustomize | `kustomize/*.yaml` | Deployment（探针、宽限、安全上下文、只读根文件系统、绑定与配置挂载）、Service、ConfigMap、HPA（有 `scaling` 时）、PDB（副本大于 1 时）、ServiceAccount + Role + RoleBinding（有 `leader` 时）、`bindings.example.yaml`（Secret 示例，不在 kustomization 里） |
| Compose | `compose.yaml` | 应用服务（`healthcheck` 以就绪探针请求 `/health/ready`）+ 每个绑定一个依赖服务（PostgreSQL、Redis、RabbitMQ、S3 兼容的 RustFS、单节点 KRaft 的 Kafka、standalone 的 Nacos），以 `XiHan__Bindings__<name>__type/value` 注入，依赖服务健康后应用才启动 |
| Aspire | `aspire/XiHanAppHost.g.cs` | `Add<Name>(this IDistributedApplicationBuilder)`：按绑定添加资源并把连接串注入 `XiHan__Bindings__<name>__value` |

## 绑定的依赖服务

每种绑定类型在 Compose 与 Aspire 里生成什么、注入的主值是什么，见 `app-manifest.md`「映射」的类型表；规则：

1. 注入的主值与对应 Provider 读取绑定主值的形式一致：关系库是连接串，Redis 与 Kafka 是 `host:port`（Kafka 即引导地址），RabbitMQ 是 `amqp://` URI，RustFS 与 Nacos 是 `http://` URL（Nacos 地址没有路径时用缺省上下文路径 `/nacos`）。
2. 依赖服务镜像一律固定版本（不写 `latest`，也不省略标签），每个依赖服务都有 `healthcheck`，应用以 `depends_on: condition: service_healthy` 等它们健康。JVM 服务（Kafka、Nacos）另设 `start_period`，启动期内的探测失败不计入重试。
3. Kafka 为单节点 KRaft：同一进程兼任 broker 与 controller，对外监听地址写依赖服务名（`PLAINTEXT://<绑定名>:9092`），Compose 网络里的应用拿到的元数据才指向可达的主机；内部主题的副本数为 1。Nacos 为 standalone（内嵌存储），数据目录挂命名卷。
4. Kustomize 不生成依赖服务：集群里的数据库、缓存、代理与配置中心由部署方提供，每个绑定只生成 Secret 示例（`type` 与 `uri`）与挂载。六种绑定类型一律如此，Kafka（`stream`）与 Nacos（`configuration:remote`）与 PostgreSQL、Redis 一样不在集群里起单节点服务（已定，ADR-0083）：集群里的有状态依赖要按环境定副本、存储类、备份与升级策略，生成器给不出通用的正确答案；单节点的本地联调形态由 Compose 与 Aspire 提供。产物里的名字、标签值与 ConfigMap 的键要是 Kubernetes 接受的，取法见 `app-manifest.md`「映射」（2026-12-19 写明，ADR-0398）。
5. Aspire 有官方集成的类型用集成（PostgreSQL、Redis、RabbitMQ、Kafka），注入资源的连接串并 `WithReference`；没有集成的（RustFS、Nacos）以固定镜像的容器资源运行，注入它的 HTTP 端点。资源名在一个 AppHost 里不能重复，还要是 Aspire 接受的名字，取法见 `app-manifest.md`「映射」（2026-12-19 写明，ADR-0397）。
6. `blob` 的依赖服务是 RustFS（`rustfs/rustfs`，Apache-2.0）：MinIO 社区版已停发镜像，Docker Hub 上的 `minio/minio` 拉取不到（ADR-0086）。替换它的服务必须从公开仓库拉得到固定版本的镜像、以环境变量给出访问密钥、单节点即可启动并有健康端点，并让 S3 Provider 的全部一致性用例通过——条件写入（`If-None-Match: *`，含分片完成）、范围读取、批量删除、列举、分片上传（同一编号重传覆盖、不合法的分片清单被拒绝）与预签名；只靠先 HEAD 再写的服务（不认条件写入）不合格，因为并发的不覆盖写入会静默覆盖，S3 Provider 的条件写入探测也会拒绝它：启动时探明即启动失败，之后才探明的不覆盖写入一律报错（RFC-0012「S3 的条件写入探测」，ADR-0089、ADR-0090）。应用连它时要配置探测桶 `XiHan:ObjectStorage:S3:HealthBucket`（RustFS 不自动建桶，同时开 `EnsureBuckets` 或先建桶：探测桶不存在、凭据被拒都让应用启动失败，只有 RustFS 还没就绪、连不上时应用照常启动并在后台重试，2026-11-02 修订，ADR-0093）。

## 命令

`xihan pack [--manifest <path>] [--output <dir>] [--only dockerfile,kustomize,compose,aspire]`。默认清单 `./xihan.app.json`，默认输出清单所在目录下的 `deploy/`。成功时逐行输出写出的文件（相对输出目录），退出码 0；清单不存在 → `CLI_NOTFOUND_001`（3），不合法 → `CLI_VALIDATION_001`（2，`detail` 列出全部问题）。

`xihan graph` / `pipeline` / `operations` / `invoke` 转发给应用自己的命令行宿主（`dotnet run --project <project> -- <command> …`），项目取 `--project`，否则取当前目录 `xihan.app.json` 的 `project`，否则交给 `dotnet run` 自己找。

## 工具链：编码助手的知识库服务

`xihan mcp [--path <项目目录>] [--locale <区域>]` 以 stdio 提供框架离线知识库的 MCP 服务（服务名 `xihan-framework`，协议与传输同 `spec/protocol/mcp.md` 的 stdio 传输），供编码助手按工具版本查证框架。

- 数据随工具构建、与工具版本一致：包（包 ID、环层、说明、框架包 / 第三方包 / 共享框架依赖）与全部公开特性的清单（RFC-0002 的字段）、各包 Options 读取的配置键（完整路径、类型、缺省值、必填、上下限或枚举取值），以及文档站、RFC 与约定、各包 README 的全文。参考实现以测试核对清单与配置键与代码一致。
- 三个只读 tool：`xihan_framework_info`（输入 `name`：包 ID、短名、清单 ID、特性类型名或能力 ID；不给时列出全部包；能力 ID 给出提供者与依赖方）、`xihan_framework_config`（输入 `query`：配置节含子节、完整键路径、包、Options 类名或文字；不给时列出全部配置节；输出含按缺省值写出的 appsettings 片段）、`xihan_framework_search`（输入 `query` 与 `limit` 1–50，或 `page` 取一页全文）。输出是结构化 JSON。
- 查不到为 tool 结果 `isError`，文本 `CLI_NOTFOUND_003: <文案>`，文案带最接近的候选；检索参数不合法为 `CLI_VALIDATION_004`。tool 的标题与描述按 `--locale` 本地化。
- `--path`（缺省当前目录）所在项目引用的 `XiHan.Framework.*` 版本与工具不同时，在 stderr 与服务端 `instructions` 里提示改用 `dnx XiHan.Framework.Cli@<项目版本> --yes -- mcp`；stdout 只有协议消息。

`xihan setup --client <claude|cursor|vscode|codex> [--mode mcp|skill|both] [--pin <版本>] [--path <目录>] [--dry-run] [--check]` 把上述服务写进编码助手的项目配置：服务名 `xihan-framework`，命令 `dnx XiHan.Framework.Cli@<版本> --yes -- mcp`（Windows 上的 Claude Code 写成 `cmd /c dnx …`）。

| `--client` | 写入 | 技能（`--mode` 为 `skill` / `both`） |
| --- | --- | --- |
| `claude` | `.mcp.json` 的 `mcpServers` | `.claude/skills/xihan-framework/SKILL.md` |
| `cursor` | `.cursor/mcp.json` 的 `mcpServers` | `.agents/skills/xihan-framework/SKILL.md` |
| `vscode` | `.vscode/mcp.json` 的 `servers`，项带 `"type": "stdio"` | 同上 |
| `codex` | 不写文件，输出 `~/.codex/config.toml` 的 `[mcp_servers.xihan-framework]` 片段 | 同上 |

- 版本取 `--pin`，否则取项目引用的 `XiHan.Framework.*` 版本（项目文件与 `.props` 里的 `PackageReference` / `PackageVersion`，取引用最多的），再否则取工具版本；项目根是 `--path`（缺省当前目录）向上的 git 根，否则第一个含解决方案或项目文件的目录，找不到为 `CLI_NOTFOUND_004`。
- 幂等：JSON 配置只替换本服务一项，其余服务与顶层键原样保留；要合并的任何一份配置不是合法 JSON 对象（含注释的 JSONC 也算；不是合法 UTF-8 的文件也算，按严格的 UTF-8 解码、不换成 U+FFFD，2026-11-26 写明，ADR-0312）时一个文件都不写，`CLI_VALIDATION_006`。`--client` / `--mode` 不认识为 `CLI_VALIDATION_005`（用法错误）。
- `--dry-run` 只输出要写的内容；`--check` 核对配置与技能是否与本次规划一致，不一致为 `CLI_CONFLICT_001`，`detail` 列出各项。

## 错误码

见 `conventions/error-codes.md` 中 `CLI_*`；绑定目录超过大小或条目数的上限是 `KERNEL_HOSTING_005`（「资源绑定与配置节」第 9、10 条）。
