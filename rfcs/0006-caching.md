# RFC-0006 缓存、分布式锁、幂等与限流

> 状态：已采纳（2026-10-23 修订：批量方法；2026-10-26 修订：`IDistributedCache` 适配、两级缓存；2026-11-01 修订：幂等回放操作的响应；2026-11-01 修订：键列表的每页上限越界返回校验错误；2026-11-12 修订：幂等作用域键里主体带长度前缀、外层请求把幂等键交给内层调用；2026-11-14 修订：代数缓存区、组件登记缓存类型、两级缓存回填核对失效；2026-11-24 修订：键与前缀的长度按 UTF-8 字节计，代数缓存区的直写上限随之按字节计；同日再修订：`GetOrCreateAsync` 合并同键的并发未命中，两级缓存自己合并、不再调用 L2 的 `GetOrCreate`；2026-11-26 修订：键与前缀不能含孤立的代理项，代数缓存区散列这样的范围与条目时按 WTF-8 取字节，远程 Provider 的适配器严格编码键；同日写明：插件代理交回空载荷时幂等记下没有响应体，回放出同样的空载荷；2026-11-27 修订：Redis 实现的键前缀不含孤立的代理项；同日写明：幂等记录成功的响应时编不出，用编不出的错误替换「处理中」标记并作为本次调用的结果，重试回放同一个错误、不再执行；2026-11-29 增补：限流，`caching.distributed` 的 Provider 可选地提供按分区计额度的限流存储，规则中间件按配置分区取许可；2026-11-30 增补：分布式锁的等待获取、本地到期、自动续期与失锁通知；2026-12-01 修订：本地到期、失锁通知与失锁后续约即返回 `false` 只用于带选项获取的句柄，不带选项获取的句柄续约失败不留状态，`Lost` 不触发） | 日期：2026-10-21 | 对应 ADR：ADR-0064（幂等响应回放）、ADR-0084（键列表分页越界）、ADR-0229（代数缓存区与跨实例失效）、ADR-0271（合并同键并发）、ADR-0274（.NET 的键长度按字节计）、ADR-0276（键长度的单位）、ADR-0316（键里的孤立代理项）、ADR-0318（幂等记下没有响应体）、ADR-0321（Redis 键前缀里的孤立代理项）、ADR-0324（幂等记录响应时编不出）、ADR-0361（限流）、ADR-0369（锁的等待、续期与失锁通知） | 参考实现：`XiHan.Framework.Caching.Abstractions`、`XiHan.Framework.Caching.InMemory`、`XiHan.Framework.Caching.Redis` | 一致性：`XiHan.Framework.Caching.Conformance` | 一致性档：`caching`

## 摘要

缓存子系统只定义一个字节级存储契约，类型化缓存、分布式锁与幂等去重都建立在它之上。Provider 只需实现下文「存储契约」的操作，就自动获得锁与幂等。限流要原子地读改写一个分区的状态，存储契约做不到，所以另有一个可选的限流存储（见「限流」）。

## 能力

| 能力 | 含义 | 默认实现 |
| --- | --- | --- |
| `caching.local@1` | 进程内缓存，`ICache` | `Caching.InMemory`（`Caching.Hybrid` 以两级缓存顶替） |
| `caching.distributed@1` | 跨进程共享缓存，`ISharedCache`、`IDistributedLock`、幂等中间件；可选的限流存储 `IRateLimitStore` 与限流中间件 | `Caching.InMemory`（单实例下正确；多实例换 `Caching.Redis`） |

内存实现同时声明两种能力；另有显式 Provider 提供 `caching.distributed` 时，内存实现只为被选中的 `caching.local` 注册服务（RFC-0002 第 4 条）。

## 存储契约

| 操作 | 语义 |
| --- | --- |
| `Get` | 不存在或已过期为无值；滑动过期的条目在读取时延长 |
| `Set` | 写入或覆盖 |
| `TryAdd` | 不存在（或已过期）才写入，原子 |
| `Remove` | 删除并报告是否存在 |
| `TryRemove(expected)` | 当前值等于期望值才删除，原子 |
| `TryRefresh(expected, ttl)` | 当前值等于期望值才把到期时刻重设为现在加 `ttl`，原子；不存在、已过期或值不同为假，不改值，不改滑动窗口（2026-11-13 增补，ADR-0215） |
| `GetMany(keys)` | 逐键同 `Get`，一次往返；结果与键顺序一一对应 |
| `SetMany(entries)` | 逐项同 `Set`（每项自带过期选项），一次往返；同一键出现多次后者覆盖 |
| `RemoveMany(keys)` | 逐键同 `Remove`，一次往返；结果与键顺序一一对应，同一键出现多次第二次为假 |

批量方法按 `conventions/batch-first.md`：空集合不触后端；基础设施失败整批抛出 `CACHING_UNAVAILABLE_001`；`TryAdd`、`TryRemove` 与 `TryRefresh` 保持单键（它们是锁与幂等的原子原语，批量没有意义）。Provider 用原生批量（Redis `MGET`、管道里的 `SET` 带过期、管道里的 `DEL`），内存实现一次加锁逐项处理。

