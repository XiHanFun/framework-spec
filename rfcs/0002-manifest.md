# RFC-0002 清单

> 状态：已采纳（2026-10-27 修订：健康项的实现义务；2026-11-01 修订：被顶替的节点登记与能力选择无关的服务；2026-11-01 修订：配置节可带子节；2026-11-01 修订：手写清单，`[Capability]` 生成器顺延；2026-11-01 修订：插件声明的权限码由宿主登记；2026-11-01 修订：选中区分被要求与兜底选出；2026-11-01 修订：插件里只有 Wasm 插件能贡献中间件，其他隔离级别写了 `contributes.pipeline` 在发现时被拒；2026-11-04 修订：探针抛出时 `reason` 只写异常类型；2026-11-16 修订：读取清单时成员名区分大小写、不收 `null`，接口版本只在依赖里带 `^`；同日再修订：.NET 的读取改为严格、重复成员与空 `activation` 不合法、写出的清单可再读；同日第三次修订：读取的检查顺序、错误的参数与写出的排版；2026-11-19 修订：Schema 去掉 `provides` / `requires` 的 `uniqueItems`，与第 3、4 步一致；2026-11-24 修订：`contributes.operations[]` 的操作 ID 不超过 128 个字符，Schema 补 `maxLength`；同日再修订：`onEvent:` 的模式可以带下划线，与主题文法一致；2026-11-25 写明：`bindings[].required` 对插件宿主同样有效；同日修订：装配特性的绑定核对与插件宿主同一套规则；2026-11-30 修订：新增可选成员 `nodeRoles` 与「节点角色」一节，节点按 `XiHan:Hosting:Roles` 只启动角色相交的特性，插件清单不得声明；2026-12-01 写明：`worker` 的效果加上工作流的到期书签轮询，发件箱的投递循环不归 `worker`） | 日期：2026-10-21 | 对应 ADR：0002、0006、0030（健康项）、0075（被顶替的节点、配置节的子节、生成器顺延）、0080（插件声明的权限码）、0082（被要求的选中）、0092（插件的中间件贡献）、0115、0233（读取的严格性）、0235、0236、0242（Schema 与读取步骤一致）、0276（操作 ID 的上限、激活事件的主题）、0292（插件宿主核对必需的绑定）、0301（装配特性的绑定核对）、0370（节点角色） | 参考实现：`XiHan.Framework.Kernel.Capabilities.CapabilityResolver`、`XiHan.Framework.Kernel.Hosting.PeriodicHealthContributor`、`XiHan.Framework.Kernel.Hosting.NodeRoles` | 一致性档：`core`、`host`

## 摘要

每个能力包、Provider、插件、宿主、协议适配器带一份 `xihan.manifest.json`，声明身份、提供与依赖的能力、资源绑定、贡献点、激活事件与权限。清单是装配的事实源；.NET 实现在特性的 `Manifest` 属性里手写清单，`[Capability]` 清单生成器顺延（见下文「与 .NET 的映射」）。Schema 见 `spec/manifest/manifest.schema.json`。

## 字段

