# 应用清单 `xihan.app.json`

> 规范性。参考实现：`XiHan.Framework.Cli`（`xihan pack`）。Schema：`app.schema.json`。

## 字段

| 字段 | 必填 | 默认 | 约束 |
| --- | --- | --- | --- |
| `name` | 是 | — | `^[a-z][a-z0-9-]{0,62}$`，不以 `-` 结尾 |
| `project` | 是 | — | 相对清单所在目录的项目文件，必须存在 |
| `profile` | 否 | `standard` | `minimal` / `standard` / `full`，信息性（写进标签） |
| `build.context` | 否 | `.` | Docker 构建上下文，相对清单所在目录，必须存在；Dockerfile 里的项目路径与 Compose 的 `context` / `dockerfile` 都相对它 |
| `image.repository` | 否 | `name` | 镜像仓库（可含注册表前缀） |
| `image.tag` | 否 | `latest` | 镜像标签 |
| `image.aot` | 否 | `false` | 为真时 Native AOT 发布，运行镜像为 `runtime-deps` |
| `ports.http` | 否 | `8080` | 1–65535 |
| `ports.grpc` | 否 | — | 1–65535，且不等于 `http`；有值时暴露 h2c 端点 |
| `bindings.<name>.type` | 是（有绑定时） | — | `connection:relational` / `cache:distributed` / `queue` / `blob` / `stream` / `configuration:remote` |
| `bindings.<name>.secret` | 否 | `<app>-<name>`（Kubernetes 不接受时改写，见「映射」） | k8s Secret 名，DNS 标签（文法同 `name`） |
| `config.mountPath` | 否 | `/etc/xihan` | 绝对路径 |
| `config.files` | 否 | `[]` | 文件名（无目录分隔符），存在时内容进 ConfigMap，否则为 `{}`。ConfigMap 不加密、读得到它的人多，JSON 文件里有带值的凭据键（名字按 RFC-0014「选项里的凭据」，外加 `ConnectionStrings` 节）时 `pack` 生成 kustomize 失败 `CLI_VALIDATION_007`，列出文件与键的路径、不带值；凭据走绑定的 Secret 或环境变量（2026-11-13 修订，ADR-0222） |
| `probes.startupSeconds` | 否 | `60` | ≥ `periodSeconds` |
| `probes.periodSeconds` | 否 | `10` | ≥ 1 |
| `probes.timeoutSeconds` | 否 | `2` | ≥ 1 |
| `shutdown.graceSeconds` | 否 | `30` | ≥ 1 |
| `resources.requests` / `limits` | 否 | — | `cpu`、`memory` 为 k8s 数量（`500m`、`512Mi`） |
| `replicas` | 否 | `1` | ≥ 1 |
| `scaling.min` / `max` / `cpuPercent` | 否 | — | `min` ≥ 1，`max` ≥ `min`，`cpuPercent` 1–100；有值时生成 HPA |
| `leader.lease` | 否 | — | DNS 标签（文法同 `name`）；有值时生成 Lease 的 RBAC |
| `environment` | 否 | `{}` | 环境变量，键 `^[A-Za-z_][A-Za-z0-9_]*$` |

绑定名与 `environment` 的键都区分大小写；绑定名 `^[a-z][a-z0-9-]*$`。

### Schema 之外的约束

`app.schema.json` 核对的是单个字段的形状，上表里它表达得了的约束都已写进去（2026-11-24 修订，ADR-0276；以前 Schema 比上表宽：`name` 只写了 `^[a-z][a-z0-9-]{0,62}$`，没有「不以 `-` 结尾」，`bindings.<name>.secret` 与 `leader.lease` 用的是同一个正则，以 `-` 结尾的名字过得了 Schema，`xihan pack` 才拒绝）。三处的 DNS 标签在 Schema 里是 `^[a-z]([a-z0-9-]{0,61}[a-z0-9])?$`，与「`^[a-z][a-z0-9-]{0,62}$`，不以 `-` 结尾」等价；`bindings.<name>.secret` 与 `leader.lease` 是 DNS 标签同日写明，参考实现一直这样核对。

下面这些 JSON Schema 表达不了（两个成员之间的比较、连同缺省值的比较、文件系统与文件内容），过了 Schema 的清单仍要由 `xihan pack` 读取时核对，不合即 `CLI_VALIDATION_001`：