- 键：非空、无空白与控制字符、不含孤立的代理项、按 UTF-8 编码后不超过 512 字节、区分大小写（2026-11-24 修订，ADR-0276；以前写「不超过 512 字符」，没说单位：.NET 按 UTF-16 码元计，Go SDK 按 UTF-8 字节计，含非 ASCII 字符的键两边判得不一样，.NET 收下的键远程插件会以 `CACHING_VALIDATION_001` 拒绝）。空白指 RFC-0001「空白字符」的 25 个码位，控制字符指 Unicode 的 Cc 类（U+0000–U+001F 与 U+007F–U+009F；同日写明，.NET 的 `char.IsControl` 与 Go 的 `unicode.IsControl` 本来就是它）。长度只看编码后的字节数，不看字符数或 UTF-16 码元数：256 个两字节字符正好到上限，171 个三字节字符（513 字节）已经超过。向量 `conformance/vectors/caching/cache-keys.json`。
  - 孤立的代理项（2026-11-26 修订，ADR-0316；以前键的文法不排除它）与 RFC-0012「标识」同义：不在一对之中的 U+D800–U+DFFF 码元，即单独的高代理项、单独的低代理项、颠倒的一对与末尾没有低代理项跟着的高代理项；成对的代理项是平面以外的一个字符，照常合法。以码位表示字符串的实现（Python）里不能有 U+D800–U+DFFF 的码位，以字节表示字符串的实现（Go、PHP）里键必须是合法的 UTF-8。
  - 理由：键要编成 UTF-8 字节交给后端（Redis 的键、远程 Provider 操作载荷里的 JSON 字符串），孤立的代理项编不成 UTF-8。宽松的编码把它换成 U+FFFD（System.Text.Json 写成转义的 `\uFFFD`），两个不同的键就撞成同一个条目：一个键的写入覆盖另一个键的值，锁与幂等记录也落到别人的条目上。不合法与其余文法同样处理：`CacheKey` 的构造抛出 `ArgumentException`，`CacheKey.IsValid` 为假。
- 过期：绝对存活或滑动过期，二选一；都不设时用 Provider 的默认存活时间。
- 基础设施失败抛出 `CACHING_UNAVAILABLE_001`，不伪装成未命中。
- 返回的字节不可修改；实现要么复制，要么保证不被改写。

### 键管理（可选，ADR-0055）

管理界面用的 `ICacheStoreInspector`，存储能做就实现（内存与 Redis 实现，远程插件不实现）。管理界面从容器取 `ICacheStore`，转成它即可用；读写值仍走 `ICacheStore`。

| 操作 | 语义 |
| --- | --- |
| `ListKeys(query)` | 按前缀（`CacheKeyQuery.Prefix`，空为全部；不合法不在构造时抛出，返回 `CACHING_VALIDATION_004`）分页列出键，`PageSize` 1–1000（默认 100），`ContinuationToken` 续页（没有更多为空）；返回 `Result<CacheKeyPage>`。`PageSize` 越界不在构造时抛出：存储先经 `CacheKeyQuery.Validate()` 核对，越界返回 `CACHING_VALIDATION_003`（HTTP 400，消息键 `caching.inspector.page_size_invalid`，参数 `pageSize`、`max`），不访问后端——查询常由管理界面的请求绑定，越界是调用方可以改正的输入（2026-11-01 修订，ADR-0084）；基础设施失败仍抛 `CACHING_UNAVAILABLE_001` |
| `Inspect(key)` | 条目的载荷字节数、剩余存活时间（不过期为空）与滑动窗口；不存在或已过期为无值 |
| `RemoveByPrefix(prefix)` | 删除前缀下的全部键，返回 `Result<long>`（删除数）；前缀为空或不合法返回 `CACHING_VALIDATION_004`、不访问后端（2026-11-11 修订，ADR-0156）；基础设施失败仍抛出 |

- 前缀与键同文法（无空白与控制字符、不含孤立的代理项，按 UTF-8 编码后不超过 512 字节，与键是同一条规则，只是可以为空；2026-11-24 修订，ADR-0276；孤立的代理项 2026-11-26 修订，ADR-0316），区分大小写。
- 内存实现按键的序数顺序分页，续页标记是上一页最后一个键。
- Redis 实现按单个端点的 `SCAN` 分页：续页标记是 SCAN 游标，页大小是提示值，同一个键可能出现在两页；前缀里的 glob 字符转义。

对象条目（ADR-0058）：进程内的类型化缓存把对象引用存在自己的表里，不经 `ICache.Store` 的字节存储，`ICacheStoreInspector` 看不到。这样的缓存实现可选的 `ICacheInspector`：

| 操作 | 语义 |
| --- | --- |
| `ListKeys(query)` | 同字节存储：按前缀分页列出对象条目的键，`PageSize` 越界同样返回 `CACHING_VALIDATION_003` |
| `Inspect(key)` | 条目里对象的类型全名、剩余存活时间（不过期为空）与滑动窗口；不存在或已过期为无值；不读出值、不延长滑动过期 |
| `RemoveByPrefix(prefix)` | 删除前缀下的对象条目，返回 `Result<long>`；前缀为空或不合法同样返回 `CACHING_VALIDATION_004` |