| 字段 | 必填 | 含义 |
| --- | --- | --- |
| `id` | 是 | `xihan.<领域>.<名称>` |
| `package` | 否 | 所属包 ID |
| `version` | 是 | SemVer |
| `primitives` | 是 | 依赖的原语层大版本 |
| `stability` | 是 | 五级稳定性 |
| `kind` | 是 | `capability` / `provider` / `plugin` / `host` / `protocol` |
| `role` | 否 | `provider`（默认）或 `default`：无显式 Provider 时被选中 |
| `isolation` | 插件必填 | `in-process` / `wasm` / `out-of-process` |
| `provides` | 否 | 提供的能力及接口版本 |
| `requires` | 否 | 依赖的能力、版本范围、是否可选 |
| `bindings` | 否 | 需要宿主注入的资源：每项 `name`、`type` 与 `required`（缺省 `true`）。宿主装配特性、配置隔离运行的插件与加载进程内插件按同一套规则核对（RFC-0016「资源绑定与配置节」第 8 条、`plugin/lifecycle.md` §2）：必需的绑定解析不出（两种来源都没给，或只给了类型、没有主值也没有属性），或来源声明的类型与清单不同（必需与可选都核对），装配特性即启动失败（`KERNEL_HOSTING_001`），插件即配置失败，进程内插件即加载失败；可选的解析不出照常（2026-11-25 写明，ADR-0292，以前插件宿主不看 `required`；同日修订，ADR-0301，以前装配特性时只给了类型的必需绑定算给出、可选的绑定不核对类型） |
| `contributes` | 否 | 管道中间件（`contributes.pipeline`；插件里只有 `isolation: wasm` 的能贡献，进程外与进程内插件写了非空的 `contributes.pipeline` 由宿主在发现或加载时拒绝，`PLUGINS_VALIDATION_001`，不静默忽略，见 `plugin/lifecycle.md` §1、RFC-0017、RFC-0018）、操作、配置节与 Schema、权限码（`contributes.permissions`，权限码文法同 RFC-0008，不重复；插件的由宿主替它登记，见 `plugin/invocation.md` §1）、健康项；配置节 `contributes.config.section` 是领域节 `XiHan:<领域>`，可再带一层或多层子节（如 `XiHan:Caching:Redis`），文法与写法见下文「配置节」 |
| `activation` | 否 | 激活事件，默认 `onStartup` |
| `nodeRoles` | 否 | 特性需要的节点角色：缺省不限，在每个节点上启动；写了就只在本节点角色与它相交的节点上启动，插件不得声明（2026-11-30 新增，ADR-0370），见下文「节点角色」 |
| `permissions` | 插件 | 所需权限，宿主配置授予 |
| `entry` | 否 | 入口类型 |

## 解析规则

1. 收集：引用的程序集内嵌清单 + 插件目录中的清单文件。
2. 校验：`primitives` 与当前原语层大版本相同、`id` 唯一。读取按下面的顺序逐项执行，每一步只报第一处问题，各语言报出同一个错误（2026-11-16 修订，ADR-0233、ADR-0235、ADR-0236）；错误码都是 `KERNEL_CAPABILITY_006`：
   1. JSON 文本：过 RFC-0001「JSON 文本」的共同检查。不是 JSON 时为 `kernel.manifest.invalid_json`，`reason` 为 `$`；任何一层有重复成员时同一个键，`reason` 为第一处重复的路径。`Read` 按原样检查文本，开头的 BOM 是语法错误；`ReadFile` 按 UTF-8 读文件、跳过开头的 UTF-8 BOM，不是合法 UTF-8 时同样是 `invalid_json`，文件不存在为 `kernel.manifest.file_missing`（参数 `path`）。
   2. 根是字面量 `null`：`kernel.manifest.empty`，没有参数。
   3. 形状：按 Schema 逐项核对，第一处问题为 `kernel.manifest.invalid`，`reason` 是该处的路径，写法同 RFC-0011 规则 2；根不是对象时为 `$`。
      - 对象的成员按在文本里出现的顺序核对，每个成员依次查：Schema 之外的成员（成员名区分大小写，`"ID"` 不是 `"id"`）→ `null`（可选成员缺失表示没有，写成 `null` 不合法，数组项同样）→ 类型 → 取值，对象与数组进到里面再查，数组项按下标顺序。
      - 一个对象的成员都查完后，按 Schema 里 `required` 的顺序查缺少的成员，路径是缺少的成员本身，如 `$.provides[0].version`。
      - 文法照 Schema 的 `pattern` 按整串匹配（RFC-0001「文法的匹配」）；枚举只认小写名，区分大小写。
      - 接口版本（`primitives`、`provides[].version`、`requires[].version`）是不带前导零的十进制正整数，不超过 2147483647；只有 `requires[].version` 可以带一个 `^`（RFC-0001「清单」）。
      - `contributes.pipeline[].middleware` 至少一个字符，`stage` 是 11 个阶段的小写名之一；`contributes.health[]` 符合 `^[a-z][a-z0-9.-]*$`；`contributes.operations[]` 符合操作 ID 文法（RFC-0011），含不超过 128 个字符这一条（2026-11-24 写明，ADR-0276；.NET 的读取一直这样判，Schema 以前没有写 `maxLength`，各语言 SDK 照 Schema 不设上限）。
      - `activation` 至少一项，空数组不合法，缺省才是 `["onStartup"]`。每一项是 `onStartup`、`onOperation:<模式>` 或 `onEvent:<模式>`，模式至少一个字符：`onOperation:` 的模式由操作 ID 的字符加通配 `*` 组成（`[a-z0-9.*-]`），`onEvent:` 的模式由主题的字符加 `*` 组成（`[a-z0-9._*-]`）。`onEvent:` 的模式可以带下划线（2026-11-24 修订，ADR-0276；以前与 `onOperation:` 同为 `[a-z0-9.*-]`，主题文法（RFC-0009）允许的 `order_events` 这样的主题写不进激活事件，清单在读取时被拒）；`onOperation:` 的模式不变，操作 ID 里没有下划线。
      - `contributes.permissions` 的项不得重复，路径是第二次出现的项；`provides` 与 `requires` 的重复交给下一步。
      - `nodeRoles` 至少一项，空数组不合法（不限角色就不写）；每一项是节点角色名（`^[a-z][a-z0-9-]*$`，不超过 64 个字符，见「节点角色」），项不得重复，路径是第二次出现的项（2026-11-30 新增，ADR-0370）。
   4. 跨字段约束（`Manifest.Validate`），按这个顺序：插件没有 `isolation` 为 `primitives.manifest.isolation_required`；非插件写了 `isolation` 或 `permissions` 为 `primitives.manifest.isolation_not_allowed`；`provides` 的能力 ID 重复为 `primitives.manifest.duplicate_provides`；`requires` 的能力 ID 重复为 `primitives.manifest.duplicate_requires`；`bindings` 的名字重复为 `primitives.manifest.duplicate_bindings`；插件写了 `nodeRoles` 为 `primitives.manifest.node_roles_not_allowed`（2026-11-30 新增，ADR-0370；排在已有约束之后，以前的清单报出的错误不变）。参数都只有 `id`（清单 ID）。
   - 以前（ADR-0235）`reason` 是 .NET 解析器或参数异常的英文消息，各语言写不出同样的文本；`contributes.health` 的文法与中间件名非空 .NET 也没有核对，Schema 里中间件名没有写 `minLength`。
   - 写出见下文「写出」。宿主核对插件握手里的清单按字段比较，不比较文本。