- `project` 指向的项目文件与 `build.context` 指向的目录存在。
- `ports.grpc` 不等于 `ports.http`；没写 `http` 时与缺省的 `8080` 比。
- `probes.startupSeconds` 不小于 `probes.periodSeconds`；没写的一边取缺省值（`{"periodSeconds": 120}` 因此不合法）。
- `scaling.max` 不小于 `scaling.min`。
- `config.files` 里的 JSON 文件不带有值的凭据键（上表，`CLI_VALIDATION_007`）。

XiHan.Framework 的架构测试 `SpecSchemaTests` 为上表的每一行备了 Schema 必须拒绝的例子，也备了这几条 Schema 放行、要靠读取核对的例子。

## 映射

| 清单 | Dockerfile | Kustomize | Compose | Aspire |
| --- | --- | --- | --- | --- |
| `ports` | `ENV Kestrel__Endpoints__Http__Url`（gRPC 另加 `Protocols=Http2`）、`EXPOSE` | 容器端口 `http` / `grpc`，Service 同名端口 | `ports` | `WithHttpEndpoint` |
| `shutdown.graceSeconds` | `ENV XiHan__Kernel__StopTimeoutSeconds` | 同左 + `terminationGracePeriodSeconds = graceSeconds + 5` | `stop_grace_period` | — |
| `probes` | 构建阶段编译就绪探针（见下文） | startup（`failureThreshold = ⌈startup / period⌉`）、readiness、liveness | `healthcheck`：就绪探针请求 `/health/ready`，`interval` = `periodSeconds`、`timeout` = `timeoutSeconds`、`start_period` = `startupSeconds` | — |
| `bindings` | — | Secret 挂载 `/bindings/<name>`（`type`、`uri` 两个键；示例另以注释列出该类型的凭据属性），`SERVICE_BINDING_ROOT=/bindings` | 依赖服务 + `XiHan__Bindings__<name>__type/value`（`blob` 另加凭据属性，见下文） | 资源 + `WithEnvironment("XiHan__Bindings__<name>__value", 资源)`（`blob` 另加凭据属性，见下文） |
| `config` | — | ConfigMap 挂载 `mountPath`，`XIHAN_CONFIG_PATH`，`DOTNET_USE_POLLING_FILE_WATCHER=1`（ConfigMap 以符号链接切换更新，须轮询监视）；宿主把目录里的文件插在 `appsettings.{环境}.json` 之后、环境变量之前（RFC-0016「挂载的配置目录」） | — | — |
| `resources` | — | `resources` | — | — |
| `replicas` / `scaling` | — | `replicas`（有 `scaling` 时取 `min`）、HPA、PDB（副本 > 1） | — | `WithReplicas` |
| `leader.lease` | — | ServiceAccount、Role（leases）、RoleBinding，`XiHan__Scheduling__Kubernetes__Lease`，`XIHAN_POD_NAME`、`POD_NAMESPACE`（Pod 字段） | — | — |
| `environment` | — | `env` | `environment` | `WithEnvironment` |

绑定类型在 Compose 与 Aspire 里的对应（依赖服务的健康检查：PostgreSQL `pg_isready`、Redis `redis-cli ping`、RabbitMQ `rabbitmq-diagnostics -q ping`、RustFS `curl -fs http://localhost:9000/health`、Kafka `kafka-broker-api-versions.sh --bootstrap-server localhost:9092`、Nacos `curl -fs http://localhost:8848/nacos/v3/admin/core/state/readiness`；Kafka 与 Nacos 另设 `start_period` 30 秒与 60 秒）：

| 类型 | Compose 镜像 | `value` | Aspire |
| --- | --- | --- | --- |
| `connection:relational` | `postgres:19-alpine`（数据卷 `<name>-data:/var/lib/postgresql`，数据在其下按大版本分目录） | `Host=<name>;Port=5432;Database=<app>;Username=xihan;Password=xihan` | `AddPostgres(<name>).AddDatabase(<name>-database, <app>)` |
| `cache:distributed` | `redis:8-alpine` | `<name>:6379` | `AddRedis(<name>)` |
| `queue` | `rabbitmq:4-alpine` | `amqp://guest:guest@<name>:5672` | `AddRabbitMQ(<name>)` |
| `blob` | `rustfs/rustfs:1.0.7`（S3 兼容，数据卷 `<name>-data:/data`） | `http://<name>:9000` | `AddContainer(<name>, "rustfs/rustfs", "1.0.7")`，注入 `GetEndpoint("api")` |
| `stream` | `apache/kafka:4.4.0`（单节点 KRaft，`KAFKA_ADVERTISED_LISTENERS=PLAINTEXT://<name>:9092`） | `<name>:9092` | `AddKafka(<name>)` |
| `configuration:remote` | `nacos/nacos-server:v3.3.1`（`MODE=standalone`，鉴权全关：`NACOS_AUTH_ENABLE`、`NACOS_AUTH_ADMIN_ENABLE`、`NACOS_AUTH_CONSOLE_ENABLE` 都为 `false`；镜像启动必需的 `NACOS_AUTH_TOKEN=eGloYW4tbG9jYWwtbmFjb3MtYXV0aC10b2tlbi0wMTIzNDU2Nzg5`、`NACOS_AUTH_IDENTITY_KEY=xihan`、`NACOS_AUTH_IDENTITY_VALUE=xihan`；数据卷 `<name>-data:/home/nacos/data`） | `http://<name>:8848` | `AddContainer(<name>, "nacos/nacos-server", "v3.3.1")`，同样的环境变量，注入 `GetEndpoint("http")` |