- 管理界面把 `ICache` / `ISharedCache` 转成 `ICacheInspector` 得到对象条目，再把它的 `Store` 转成 `ICacheStoreInspector` 得到字节条目，两份合起来是这个缓存的全部条目，来源即条目所在的层；同一个键可以两边都有。
- 删单个对象条目用 `ICache.RemoveAsync`，读值用 `ICache.GetAsync<object>`。
- `InMemoryObjectCache`（`caching.local` 与内存实现的 `caching.distributed`）实现它；序列化缓存（Redis 等）的条目都在字节存储里，不实现。
- 两级缓存的 L1 只订阅 L2 存储的变更通知：L2 是进程内对象缓存时（单实例开发环境），经本接口删除的对象条目在 L1 里最长 `LocalTimeToLive` 后才消失。

### 变更通知（可选，ADR-0055）

共享存储实现 `ICacheChangeFeed`：`Subscribe(handler)` 收到本实例与其他实例对存储的写入与删除（`CacheChange`：键列表，或按前缀删除时的前缀）。

- 本实例的变更在写入完成时同步通知，其他实例的经后端转发，不回送给发出者。
- 通知只用于失效本地副本，可能丢失（断线期间），不是可靠的消息。
- Redis 实现在每次写入与删除后，以发后不等的方式向频道 `<KeyPrefix>__changes` 发布（`XiHan:Caching:Redis:PublishChanges`，默认开）。
- Redis 实现的键前缀 `KeyPrefix`（`XiHan:Caching:Redis:KeyPrefix`，默认 `xihan:`）加在每个键与变更频道名之前，可以为空，不能有孤立的代理项（RFC-0001「孤立的代理项」），不合即启动失败：选项的初始化器与从配置读取都抛出 `ArgumentException`（2026-11-27 修订，ADR-0321；以前前缀不核对：Redis 的键按宽松的 UTF-8 编码，只差在孤立代理项上的两个前缀落到同一个键空间里，两个应用读写彼此的条目）。

## 类型化缓存

`ICache`：`GetAsync<T>`、`SetAsync<T>`、`RemoveAsync`、`GetOrCreateAsync<T>`（合并同键的并发未命中，见下），以及批量的 `GetManyAsync<T>(keys)`、`SetManyAsync<T>(entries, options)`、`RemoveManyAsync(keys)`，语义与存储契约的批量方法一致，结果与入参顺序一一对应。进程内实现直接存对象引用，不序列化；跨进程实现用 `SerializingCache` 把存储与 `ICacheSerializer` 组合。默认序列化器是 System.Text.Json，要求选项带 `TypeInfoResolver`，通过 `JsonSerializerOptions.GetTypeInfo` 取类型信息，AOT 下无反射；反射版只在允许反射的运行时可用。

`GetOrCreateAsync<T>` 在同一个缓存实例上，对同一个键、同一种结果类型的并发未命中只回源一次（2026-11-24 修订，ADR-0271；以前未命中时各自执行工厂、不合并并发，热点键过期时同时到来的调用各查一次源）：

- 先到的调用领头：工厂在它自己的上下文里、用它自己的令牌执行，其余调用等它的结局，拿到的是它的结果，过期选项也以它为准。所以同一个键必须对应同一份数据，与调用方是谁无关。
- 取消：等待的调用取消只结束自己的等待。领头的调用取消时工厂随它取消，异常只抛给它，等待的调用里先到的一个接手、执行它自己的工厂。令牌已经取消的调用未命中时不执行工厂，也不等待。
- 失败：工厂抛出而领头的调用没有取消时，当时在等的调用收到同一个异常，不缓存，下一次调用重新回源。缓存后端故障照常抛出 `CACHING_UNAVAILABLE_001`，不改为直接回源。
- 脱钩：回源期间经本实例写入或删除这个键（`Set`、`SetMany`、`Remove`、`RemoveMany`，对象缓存另有按前缀删除），在途的回源即脱钩——它照常结束，已经在等的调用照常拿到结果，但结果不写回，之后到达的调用不加入它、重新读缓存。别的实例的变更与绕过缓存直接经 `ICache.Store` 的写入看不见，不脱钩；要让失效之后开始的读取一定看到新数据并且跨实例成立，用下面的代数缓存区。
- 不合并的：不同的缓存实例之间（要跨实例只回源一次，由应用用分布式锁包住）；同一个键的不同结果类型；工厂里再读调用链上正在回源的键（否则是等自己）。这几种照没有合并时各自回源。两条执行流的工厂互相读对方的键会死锁。
- 过期选项在未命中时、回源之前校验。.NET 的在途表是 `InFlightLoadTable`（每个缓存实例一张，只存在途的键，回源结束或被取代即移除），自写 `ICache` 的实现用它得到同样的语义。

框架组件放进缓存的类型用 `CacheSerializerRegistration.AddTypeInfo(services, resolver)` 登记自己的源生成上下文（容器里一项 `CacheTypeInfoSource`，同一个解析器只登记一次）。应用登记了 `JsonSerializerOptions` 时，序列化器的解析器是应用的解析器在前、这些上下文在后，应用的上下文不必认识框架的类型；应用选项没有解析器仍是配置错误。应用自己登记 `ICacheSerializer` 时要自行处理这些类型（2026-11-14 增补，ADR-0229）。

## 代数缓存区

`GenerationCache<T>` 架在 `ICache` 上，是按范围失效、丢弃失效之前开始的读取的读穿缓存区（2026-11-14 增补，ADR-0229）。框架里会被写入改变、多实例要一致的缓存（授予、租户目录）都用它。