3. 求解：按能力 ID 与版本范围求解；同一能力多个候选时，`XiHan:Providers:<能力ID>` 指定 → 唯一的 `role: provider` 候选 → 唯一的 `role: default` 候选 → 否则失败并列出候选（`KERNEL_CAPABILITY_004`）。没有被任何人依赖的能力按同一规则选出提供者。
4. 选中结果回填到节点：每个节点知道自己被选中提供哪些能力（`SelectedCapabilities`），只为被选中的能力注册服务与中间件；声明了能力却一个都没被选中的节点（被顶替的 default）不装配、不启动，图里标为 `shadowed`。特性另有与能力选择无关的服务（如对象存储的命名实例 Provider，RFC-0012）时实现 `IShadowAwareFeature`：被顶替时内核在同一位置改调它的 `ConfigureShadowed`，只登记那些服务——不注册能力契约，不贡献中间件、操作与权限码，不核对绑定，也不启动。节点还知道每项选中是不是被要求的（`IsRequestedFor`，2026-11-01 修订，ADR-0082）：有清单依赖这项能力（必需或可选，且解析到了提供者），或 `XiHan:Providers:<能力ID>` / 代码的 `UseProvider` 指定了提供者，就是被要求的；没人依赖、也没人指定，只按上一条末句选出的，是兜底选出。兜底选出照样算选中（`SelectedCapabilities`、图谱不变），特性可以据此只为被要求的能力承担跨能力的一致性约束（如 RFC-0012 缺省存储的同一存储规则）。
5. 排序：拓扑排序；循环报 `KERNEL_CAPABILITY_002`，缺失报 `KERNEL_CAPABILITY_001`，版本冲突报 `KERNEL_CAPABILITY_003`，报错必须列出冲突双方。
6. 可选依赖缺失不阻止启动，对应特性进入 `Degraded`。
7. 输出已解析图；`xihan graph` 与启动日志打印同一份。

## 写出