Aspire 的资源名在一个 AppHost 里不分大小写不能重复（2026-12-19 修订，ADR-0397；以前写的是 `AddPostgres(<name>).AddDatabase(<app>)`，数据库资源与应用项目都叫 `<app>`，有这种绑定的 AppHost 一启动就失败）：

- 应用项目的资源名是 `<app>`，绑定的资源名是 `<name>`；两者相同时应用保留名字，绑定的资源按下面的办法改名。
- `connection:relational` 的数据库是服务器之外的又一个资源，名为 `<name>-database`；库名另外给出，仍是 `<app>`，注入的连接串不变。
- Aspire 的资源名不许有连续的 `-`、不许以 `-` 结尾，最长 64 个字符；清单比它宽，绑定名三条都不限，应用名不限连续的 `-`。不合的名字要改写（2026-12-19 写明，ADR-0397；以前原样使用，AppHost 一启动就失败）：连续的 `-` 并成一个，结尾的去掉，超长的从末尾截短，截口落在 `-` 上时把它也去掉。例如绑定 `db--main` 的资源叫 `db-main`，数据库叫 `db-main-database`。
- `connection:relational`、`cache:distributed` 与 `queue` 的绑定资源名最长 55 个字符：Aspire 另为它们建名为 `<资源名>-password` 的参数，它受同样的 64 个字符限制。
- 要用的名字已被占用时在后面加 `-2`，还重复就加 `-3`，依此类推；加上数字超长的，截短数字前面的部分。
- 取名的先后：能原样用的绑定名先占住；应用名能原样用就用，不能的改写成没被占用的；其余按绑定名的序数次序逐个取，每个绑定先取自己的、再取数据库的。同一份清单每次得到同样的名字。
- 应用读的环境变量仍按绑定名，是 `XiHan__Bindings__<name>__…`，不受资源改名影响；`WithReference` 另外注入的 `ConnectionStrings__<资源名>` 跟着资源名变，框架不读它。

Kustomize 产物里的名字、标签值与 ConfigMap 的键，Kubernetes 的限制都比清单严（2026-12-19 写明，ADR-0398；以前原样使用，`kubectl apply` 拒绝这样的产物）。合限制的原样用，不合的改写；Deployment、`bindings.example.yaml` 与 ConfigMap 用同一份结果：

- 卷名是 `binding-<name>`，最长 63 个字符；缺省的 Secret 名是 `<app>-<name>`，最长 253 个字符（Secret 名的上限，不是字段表里 `secret` 的 63 个）。两者都不许以 `-` 结尾，连续的 `-` 是合法的。不合的去掉结尾的 `-`，超长的从末尾截短，截口落在 `-` 上时把它也去掉。例如应用 `orders` 的绑定 `db-`，卷叫 `binding-db`，Secret 叫 `orders-db`。清单写明的 `secret` 不改写，挂载目录始终是 `/bindings/<name>`。
- 标签 `app.kubernetes.io/version` 的值是 `image.tag`。标签值最长 63 个字符，只许字母、数字与 `-`、`_`、`.`，首尾是字母或数字，也可以为空。不合的依次改写：每个不许的字符换成一个 `-`，去掉开头的 `-`、`_`、`.`，截到前 63 个字符，再去掉结尾的这三种符号。镜像引用与 kustomization 的 `newTag` 仍是完整的 `image.tag`；选择器不用这个标签。
- ConfigMap 的键是 `config.files` 的文件名。键最长 253 个字符，只许字母、数字与 `-`、`_`、`.`。不合的把每一段连续的不许的字符换成一个 `-`，超长的截短，截口的处理同上。只要有一个键改写过，Deployment 的配置卷就用 `items` 列出全部文件，把每个键映射回原来的文件名：容器里的文件名与清单一致，宿主按文件名排的先后（RFC-0016「挂载的配置目录」）不变；都没有改写时不写 `items`。以 `..` 开头的文件名不在此列，Kubernetes 的键与挂载路径都不许，宿主也跳过以 `.` 开头的文件。
- 卷名、Secret 名与键各自不能重复。能原样用的名字与清单写明的 `secret` 先占住，改写的按绑定名或文件名的序数次序逐个取；要用的名字已被占用时加 `-2`，还重复就加 `-3`，依此类推，加上数字超长的截短数字前面的部分。同一份清单每次得到同样的结果。