- 位置是（范围，条目）。范围是失效的单位，条目区分同一范围下的值，两者都是任意文本。键是 `<区>:gen`（区代数）、`<区>:gen:<范围>`（范围代数）、`<区>:entry:<范围>:<条目>`；范围与条目写成 `<长度>.<文本>`，含空白、控制字符或按 UTF-8 编码后超过 128 字节的写成 `#<SHA-256 十六进制>`（2026-11-24 修订，ADR-0276；以前是「超过 128 个字符」，按 UTF-16 码元计：键的上限改按字节计之后，区名、范围与条目各 128 个非 ASCII 字符拼出的键会超过 512 字节）。区名是合法的缓存键文本，按 UTF-8 编码后不超过 128 字节（同日写明；.NET 的 `GenerationCache<T>.MaxRegionBytes`，原名 `MaxRegionLength`、按 UTF-16 码元计，ADR-0274），这样拼出的键不会超过键的上限。
  - 散列取文本的 UTF-8 字节。有孤立代理项的范围与条目不是合法的键文本，总是写成散列形式，散列的输入按 WTF-8 取字节：成对的代理项照 UTF-8 编成 4 个字节，每个孤立的代理项照 UTF-8 三字节的写法编成 `ED A0 80`–`ED BF BF`，不换成 U+FFFD（2026-11-26 修订，ADR-0316；以前按宽松的 UTF-8 编码，孤立的代理项都换成 U+FFFD）。合法文本的 WTF-8 就是它的 UTF-8，散列与以前相同；`ED A0 80`–`ED BF BF` 不出现在合法的 UTF-8 里，所以不同的文本散列的输入总不相同。理由：宽松编码让 `a\uD800` 与 `a\uDBFF` 散列成同一个键；键的文法拒收孤立的代理项之后，这样的范围在内存缓存上也走散列形式。授予缓存以主体 ID 作范围，一个主体就会读到另一个主体的授予。
- 区与每个范围各有一个代数（随机令牌），也存在 `ICache` 里。条目存储为 `GenerationCacheEntry<T>`（区代数、范围代数、值），读取时两个代数都等于当前值才算命中。
- `GetOrLoadMany(keys, load)`：结果与入参顺序一一对应，重复的位置只读一次、只查一次源，空集合不触缓存。先取代数，缺代数（从未写过、过期或被淘汰）就先写下新代数，再读条目；未命中的一次交给 `load`，结果连同读取开始时的代数写回。`load` 返回失败时原样返回、不写缓存；返回条数不符是编程错误。
- `Invalidate(scopes)` 给每个范围换新代数，一次批量写入，空集合什么也不做；`InvalidateAll()` 换区代数。失效之后开始的读取看到新代数；失效之前开始的读取写回的条目带着旧代数，任何共用这份缓存的实例都不会当作命中。
- 条目按构造时给的存活时间过期，代数活到它的 10 倍；代数丢失只会让该范围多查一次源。
- 缓存后端故障（`CACHING_UNAVAILABLE_001`）时，读取直接查源、不写回，结果仍然正确，每个区每 10 秒最多记一次警告；失效抛给调用方。
- `ICache` 是两级缓存时，代数与条目都在 L1 命中，读取不出进程；一个实例换代数，经变更通知让各实例 L1 里的旧代数失效。

## 分布式锁

租约锁：`TryAcquire(resource, ttl)` 即 `TryAdd("lock:" + resource, token, ttl)`；释放即 `TryRemove(key, token)`。不可重入；可续约：`LockHandle.TryExtend(ttl)` 即 `TryRefresh(key, token, ttl)`，仍持有才把到期时刻重设为现在加 `ttl` 并返回 `true`，已到期、被他人持有或句柄已释放返回 `false`（2026-11-13 修订，ADR-0215；以前不续约，长期持有的租约只能释放再获取，释放的那一刻别人就能拿走）。返回 `false` 与存储不可达时的抛出都不改变句柄：之后照常续约、每次都访问存储，只有已释放的句柄直接返回 `false`（2026-12-01 写明，ADR-0369）；下一节的失锁只用于带选项获取的句柄。到期后他人可获取，原持有者释放返回 `false`。`TryAcquire` 被占用时只是无值；要把占用当作调用失败返回时用结果式的 `Acquire(resource, ttl)`（`DistributedLockExtensions.AcquireAsync`），被占用返回 `CACHING_CONFLICT_001`（消息键 `caching.lock.held`，参数 `resource`）。

### 等待获取、自动续期与失锁通知

2026-11-30 增补（ADR-0369）。以下行为都建立在上面的 `TryAcquire` 与 `TryExtend` 之上，Provider 不用改动就获得。带选项的获取 `TryAcquire(resource, options)` / `Acquire(resource, options)` 用调用方给的时钟计时（.NET 是 `TimeProvider`），选项：

| 选项 | 语义 |
| --- | --- |
| `TimeToLive` | 存活时间，必须为正 |
| `WaitTime` | 等待时间，缺省 0（只试一次），不能为负 |
| `RetryInterval` | 等待期间相邻两次尝试的间隔，缺省 100 毫秒，1 毫秒到 4294967294 毫秒 |
| `RenewInterval` | 自动续期的间隔，缺省不续期；给出时 1 毫秒起，必须小于 `TimeToLive` 的一半，存储侧到期之前至少有两次续期的机会 |

选项不合法是编程错误，抛出参数异常（.NET 在构造 `LockOptions` 时），不访问存储。