`ManifestReader.Write`（各语言同名的写出函数）的排版是规范的一部分，各语言逐字相同（2026-11-16 修订，ADR-0236）。以前只要求再读得到同一份清单：.NET 在 Windows 上写出 CRLF，并按 System.Text.Json 的缺省编码把非 ASCII 字符与 `"`、`+` 写成 `\uXXXX`。

- 两个空格缩进，换行只用 LF，末尾不换行；成员名与值之间是 `: `。
- 空数组写 `[]`，非空数组每项一行。
- 成员按下面的顺序。带 `?` 的没有值时不写，其余总写：
  - `$schema`（固定为 `https://spec.xihanfun.com/manifest/v1.json`）、`id`、`package?`、`version`、`primitives`、`stability`、`kind`、`role`（缺省写 `provider`）、`isolation?`。
  - `provides`（每项 `id`、`version`）、`requires`（每项 `id`、`version`、`optional`）、`bindings`（每项 `name`、`type`、`required`）。
  - `contributes`：`pipeline`（每项 `middleware`、`stage`、`before`、`after`）、`operations`、`config?`（`section`、`schema?`）、`permissions`、`health`。
  - `activation`（缺省写 `["onStartup"]`）、`nodeRoles?`（没有声明时不写，2026-11-30 新增，ADR-0370：读取不收空数组，没有它的清单写出的文本不变）、`permissions`、`entry?`。