依赖服务的镜像在 2026-12-03 升级（ADR-0373；以前是 `postgres:17-alpine` 且数据卷挂在 `/var/lib/postgresql/data`、`redis:7-alpine`、`rustfs/rustfs:1.0.4`、`apache/kafka:4.1.0`、`nacos/nacos-server:v2.5.1`）。PostgreSQL 18 起的官方镜像拒绝在 `/var/lib/postgresql/data` 下找到旧数据时启动，已有的数据卷要先导出、换镜像后再导入。Nacos 同日再升到 3.x（ADR-0374；ADR-0373 时停在 `v2.5.5`，健康检查是 `/nacos/v1/console/health/readiness`、只设 `MODE`）：`Configuration.Nacos` 已能用 3.x 的 v3 客户端接口（RFC-0014「Nacos Provider」）；3.3 缺省开启鉴权、镜像不设 `NACOS_AUTH_TOKEN` 与 `NACOS_AUTH_IDENTITY_KEY` / `VALUE` 就退出，所以三个鉴权开关显式关掉，令牌与身份键值取本地联调的固定值（令牌只是服务端签名用的密钥，鉴权关掉后不签发也不校验，不注入应用）。

Compose 与 Aspire 注入的凭据属性（RFC-0016「资源绑定与配置节」，属性覆盖 Provider 配置节里的同类键）：`blob` 的 RustFS 以 `RUSTFS_ACCESS_KEY=xihan`、`RUSTFS_SECRET_KEY=xihanxihan` 启动，应用得到 `XiHan__Bindings__<name>__accessKey=xihan` 与 `XiHan__Bindings__<name>__secretKey=xihanxihan`；其余类型的凭据已在主值里（PostgreSQL 连接串、AMQP URI 的 `guest:guest`，Aspire 的集成资源连接串自带凭据）或依赖服务未开认证（Redis、Kafka、Nacos），不另注入。这些是本地联调的固定值，部署环境的凭据放在 Kustomize 绑定 Secret 里：`bindings.example.yaml` 为每个绑定写出 `type`、`uri`，并以注释列出该类型可选的凭据键——`cache:distributed`、`queue`、`configuration:remote` 为 `username`、`password`，`blob` 为 `accessKey`、`secretKey`、`sessionToken`（2026-11-25 写明，ADR-0294；以前样板没有列出 ADR-0281 新增的绑定属性 `sessionToken`），`stream` 为 `security.protocol`、`sasl.mechanism`、`sasl.username`、`sasl.password`；`connection:relational` 的凭据在连接串里，没有单独的键。

## 就绪探针

Compose 的 `healthcheck` 在容器内执行，而 chiseled 运行镜像（`aspnet` 与 `runtime-deps`）里没有 shell、`curl`、`wget`，`runtime-deps` 里连 `dotnet` 也没有，镜像自带的工具探测不了 `/health/ready`。Dockerfile 因此在构建阶段从内联的源码编译一个就绪探针，复制进运行镜像：

- 位置 `/xihan/healthprobe`：`image.aot` 为真时是 Native AOT 的原生可执行文件 `XiHanHealthProbe`，否则是框架依赖的 `XiHanHealthProbe.dll`，以 `dotnet` 运行。
- 用法 `XiHanHealthProbe <端口> <路径>`：向 `127.0.0.1:<端口><路径>` 发一次 HTTP/1.1 `GET`，状态码 2xx 退出 0；其余状态、连接失败或 10 秒内没有应答退出 1，参数不合法退出 2。
- Compose 以 `ports.http` 与 `/health/ready` 调用它。Kubernetes 用 `httpGet` 探针，不使用它。

## 安全基线

容器以非 root 运行（`USER $APP_UID`，`runAsNonRoot`），`allowPrivilegeEscalation: false`，丢弃全部能力，`seccompProfile: RuntimeDefault`，根文件系统只读（`/tmp` 为 emptyDir）。