1. **等待获取**：先试一次；被占用且没到截止时刻（开始时刻加 `WaitTime`）时，隔 `RetryInterval` 再试，最后一次在截止时刻。下一次尝试的计时从这一次尝试发出之前开始算，存储慢不拉长重试的节奏。截止时刻仍被占用：`TryAcquire` 无值；`Acquire` 在 `WaitTime` 为 0 时返回 `CACHING_CONFLICT_001`，与不带选项时相同，大于 0 时返回 `CACHING_CONFLICT_004`（消息键 `caching.lock.wait_timed_out`，参数 `resource`、`waitTime`，后者是等待时间的毫秒数）。等待不排队，不保证先到先得。等待期间存储不可达照样抛出 `CACHING_UNAVAILABLE_001`、不重试；调用方取消即中止等待。
2. **本地到期**：带选项获取的句柄在本地记下到期时刻：取得锁的那次尝试发出请求之前的时刻加 `TimeToLive`；之后每次成功续约，改为那次续约发出请求之前的时刻加它的存活时间。存储侧的到期时刻不早于它。到了本地到期时刻还没续上，句柄按失锁处理。
3. **自动续期**：给了 `RenewInterval` 时，取得锁之后每隔这个间隔以 `TimeToLive` 调用一次 `TryExtend`。续期返回 `false`（已到期或被他人持有）或存储不可达时不重试，句柄失锁并停止续期。同一个句柄的续约（自动与手动）一次只进行一个，本地到期时刻按完成的先后更新。释放时先停止续期、等进行中的一次续约结束，再比较删；释放之后不再续期。持有方必须释放：不释放的句柄一直续期到进程退出。
4. **失锁通知** `Lost`：一个取消令牌，句柄失锁时触发，至多一次，持有方据此停下手上的工作。失锁是指：`TryExtend`（自动或手动）返回 `false`，或者抛出（调用方的取消引起的除外）；带选项获取的句柄到了本地到期时刻还没续上。释放不触发，开始释放之后也不再触发。触发之后句柄视为无效：`TryExtend` 返回 `false`、不再访问存储，释放照常比较删。令牌上登记的回调不在续期或续约的调用里同步执行（.NET 在线程池上执行），回调里可以释放句柄。
5. **只用于带选项获取的句柄**：本地到期、自动续期、失锁通知与失锁之后 `TryExtend` 即返回 `false`，都只用于带选项获取的句柄。不带选项获取的句柄保持「分布式锁」开头的约定：`TryExtend` 返回 `false` 或抛出都不算失锁，之后照常续约、访问存储，失锁通知永不触发（.NET 的 `Lost` 是 `CancellationToken.None`，`ExpiresAt` 为 `null`）（2026-12-01 修订，ADR-0369；2026-11-30 的增补让它在 `TryExtend` 失败时也失锁，之后再续即返回 `false`、不访问存储，改了 2026-11-13 起的约定）。

## 幂等

Idempotency 阶段的中间件按 Baggage `xihan.idempotency-key` 去重，作用域为（租户、主体、键）：

- 作用域键 `idem:<租户或 ->:<主体>:<键>`，主体写成 `<长度>.<主体 ID>`，匿名为 `-`（2026-11-12 修订，ADR-0205；以前主体 ID 直接拼接，它能含冒号，主体 `a:b` 配键 `c` 与主体 `a` 配键 `b:c` 共用一条记录）。
- 匿名调用共用一个命名空间：没有能区分匿名调用方的身份，键就是唯一的保护，调用方要用猜不到的随机键（至少 128 位）。已知并接受，拒绝匿名的幂等调用会让公开的幂等端点不能用（ADR-0205）。
- 端点为请求里的消息另起内层调用（MCP 的 `tools/call`）时，外层请求不按幂等键去重，键交给内层调用（2026-11-12 修订，ADR-0205；以前外层先写下「处理中」，同一个键的内层调用随即撞上它）。