- 接口版本写成不带 `^` 的十进制文本，枚举写小写名。
- 字符串按 RFC-0010「模板」的 JSON 字符串写法转义：只转义 `"`、`\`、控制字符与孤立的代理项。

向量 `conformance/vectors/manifest/manifests.json`：合法清单的 `written` 是读出后再写出的全文，不合法清单的 `error` 是逐字的错误码、消息键与参数。

## 配置节

`contributes.config.section` 的文法（2026-11-01 修订，ADR-0075；此前只许领域节）：

```text
Section    = "XiHan" ":" Domain *( ":" Segment )
Domain     = PascalWord        ; 术语表的领域词（Schema 只校验形式）
Segment    = PascalWord        ; 子节，层数不限
PascalWord = %x41-5A *( ALPHA / DIGIT )
```

正则 `^XiHan:[A-Z][A-Za-z0-9]*(:[A-Z][A-Za-z0-9]*)*$`。`IConfiguration` 的键不区分大小写，清单里按 PascalCase 写。

1. 一份清单只有一个配置节，声明特性在本领域里读取的配置的最近公共节：只读自己子节的写子节（`Caching.Hybrid` 写 `XiHan:Caching:Hybrid`，`Scheduling.Kubernetes` 写 `XiHan:Scheduling:Kubernetes`）；同时读领域节下的公共选项或本领域的几个子节的写领域节（`Caching.Redis` 读 `XiHan:Caching:Redis` 与 `XiHan:Caching:Idempotency`，写 `XiHan:Caching`；`Security.Jwt` 读 `XiHan:Security` 的公共选项与 `XiHan:Security:Jwt`，写 `XiHan:Security`）。
2. 读到别的领域的共享键不进清单，以那个领域的契约为准，由包 README 写明：插件宿主读 `XiHan:Kernel` 的停止超时与 `XiHan:Localization` 的缺省区域，`Security.InMemory` 读 `XiHan:MultiTenancy:TenantClaim`。资源绑定（`XiHan:Bindings`）在 `bindings` 里声明，也不进配置节。
3. 插件宿主在 `Configure` 时把插件清单声明的整节下发给插件（`spec/plugin/lifecycle.md`）：声明子节的插件只收到子节。

## 健康项

`contributes.health` 声明的每个条目名（`^[a-z][a-z0-9.-]*$`，约定 `<领域>.<机制>.<对象>`，如 `caching.redis.connection`、`persistence.inmemory.capacity`）必须由同一个包以内核的 `IHealthContributor` 实现并登记，反之登记了 `IHealthContributor` 的包必须声明条目（插件宿主例外：它们的条目名来自各插件自己的清单）；参考实现的架构测试核对两者一致。条目进入宿主健康快照的 `contributions`，Degraded / Failed 只把应用从 Ready 压成 Degraded，不退出。

- 连接类 Provider（数据库、缓存、消息代理、对象存储等外部服务）用内核的 `PeriodicHealthContributor(name, probe, interval)` 周期探测：启动时同步探一次，之后按 `HealthProbeIntervalSeconds`（各 Provider 配置节，默认 15）重探；探针失败或超时记 `KERNEL_UNAVAILABLE_005`（`name`、`reason`；`reason` 只写异常类型的全名，完整异常进日志，同一种失败第一次记 Warning，之后记 Debug（2026-11-04，ADR-0115））并报 Degraded，恢复后报 Ready；探测不经管道、不受应用服务状态影响。
- 容量类 Provider（内存实现的存储、队列）同步上报：达到容量即 Degraded，错误码取所属领域的 UNAVAILABLE 容量码（如 `CACHING_UNAVAILABLE_002`、`OBJECTSTORAGE_UNAVAILABLE_002`）。
- 条目详情（ADR-0054）：`ContributorStatus` 除名字、状态与错误外可带：
  - `Description`：检查的是什么。
  - `CheckedAt`：检查时刻。
  - `Duration`：检查耗时。
  - `Data`：名字到标量的字典（字符串、布尔、数值或空），不是标量即 `ArgumentException`。

  周期探测的条目由 `PeriodicHealthContributor` 记下每次探测完成的时刻与耗时，说明由构造参数给出；容量类条目在 `Data` 里给出已用量与上限。宿主探针端点的 `contributions` 照写（`description`、`checkedAt`、`durationMs`、`data`，没有的省略）。
- 自带刷新循环的 Provider（如数据库翻译加载器）按最近一次刷新的结果上报，不另起探测循环。

## 节点角色

（2026-11-30 新增，ADR-0370）同一个应用的多个实例可以分工：有的只接请求，有的只做后台处理，两类节点各自扩容。节点在配置里声明自己承担的角色，特性在清单里声明自己需要的角色，宿主只启动两者相交的特性；框架认识的角色另有固定的效果。

1. 节点配置 `XiHan:Hosting:Roles` 是角色名的列表，如 `["http", "worker"]`（环境变量写成 `XiHan__Hosting__Roles__0=http`、`XiHan__Hosting__Roles__1=worker`）。它是 `Hosting` 领域的共享键，由内核在构建应用时读一次，之后不变，不进内核清单的配置节（见「配置节」第 2 条）。
2. 没有这一节就是全部角色：每个特性都启动，框架认识的角色全都生效，与不分角色的部署完全相同。JSON 里写成空数组与不写相同（.NET 的配置系统分不出两者）。
3. 角色名文法 `^[a-z][a-z0-9-]*$`，不超过 64 个字符，按序数比较、区分大小写；清单 `nodeRoles` 的项是同一文法。
4. 配置写错在构建应用时报出、启动失败，错误码 `KERNEL_HOSTING_006`，消息写明配置键与原值：写成单个值而不是列表（逗号分隔的文本、空串都算单个值，不拆分）、列表的键不是下标（写成了对象）、列表项是节而不是值、不合文法、同一角色写了两次。
5. 框架认识的角色只有两个。没有这个角色的节点上：
   - `http`：协议适配器不映射端点，包括 HTTP 操作与 OpenAPI 文档（`protocol/http.md`）、gRPC 服务与 `.proto`（`protocol/grpc.md`）、MCP（`protocol/mcp.md`）、CloudEvents 入站（`protocol/cloudevents.md`）、对象存储由宿主代收发的签名地址端点（RFC-0012）。映射方法返回不含端点的路由组，加在上面的约定照常可写；装配错误（没有装配对应的协议特性、路由冲突）照样在映射时报出，各节点的结论相同。健康探针与健康详情总是映射：没有 `http` 角色的节点同样要被探活。应用自己映射的端点由应用决定。
   - `worker`：消息运行时不把订阅交给代理，本节点不消费任何主题，代理照常连接、发布照常（RFC-0009「投递」第 8 条）。调度引擎不轮询：不心跳、不参与选主、不抢占与运行作业，`TriggerAsync` 返回 `SCHEDULING_UNAVAILABLE_001`，只写存储的方法照常（RFC-0013「引擎」）。工作流不轮询到期书签：不起轮询循环、不竞争轮询领导权，手动调用的轮询与清理照常（RFC-0021「能力」；2026-12-01 写明，ADR-0370）。发件箱的投递循环属于发布，不归 `worker`，在每个节点上照常运行（RFC-0009「投递」第 8 条；2026-12-01 写明，ADR-0370）。

   其余角色名由应用自己定义，框架不认识，也不报错。
6. 特性清单的 `nodeRoles`：没有声明的特性在每个节点上启动；声明了的只在本节点角色与它至少有一个相同角色的节点上启动，本节点是全部角色时总启动。不相交的特性在本节点上休眠：
   - 照常装配：能力照常选中，服务、中间件、操作与权限码照常登记，绑定照常核对，依赖它的特性不受影响。节点角色不改变能力求解，被顶替的特性照旧不装配（解析规则 4）。
   - 宿主不调用它的启动与停止，状态照常推进到 Ready（可选依赖缺失时为 Degraded），不算失败也不算降级；状态快照里标为休眠，启动日志记一条。
7. 插件清单不得声明 `nodeRoles`（解析规则 2 第 4 步）：插件在哪个节点上加载由插件宿主的配置决定。插件宿主本身是特性，它的清单可以声明。
8. 内核不接管宿主的其他服务（ADR-0353）：应用自己登记的宿主服务不按角色启停，由应用查询本节点角色决定登记与否。实现提供可查询的本节点角色：是否承担某个角色（全部角色时总为真），以及某份清单的特性是否在本节点上启动。

## 与 .NET 的映射

现状（2026-11-01 修订，ADR-0075）：每个特性在 `IFeature.Manifest` 属性里手写清单对象（原语层 `Manifest` 及其组成类型），内核在构建期以 `Manifest.Validate()` 校验格式；插件的清单是插件目录里的 `xihan.manifest.json` 文件，由内核 `ManifestReader` 读取。

```csharp
public sealed class EntityFrameworkCoreFeature : IHostedFeature
{
    public Manifest Manifest { get; } = new()
    {
        Id = "xihan.persistence.efcore",
        Version = FrameworkInfo.Version,
        Primitives = 1,
        Stability = Stability.Preview,
        Kind = ManifestKind.Provider,
        Provides = [new CapabilityDeclaration("persistence.relational", 1)],
        Requires = [new CapabilityRequirement("kernel.hosting", 1)],
        Contributes = new Contributions { Config = new ConfigContribution("XiHan:Persistence:EntityFrameworkCore") },
    };
    …
}
```

节点角色（ADR-0370）：清单的 `Manifest.NodeRoles`；本节点角色是 `XiHan.Framework.Kernel.Hosting.NodeRoles`，容器里登记为单例，另有 `App.NodeRoles`、装配时的 `FeatureContext.NodeRoles`，应用在 `AddXiHan` 之前用 `NodeRoles.FromConfiguration(configuration)` 读同一份配置，`AppBuilder.UseNodeRoles` 在代码里覆盖配置；`Has(role)` 判定角色，`Admits(manifest)` 判定特性是否启动，常量 `NodeRoles.Http`、`NodeRoles.Worker`；休眠的特性在 `FeatureStatus.IsDormant` 上为真。

`[Capability]` 清单生成器顺延：原计划由源生成器从入口类型上的 `[Capability(...)]` 产出 `Manifest` 属性并把 `xihan.manifest.json` 作为嵌入资源写入程序集，`bindings`、`contributes` 由同一特性的可选参数或伴随特性声明。当前没有生成器，内核也不提供 `CapabilityAttribute`：它与生成器一起提供，免得一个没有使用者的特性先随 5.0 冻结（2026-11-11 修订，ADR-0135）；实现生成器时手写的清单是它的一致性基准，生成结果必须与手写清单逐字段相同。

## 一致性向量

`spec/conformance/vectors/manifest/manifests.json`：合法清单与每种必须拒绝的清单（读取规则第 2 条），.NET 与各语言 SDK 都回放（2026-11-16 增补，ADR-0235）。求解用例（缺失、循环、冲突、多候选、默认角色、可选依赖）是宿主能力，规划中，目前由 .NET 的测试覆盖；能力依赖文本在 `primitives/capability-requirements.json`。