1. 首次调用用 `TryAdd` 写入"处理中"标记（`InProgressTimeToLive`，默认 60 秒）并执行处理器。
2. 处理器完成后用调用结果（成功，或错误码与消息）替换标记，保留 `TimeToLive`（默认 24 小时）。操作调用（上下文里有操作描述，RFC-0011）另记操作 ID；成功时把上下文里的响应对象按描述编成 XGI 的 JSON 一起记（`EncodeResponse`，已经过响应过滤，与首次调用拿到的一致）。编出的是空载荷时（插件代理交回的应答没有响应体，`plugin/invocation.md` §1）记下没有响应体，不当作 JSON 解析（2026-11-26 写明，ADR-0318；以前 .NET 把空载荷当作 JSON 解析而抛出：插件的操作已经执行，首次调用却以 `KERNEL_UNEXPECTED_001` 结束，「处理中」的标记留到过期）。响应编不出（RFC-0011 规则 10 的「编码」：浮点成员是 NaN 或无穷，字符串有孤立的代理项，写出的文本没过 RFC-0001「JSON 文本」的共同检查）时，用编不出的错误替换标记，保留 `TimeToLive`，并把它作为本次调用的结果。错误与 XGI 入口写不出响应时相同：`KERNEL_UNEXPECTED_001` + `kernel.invocation.unhandled_exception`，没有参数，上面这几种都不带 `inner`。记录与其他失败的操作调用一样记下操作 ID、不记响应；XGI 入口与类型化入口的首次调用都拿到这个错误（类型化入口自己不编码响应，记不下同样失败），重复调用按第 4 条回放同一个错误、不再执行（2026-11-27 写明，ADR-0324；以前 .NET 编码时的异常在清除标记的处理之外：操作已经执行，首次调用以 `KERNEL_UNEXPECTED_001` 结束，「处理中」的标记留到 `InProgressTimeToLive` 过期，这段时间里的重试得 `CACHING_CONFLICT_002`，过期之后的重试再执行一次）。
3. 处理器抛出异常时比较删标记，允许重试。
4. 重复调用：标记仍为"处理中"返回 `CACHING_CONFLICT_002`；已完成则回放、不执行处理器，并在上下文标记为回放：
   - 记录的操作 ID 必须与本次调用的一致（都不是操作调用时都为空），否则返回 `CACHING_CONFLICT_003`（消息键 `caching.idempotency.key_reused`）：同一个键被另一个操作、或在操作与非操作调用之间复用，不把别人的结果当成本次的结果。
   - 失败记录回放为同一个错误。
   - 成功的操作调用把记录的响应解码（`OperationDescriptor.DecodeResponse`）放回上下文，调用器的 XGI 入口返回同样的载荷，类型化入口返回同样的响应对象，HTTP 端点写出同样的状态码与正文（RFC-0011）。记录里既没有响应、也没有记下没有响应体，或者解码失败，返回 `CACHING_CONFLICT_003`（消息键 `caching.idempotency.response_unavailable`），不返回空载荷；记下没有响应体的按描述解码空载荷，插件代理得到同样的空载荷，与首次调用交回的相同（2026-11-26 写明，ADR-0318）。

回放的是首次调用的结果与（操作调用的）响应，不比对请求内容：同一个键配不同的请求体照样回放首次的响应，键由调用方按「一次业务意图一个键」生成。

## 限流

2026-11-29 增补（ADR-0361）。按分区计额度、多实例可以共享的限流：`caching.distributed` 的 Provider 可选地提供限流存储，规则中间件按配置把调用分到分区，在存储上取许可。

内核 Resilience 阶段按操作 ID 的固定窗口限流（RFC-0004）不变。两者的分工：
- 内核的限流是本实例的过载保护，每个操作一个额度，不区分调用方。
- 这里是按调用方、来源地址或租户计的配额，配了 Redis 时各实例共用一份额度。

### 存储

`IRateLimitStore.Acquire(partition, limit, permits)` 在一个分区上原子地取 `permits` 个许可，返回判定。分区是缓存键，合「存储契约」的键文法；它与字节存储的条目不共用键空间。

`limit` 是额度：

| 成员 | 含义 | 取值 |
| --- | --- | --- |
| `PermitLimit` | 每个周期补充的许可数 | 至少 1 |
| `Period` | 周期，按微秒向下取整 | 1 毫秒到 24 小时 |
| `Burst` | 最多攒下的许可数，即一次突发的上限 | 1 到 `PermitLimit`，缺省等于 `PermitLimit` |

补充间隔 `T = floor(Period / PermitLimit)`（微秒），必须至少为 1；容量 `τ = T × Burst`。额度不合法、`permits` 不在 1 到 `Burst` 之间，都是编程错误，抛出参数异常。

算法是 GCRA。每个分区的状态是一个理论到达时刻 `TAT`（微秒）；没有记录时取现在的时刻 `now`。一次取许可：

1. `t = max(TAT, now)`，`u = t + permits × T`。
2. `u − now > τ` 时不放行，状态不变：`retryAfter = u − now − τ`，`remaining = floor((τ − (t − now)) / T)`，`resetAfter = t − now`。
3. 否则放行，`TAT` 改为 `u`：`retryAfter = 0`，`remaining = floor((τ − (u − now)) / T)`，`resetAfter = u − now`。

判定带 `IsAllowed`、`Remaining`、`RetryAfter`、`ResetAfter` 四项。按这个算法：
- 从空开始能连续取 `Burst` 个，之后每过 `T` 补一个，持续速率是每 `Period` 补 `PermitLimit` 个。
- 记录到了 `TAT` 就与没有记录等价，实现可以在那时删掉它。

各实现：
- **内存实现**（`Caching.InMemory`）：按宿主的 `TimeProvider` 计时。分区表与缓存条目分开，分区数有上限 `XiHan:Caching:InMemory:RateLimitPartitions`（默认 100000），满时淘汰最久没有取过许可的分区，被淘汰的分区重新从满额开始。单实例下正确，多实例各算各的。
- **Redis 实现**（`Caching.Redis`）：一次 Lua 脚本原子完成，时间取 Redis 服务端的 `TIME`，各实例的时钟偏差不影响判定。键是 `<KeyPrefix>` 加分区；值的编码与字节存储相同（头部 0 加十进制的 `TAT`），存活时间是 `u − now`。键管理能列出、查看、删除这些键，删除即重新从满额开始。
- **远程 Provider**（`Caching.Remote`）：不提供。操作集 `caching.distributed@1` 没有对应的操作。

存储失败照常抛出 `CACHING_UNAVAILABLE_001`，调用随之失败，既不放行也不降级。

### 规则

配置节 `XiHan:Caching:RateLimiting:Rules:<规则名>`。规则名以小写字母开头，由小写字母、数字与单个连字符组成，最多 64 个字符。

| 键 | 含义 | 缺省 |
| --- | --- | --- |
| `PartitionBy` | 分区维度的数组：`operation`（操作 ID）、`address`（来源地址）、`tenant`（租户）、`principal`（主体），不能重复 | 空：这条规则下的调用共用一个分区 |
| `Operations` | 只作用于这些操作 ID | 全部操作 |
| `Protocols` | 只作用于从这些协议进来的调用（`InvocationOrigin.Protocol`），不能为空 | `http`、`grpc`、`mcp` |
| `PermitLimit`、`PeriodSeconds`、`Burst` | 额度，含义同上 | `PermitLimit`、`PeriodSeconds` 必填，`Burst` 缺省等于 `PermitLimit` |

未知的键与非法值在构建应用时拒绝：写错的 `PartitionBy` 若被忽略，规则就成了全部调用共用一个分区。数组写成单个字符串也算非法。

1. **作用范围**：只作用于带操作描述、来源协议在 `Protocols` 里的调用。没有来源的进程内调用默认不受限，命令行、作业、工作流与消息派发也不在缺省的协议里。
2. **维度的值**：
   - `operation`：操作 ID。
   - `address`：`InvocationOrigin.RemoteAddress`。IPv4 与映射到 IPv6 的 IPv4 取整个地址；IPv6 取前 64 位，写成 RFC 5952 文本加 `/64`，因为一个客户端通常拿到整个 /64；解析不了的照原文。
   - `tenant`：安全上下文里的租户 ID。
   - `principal`：已认证主体的认证方案与 ID。

   某个维度在这次调用里没有值（匿名调用、没有租户、没有对端地址）时，这条规则不作用于这次调用。要限制匿名调用方，另配一条按 `address` 的规则。
3. **分区键**：`ratelimit:<规则名>:<散列>`。散列是规范串的 UTF-8 编码的 SHA-256，写成不带填充的 base64url。
   - 规范串按 `operation`、`address`、`tenant`、`principal` 的固定次序，对规则用到的每个维度依次写维度名、它的每个字段 `:<UTF-8 字节数>.<值>`，最后写 `;`。
   - `principal` 有认证方案与 ID 两个字段，其余维度各一个。
   - 没有维度时规范串为空。
4. **判定的位置**：
   - 只用 `operation`、`address`，或没有维度的规则，在 Resilience 阶段末尾判定（`RateLimitMiddleware`）。这时还没认证，能挡住对认证本身的洪泛。
   - 用到 `tenant` 或 `principal` 的规则，在 Authorize 阶段开头判定（`IdentityRateLimitMiddleware`）。这时主体与租户都已解析，授权还没开始。
   - 同一位置的规则按名字的序数次序逐条各取 1 个许可，遇到第一条不放行的即结束调用。前面的规则已取的许可不退还。
5. **不放行**：结果是 `KERNEL_UNAVAILABLE_002` + `kernel.resilience.rate_limited`，与内核按操作的限流相同。`details` 带 `id`（操作 ID）与 `retryAfter`（判定的 `RetryAfter` 按秒向上取整，至少 1）。HTTP 返回 429 并带 `Retry-After`（ADR-0360）。熔断器不把它算作下游失败（RFC-0004「Resilience 阶段」）。
6. **登记**：被选中提供 `caching.distributed`、且有限流存储的 Provider 登记存储；配置了规则时才登记两个中间件。被选中的 Provider 没有限流存储（远程 Provider）而又配置了规则时，构建应用即失败。
7. **不经配置的用法**：应用可以直接用规则与存储。`RateLimitRule.PartitionFor(context)` 求出这次调用的分区，不作用时无值；`IRateLimitStore` 取许可；`RateLimitDecision.ToError(id)` 得到第 5 条的错误。例如按数据库里登记的凭证额度限流。

## 两级缓存

`Caching.Hybrid` 提供 `caching.local@1`、依赖 `caching.distributed@1`：`ICache` 是 L1（进程内对象引用，有界 LRU）在前、L2（被选中的 `ISharedCache`）在后的两级缓存。

- 读：L1 命中直接返回；未命中读 L2，命中后写进 L1。批量读先在 L1 取全部，只把未命中的键一次交给 L2。
- 写与删：先 L2 再 L1；`GetOrCreate` 两级都未命中才执行工厂，结果写两级。同键并发由两级缓存自己合并（2026-11-24 修订，ADR-0271；以前 L1 未命中时把整件事交给 L2 的 `GetOrCreate`，并发调用各读各的 L2）：L1 未命中的并发调用只读一次 L2，对 L2 是一次读、一次写，不调用它的 `GetOrCreate`；本实例的写入与删除、L2 存储的变更通知都让在途的回源脱钩，脱钩的回源不写 L2、不回填 L1。
- L1 的存活时间是条目过期与 `LocalTimeToLive`（默认 30 秒）的较小者，滑动过期在 L1 里按绝对时间处理；`LocalCapacity`（默认 10000）满时淘汰最久未访问的条目。
- 跨实例失效（ADR-0055）：L2 的存储实现了 `ICacheChangeFeed` 时（Redis），本实例与其他实例对存储的写入与删除，都会让 L1 里的这些键（或前缀）立即失效；管理界面直接改存储也一样。
- 回填核对失效（2026-11-14 修订，ADR-0229；以前读 L2 途中到达的失效通知挡不住读回的旧值回填 L1，旧值留到 `LocalTimeToLive`）：L1 按键散列分 64 个条带记失效轮次，删除一个键让它所在条带的轮次加一，按前缀删除让全部条带加一。读 L2（`Get`、`GetMany`、`GetOrCreate`）之前记下轮次，回填前核对，途中有过失效就不回填，下一次读取再去 L2。写入之后照旧写进 L1。
- 没有变更通知时（远程插件等），别的实例的写入不会主动失效本实例的 L1：读到旧值的时间最长为 `LocalTimeToLive`；通知丢失时也以此为上限。需要更强一致的键应直接用 `ISharedCache`。
- `ICache.Store` 是 L2 的字节存储；L1 直接存对象引用，调用方不得修改取回的对象。

## IDistributedCache 适配

.NET 原生的 `Microsoft.Extensions.Caching.Distributed.IDistributedCache` 由 `CacheStoreDistributedCache` 架在 `ICacheStore` 上，沿用该接口的代码（会话、数据保护、第三方库）不改调用点：

- 键须满足 `CacheKey` 文法，否则抛 `ArgumentException`。
- 绝对过期（时刻或相对现在，两者都给取较早者）换算成 `TimeToLive`，已过去的时刻抛 `ArgumentOutOfRangeException`；没有绝对过期时滑动过期对应 `SlidingExpiration`；都给时绝对优先（存储不能同时表达两者）；都没有时是 `CacheEntryOptions.Default`，即存储的默认存活时间（内存与 Redis 实现缺省 5 分钟，远程插件用自己的默认），不是不过期。
- `Refresh` 是一次读取（读取即续期）；`Remove` 不存在的键不报错。
- 同步成员在适配器边界阻塞等待异步存储，调用方应优先用异步成员。
- 提供 `caching.distributed@1` 的 Provider 被选中时登记它（`AddXiHanDistributedCache`，幂等）；应用自己登记的 `IDistributedCache` 优先。

## 一致性

Provider 必须继承 `CacheStoreConformance` 并通过全部用例（含基于存储的锁与批量：`GetMany` 的顺序与未命中、`SetMany` 的覆盖与各自过期、`RemoveMany` 的逐键结果、空集合）。含多字节字符、恰好 512 字节的键完整往返：两个只差最后一个字节的最长键是两个条目，存储不截断、不折叠键，实现了 `ICacheStoreInspector` 的存储按含多字节字符的前缀列出并删除它们（2026-11-24 增补，ADR-0274）。过期用例用真实时间等待。实现了 `ICacheStoreInspector` 的存储另验证键列表的每页上限：0 与 1001 返回 `CACHING_VALIDATION_003`，1 与 1000 照常分页。

锁的等待获取、自动续期与失锁通知也在 `CacheStoreConformance` 里（2026-11-30 增补，ADR-0369），在被测存储上验证：
- 按间隔续约，续期期间他人拿不到；释放之后不再续约，`Lost` 不触发。
- 锁条目被他人取得之后，下一次续期发现失锁、触发 `Lost`、不再续约，也不动新持有者的锁。
- 续期时存储不可达即触发 `Lost`。
- 续约没在本地到期之前完成即触发 `Lost`。
- 等待期间持有者释放即取得；截止时刻仍被占用返回 `CACHING_CONFLICT_004`；`WaitTime` 是 `RetryInterval` 的整数倍时共试 `WaitTime / RetryInterval + 1` 次。

- 不带选项获取的句柄续约时存储不可达只是抛出，锁条目被他人取得之后续约返回 `false`；两者都不触发失锁，之后的续约照常访问存储，条目仍是自己的就续得上（2026-12-01 增补，ADR-0369）。

这几个用例用假时钟驱动续期、本地到期与等待，存活时间取得足够长，存储侧的过期不参与。

向量 `conformance/vectors/caching/cache-keys.json`（2026-11-24 增补，ADR-0276；2026-11-26 补上孤立的代理项与成对的代理项，ADR-0316）：键与键前缀必须接受与必须拒绝的样例——正好 512 字节与 513 字节的键、UTF-16 码元数不超而字节数超过的键、空白与控制字符、孤立的代理项（JSON 字符串写不出它，这几条以 `utf16` 列出码元，组字符串的写法同 RFC-0012「一致性」）与成对的代理项；判定键的类型（.NET 的 `CacheKey`）与远程 Provider 的插件一侧都回放它。

提供限流存储的 Provider 还要继承 `RateLimitStoreConformance` 并通过全部用例（2026-11-29 增补，ADR-0361）：
- 从空开始放行 `Burst` 个，之后拒绝，且 `RetryAfter` 大于 0、不超过 `T`。
- 分区之间互不影响。
- 并发取许可时恰好放行 `Burst` 个。
- 一次取多个许可。
- 等过补充间隔后再放行。
- 参数不合法时抛出。

用例用真实时间等待。

向量 `conformance/vectors/caching/rate-limits.json`（2026-11-29 增补，ADR-0361）：
- 额度的合法与不合法样例。
- GCRA 的判定序列，时刻以微秒计。
- 来源地址的归一化与分区键的派生。

内存实现按注入的时钟回放判定序列，Redis 实现在测试里用给定的时刻代替 `TIME` 回放。

## 错误码

见 `conventions/error-codes.md` 中 `CACHING_*`。
