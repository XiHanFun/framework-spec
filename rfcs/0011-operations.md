# RFC-0011 操作契约与 XGI

> 状态：已采纳（2026-10-28 修订：Schema 命名——封闭泛型带实参名、字符串枚举进 `$defs`；2026-10-28 修订：程序集级 Expose 缺省与只读声明；2026-11-01 修订：幂等回放还原响应、契约的权限码装配时核对；2026-11-01 修订：只读契约开只读工作单元；2026-11-01 修订：只读操作里的写入是 500 类缺陷；2026-11-01 修订：一组操作连同归属定义的权限码登记、契约的策略启动时核对；同日再修订：按归属撤回登记、契约的策略在宿主的启动核对里核对；2026-11-04 修订：Schema 的类型映射——任意 JSON 与 `JsonObject` / `JsonArray`，类型按命名空间与元数据名识别；同日再修订：`[JsonIgnore]` 的条件与上下文的 `DefaultIgnoreCondition`、任何键类型的字典按对象与 `propertyNames`、生成器诊断 `XHG006`；2026-11-16 修订：SDK 与宿主共用的内核错误与消息键、没有产出响应的调用；同日再修订：`reason` 的路径写法、未处理异常的键、SDK 的截止时间核对；同日第三次修订：载荷的解码语义与文本、类型不符只带 id、SDK 内置步骤的位置、响应写不出时的结果；2026-11-23 修订：登记表的变更令牌与新增的整组核对；2026-11-24 修订：操作 ID 不超过 128 个字符；2026-11-26 写明：响应里的字符串写不成合法的 JSON 文本（孤立的代理项、不是合法的 UTF-8）即响应写不出；同日再写明：写出的响应文本要过 JSON 文本的共同检查（嵌套 64 层、重复成员），Python 的 `str` 里任何代理项码点都写不出；2026-11-27 写明：为 Schema 校验编出的类型化请求严格编码，有孤立的代理项即 `KERNEL_VALIDATION_001`；同日修订：类型化调用只在描述带 Schema 时编码请求，MCP stdio 按字节分行再严格解码；同日再修订：为 Schema 校验编码类型化请求时浮点是 NaN 或无穷、超过深度上限同样以 `KERNEL_VALIDATION_001` 结束，64 层、最里层有值的照常编出；同日再写明：XGI 入口写不出响应时 Span 与指标记失败；2026-11-30 修订：契约增加二次验证的有效期 `StepUpMaxAge`；2026-12-14 修订：契约增加声明的 HTTP 路由 `HttpRoute`） | 日期：2026-10-22 | 对应 ADR：0034、0041、0064、0071、0073、0080、0081、0085、0233（共用的内核错误）、0235、0236、0251、0276（操作 ID 的上限）、0318（写不成合法 JSON 文本的响应）、0319（写出的响应文本过共同检查）、0320（为 Schema 校验编出的请求严格编码、MCP stdio 严格解码）、0329（类型化请求编不成与原始调用对称）、0341（写不出响应时 Span 与指标记失败）、0365（二次验证）、0388（声明的 HTTP 路由） | 参考实现：`XiHan.Framework.Kernel.Operations` | 一致性：`conformance/vectors/primitives/kernel-messages.json`；`conformance/vectors/primitives/operation-ids.json`；`conformance/vectors/operations/payload-reasons.json` | 一致性档：`core`

## 摘要

业务以操作为单位声明：一个类实现 `IOperation<TRequest, TResponse>`，带操作 ID、稳定性、暴露的协议与授权要求。协议适配器把线上消息翻译成 XGI（XiHan Gateway Interface）请求交给调用器，调用器让它经过完整管道并在 Handle 阶段执行，再把结果翻译回各协议。一份契约，多协议暴露；内核零反射，请求与响应用源生成的 JSON 元数据编解码。

## 操作 ID

见 `conventions/operation-ids.md`：`<resource>.<verb>`，资源是小写复数名词（连字符分隔），动词小写；文法 `^[a-z][a-z0-9]*(-[a-z0-9]+)*\.[a-z][a-z0-9]*(-[a-z0-9]+)*$`（`OperationId`），整个 ID 不超过 128 个字符（`OperationId.MaxLength`，2026-11-24 写明，ADR-0276；以前只有 .NET 有这个上限）。向量 `conformance/vectors/primitives/operation-ids.json`：合法与不合法的 ID，含正好 128 个与 129 个字符的。

## 契约

```csharp
[Operation("orders.create", Stability = Stability.Stable, Expose = Expose.Http | Expose.Mcp, Permission = "orders.write")]
public sealed class CreateOrder : IOperation<CreateOrderRequest, OrderResponse>
{
    public ValueTask<Result<OrderResponse>> HandleAsync(CreateOrderRequest request, InvocationContext context) { … }
}
```

- `IOperation<TRequest, TResponse>.HandleAsync` 返回 `Result<TResponse>`；可恢复失败走 `Result`，不抛异常。成功值不能为 `null`。
- `[Operation]` 是源生成器与工具链的输入，运行期不读；运行期形态是 `OperationContract`：构造只收 `id`，`Stability`、`Expose`、`Policy`、`Permission`、`IsReadOnly`、`StepUpMaxAge`、`HttpRoute` 是可在初始化时设置的字段（缺省 `Stable`、`All`、无、无、按动词推导、无、无），`Policy` 与 `Permission` 二选一，冲突在赋值时即拒绝。`StepUpMaxAge` 是二次验证的有效期（秒，正整数，不是正数在赋值时即拒绝；判定见 RFC-0008「二次验证」，2026-11-30 增补，ADR-0365）；`[Operation]` 上写 `StepUpMaxAge = 300`，0 是缺省、表示没有要求，负数由生成器报 `XHG007`。`HttpRoute` 是这个操作声明的 HTTP 路由，代替推导的那一条（2026-12-14 增补，ADR-0388；以前只能由部署配置覆盖），文本是 `/template`（方法照推导规则）或 `METHOD /template`，方法限 `GET`、`POST`、`PUT`、`PATCH`、`DELETE`、不区分大小写，与模板之间正好一个空格，模板以 `/` 开头，不是这两种写法在赋值时即拒绝；取用的次序见 `conventions/operation-ids.md`。它只给 HTTP 适配器用，不改变其他协议的名字，内核不解释它；写法不对由生成器报 `XHG008`，操作没有暴露给 HTTP 报 `XHG009`。契约以后加字段只加可选的初始化字段，不改构造的参数表，已编译的登记代码继续可用（2026-11-11 修订，ADR-0136）。
- `Expose.All` 冻结为 5.0 的五个协议（`Http`、`Grpc`、`Mcp`、`CommandLine`、`Ai`）：以后新增的协议不在其中，已发布的操作不会因为框架加了协议适配器就自动暴露到新协议上，要在新协议上发布须显式开启（2026-11-11 修订，ADR-0136）。
- 暴露协议的缺省（ADR-0041）：操作没写 `Expose` 时取程序集级 `[assembly: OperationDefaults(Expose = …)]`，程序集也没声明时为 `Expose.All`；生成器把落定的值写进契约，运行期登记表与之一致。生成器诊断 `XHG004`（缺省关闭）在操作依赖隐式的 `Expose.All` 时报告，应用以 `dotnet_diagnostic.XHG004.severity = error` 打开即可强制写明。
- 只读（ADR-0041）：`OperationContract.IsReadOnly` 为真当且仅当动词是 `get` / `list`，或操作以 `ReadOnly = true` 声明了只读的非标准动词（`tree`、`list-online` 等查询变体）；`create` / `update` / `delete` 不能声明只读（生成器 `XHG005`，契约构造抛出 `ArgumentException`）。协议据此推导行为：MCP 的只读与幂等提示（`protocol/mcp.md`）、HTTP 方法（`conventions/operation-ids.md`）；没有约定的 `get-*` / `list-*` 前缀规则，只认显式声明。执行也据此约束（ADR-0073、ADR-0081）：Transaction 阶段为只读操作开只读工作单元，不开数据库事务，写入以 `PERSISTENCE_UNEXPECTED_001` 拒绝（操作实现的缺陷，HTTP 500）；在只读操作里经新的服务作用域调用写操作不受影响（RFC-0005「只读工作单元」「嵌套调用」）。
- 登记：特性在 `Configure` 里 `context.AddOperation<CreateOrder, CreateOrderRequest, OrderResponse>(contract, jsonContext.CreateOrderRequest, jsonContext.OrderResponse)`；操作按作用域注册到容器，描述进入 `OperationRegistry`（ID 唯一，容量 10000）。契约的 `permission` 必须是已登记于 `PermissionRegistry` 的权限码（ADR-0071）：装配完成时一次核对，未登记即启动失败（`KERNEL_VALIDATION_005`）；装配完成之后的登记（插件握手之后）在登记时返回同一个错误。登记表与它核对的 `PermissionRegistry` 在构造时绑定（`new OperationRegistry(permissions)`）。`OperationRegistry.AddRange(owner, operations, permissions)` 一次登记一个归属（特性或插件的清单 ID，每个操作的 `OwnerId` 都必须是它，否则 `ArgumentException`）的一组操作连同它定义的权限码，全进或全不进（ADR-0080）：权限码先登记（同组的操作可以引用它们），操作同批或与已登记的重复、整批超出容量、声明的权限码重复或超出容量、装配完成之后权限码未登记、挂上的核对不通过，都返回第一项的失败，已写进的权限码撤回，两个登记表都不变；插件握手声明的操作与清单声明的权限码经它登记（`plugin/invocation.md` §1）；`Add` 是只有一个操作、没有权限码、归属取操作自己的 `OwnerId` 的特例。权限码登记时记下归属（`PermissionRegistry.Add(owner, permission)` / `AddRange(owner, permissions)`；`FeatureContext.AddPermission` 的归属是特性的清单 ID）。
- 按归属撤回（ADR-0085）：`OperationRegistry.RemoveOwnedBy(owner)` 在登记表的锁里一次撤回该归属登记的全部操作与权限码（先操作、后经 `PermissionRegistry.RemoveOwnedBy(owner)` 撤回权限码），与登记一样在锁里一次完成、全有或全无，与并发的登记互斥（登记失败只会是操作重名，不会撞上撤回了操作、还留着权限码的半组）；读取不取锁，按 ID 查找的调用看到的每个操作要么还登记着、要么已撤回；返回撤回的操作数，没有登记过的归属什么都不做。撤回不经过挂上的核对，也不连带别的归属：别的归属的操作引用了被撤回的权限码时照旧登记着，调用时按策略不存在拒绝（RFC-0008「授权」第 2 条）。撤回之后按 ID 调用该操作返回 `KERNEL_NOTFOUND_001`，同一归属可以再次 `AddRange` 登记。插件宿主卸载插件时经它撤回（`plugin/invocation.md` §1）；特性在配置阶段的登记不撤回。
- `OperationRegistry.Enforce(check)` 供容器建好才有判定依据的子系统挂核对：在同一个锁里核对已登记的全部操作并挂上，返回不通过的操作，此后每次登记的每一项都经过它。`policy` 是策略名：授权能力在宿主的启动核对里经 `Enforce` 核对已登记的操作，此后登记的逐个核对，不存在即 `SECURITY_VALIDATION_004`（RFC-0008「授权」第 4 条）。
- `OperationRegistry.EnforceAdditions(check)`（2026-11-23 修订，ADR-0251）挂要把一组新增与已登记的放在一起比较的核对（推导出的 HTTP 路由、MCP tool 名不能重复）：`check(已登记的, 新增的)` 在登记表的锁里调用，挂上时以（空、已登记的全部）核对一次并返回结果，此后每次 `AddRange` 在写入之前以（当时已登记的、这一组）核对，不通过即整组不登记、已写进的权限码撤回，返回核对给出的错误。逐项的 `Enforce` 看不到同一组里的其他项，这类约束不能用它。
- 变更令牌（2026-11-23 修订，ADR-0251）：`OperationRegistry.GetChangeToken()` 返回 `IChangeToken`，登记表的内容每变一次就触发一次——`AddRange` 写入了操作或权限码、`RemoveOwnedBy` 撤回了操作或权限码；登记失败、空组、没有登记过的归属不触发。触发之后再取得到的是新令牌。令牌在登记表的锁外触发，回调里可以读登记表，也可以再登记。协议适配器据此让发布的端点、文档与 tool 表跟随登记表（`protocol/http.md`、`protocol/mcp.md`）。
- 启动核对（ADR-0085）：特性在 `Configure` 里以 `FeatureContext.AddStartupCheck(check)` 登记要等容器建好才能做的装配核对。宿主启动应用时，内核在容器建好之后、第一个特性启动之前按登记顺序各执行一次，任一抛出即终止启动（异常原样抛出，不包成 `KERNEL_HOSTING_002`），之后的核对与全部特性都不再执行；重复启动时只执行一次。启动核对不归内核的失败策略（`XiHan:Kernel:FailurePolicy`）管：它核对的是装配错误（引用了不存在的东西），隔离哪个特性都修不好，与装配完成时的权限码核对（`KERNEL_VALIDATION_005`）一样直接终止。`Kernel.Generators` 从 `[Operation]` 生成这段登记代码（`GeneratedOperations.Add<类名>` 与 `AddGeneratedOperations`）与 Schema，特性只写 `context.AddGeneratedOperations()`。
- `OperationDescriptor`：契约、归属特性、实现/请求/响应类型、可选的 `OperationSchema`，以及不经反射的 `DecodeRequest`、`EncodeResponse`、`ExecuteAsync`。
- `OperationSchema`：请求与响应的 JSON Schema（draft 2020-12）文本，两段都必须是 JSON 对象。根 `title` 与 `$defs` 定义名取类型名，封闭泛型为 `<外层名>Of<实参名>`（多个实参以 `And` 连接、嵌套递归，如 `PageResultOfUserResponse`、`EnvelopeOfListOfUserResponseAndInt32`；数组加 `Array`，可空值类型加 `Nullable` 前缀，基元类型用 CLR 名），不同实参的同一泛型是不同的 Schema；属性名按序列化上下文的命名策略，`required` 为不可空且无默认值的属性（序列化可能省略的除外，见下文「忽略条件」），嵌套对象进 `$defs`，枚举按整数（`JsonStringEnumConverter` 时按字符串：进 `$defs/<枚举类型名>` 为 `type: string` + `enum`，属性以 `$ref` 引用，可空为 `anyOf` 带 `null`）。类型映射：`string` / `char` → `string`，`bool` → `boolean`，`byte` / `sbyte` / `short` / `ushort` / `int` / `uint` → `integer` + `int32`，`long` / `ulong` → `integer` + `int64`，`float` / `double` / `decimal` → `number` + `float` / `double` / `decimal`，`Int128` / `UInt128` / `BigInteger` → 无格式的 `integer`，`Half` → 无格式的 `number`，`Guid` → `uuid`，`DateTime` / `DateTimeOffset` → `date-time`，`DateOnly` → `date`，`TimeOnly` → `time`，`TimeSpan` → `duration`，`Uri` → `uri`（都是 `type: string` 加 `format`），`byte[]` → `string` + `contentEncoding: base64`；字典（实现 `IDictionary<TKey, TValue>` 或 `IReadOnlyDictionary<TKey, TValue>`，任何键类型，与 System.Text.Json 一样写成 JSON 对象）→ `object` + `additionalProperties`，键不是字符串时按 System.Text.Json 写出的属性名在 `propertyNames` 里写明键的文本形式：有符号整数（`sbyte` 到 `long`、`Int128`）`pattern: ^-?[0-9]+$`，无符号整数（`byte` 到 `ulong`、`UInt128`）`pattern: ^[0-9]+$`，`float` / `double` / `decimal` / `Half` `pattern: ^-?[0-9]+(\.[0-9]+)?([eE][+-]?[0-9]+)?$`，`bool` 为 `enum: ["True", "False"]`，`char` 为 `minLength: 1` + `maxLength: 1`，枚举为成员名的 `enum`（不论枚举值是否按字符串序列化；有 `DictionaryKeyPolicy` 时按它改写），`Guid` / `DateTime` / `DateTimeOffset` / `DateOnly` / `TimeOnly` / `TimeSpan` / `Uri` 为与值相同的 `format`；`object`、`Version` 与带 `[JsonConverter]` 的键不加约束。System.Text.Json 不支持的键类型（记录、类、其他结构、`Nullable<T>`、`BigInteger` 等，运行期抛出 `NotSupportedException`）照写为 `object` + `additionalProperties`、不写 `propertyNames`，生成器报警告 `XHG006`；键类型带 `[JsonConverter]` 或上下文登记了 `Converters` 时不报（转换器可能实现了属性名的读写）；其他集合（数组与实现 `IEnumerable<T>` 的类型，字符串除外）→ `array` + `items`；任意 JSON（`object`、`JsonElement`、`JsonDocument`、`JsonNode` 及其派生的 `JsonValue`）→ 不加约束的 `{}`，`JsonObject` 按字典为 `object` + `additionalProperties: {}`，`JsonArray` 按集合为 `array` + `items: {}`，节点类型不按属性展开、不进 `$defs`。可空（可空标注或 `Nullable<T>`）不改变形状，只在 `type` 里加 `null`（`$ref` 为 `anyOf` 带 `null`，`{}` 本来接受 `null`，不变）。类型按所在命名空间与元数据名识别，可空标注、别名与泛型实参不影响识别；别的命名空间里的同名类型是普通对象。忽略条件（与 System.Text.Json 一致）：属性的条件取它的 `[JsonIgnore]`（不写 `Condition` 即 `Always`），没有时取序列化上下文的 `DefaultIgnoreCondition`（`[JsonIgnore(Condition = Never)]` 覆盖它）；`Always` 的属性不进 Schema，其余条件下属性照常出现在 `properties` 里，只是可能被省略的不进 `required`——`WhenWriting`（只读入）与 `WhenReading`（只写出）总有一个方向没有它，`WhenWritingDefault` 下值类型取默认值（0、false、空 `Guid`）时不写出；不可空的引用按可空契约不会是 null，`WhenWritingDefault` / `WhenWritingNull` 不改变它的必填，可空的属性本来就不必填。不进 `required` 优先于 `required` 修饰符、位置记录与 `[Required]`，其他约束照常。同一类型在请求与响应里是同一份 Schema（OpenAPI 组件与 protobuf 消息按名字合并），所以按方向的忽略条件不拆成两份形状。请求类型属性（含位置记录的主构造参数）上的 DataAnnotations 折进 Schema：`[Required]` 进 `required` 并去掉可空（字符串还加 `minLength: 1`，`AllowEmptyStrings = true` 除外），`[Range]` → `minimum` / `maximum`，`[StringLength]` / `[MinLength]` / `[MaxLength]` / `[Length]` → 字符串的 `minLength` / `maxLength` 或集合的 `minItems` / `maxItems`，`[RegularExpression]` → `pattern`；其他注解（`[EmailAddress]` 等）不折。XML 文档注释折进 `description`（ADR-0052）：根与 `$defs` 里的对象、枚举取类型的 `<summary>`，属性取属性的 `<summary>`，没有时取位置记录主构造参数在类型上的 `<param>`；`<see cref>` 取最后一段名字，`<see langword>`、`<c>`、`<paramref>`、`<typeparamref>` 取文本，空白折叠成一个空格；项目没有生成文档注释（`GenerateDocumentationFile`）或没有注释时不写。生成器产出，手写登记可省略；协议适配器据此发布描述（HTTP 的 OpenAPI、MCP 的 tool 描述）。

## XGI 消息

```text
OperationRequest  = Id (操作 ID) + Payload (请求类型的 UTF-8 JSON；空等价于 {})
OperationResponse = Outcome (Result) + Payload (成功时响应类型的 UTF-8 JSON；失败为空)
```

JSON 是 XGI 的规范编码；gRPC 等二进制协议在适配器里转换（`Protocols.Grpc` 以 `OperationSchema` 为 protobuf 描述，在线格式与 JSON 之间转换，`.proto` 由同一份描述生成；见 `protocol/grpc.md`），或走类型化入口避免中间编码。

## 调用器

`IOperationInvoker`：

| 方法 | 语义 |
| --- | --- |
| `InvokeAsync(context, OperationRequest)` | 未登记返回 `KERNEL_NOTFOUND_001`（不进管道）；否则把描述与载荷放进上下文，经 `App.InvokeAsync` 走完整管道，Validate 阶段校验并解码，Handle 阶段执行、编码 |
| `ExecuteAsync(context, OperationRequest)` | 调用方已在管道里（宿主端点）：上下文里已有 Validate 阶段解码的请求就直接执行，否则解码后执行，编码并写入上下文结果 |
| `InvokeAsync<TRequest, TResponse>(context, id, request)` / `ExecuteAsync<…>` | 类型化入口，不经 JSON；类型与登记不符返回 `KERNEL_VALIDATION_002`；`InvokeAsync` 把请求对象放进上下文，Validate 阶段按序列化元数据编码一次再校验 Schema |

规则：

1. 描述在管道开始前进入上下文（`context.SetOperation`）。Authorize 阶段没有显式授权要求时按契约的 `permission` / `policy` 判定（`Security.Abstractions.AuthorizationMiddleware`）。
2. 载荷不合法（非 JSON、`null`、类型不匹配）返回 `KERNEL_VALIDATION_001`，不执行操作。JSON 错误的 `reason` 只写路径（`$.quantity`），不带目标类型名（2026-11-04 修订，ADR-0124）。路径的写法（2026-11-16 写明，ADR-0235，照 System.Text.Json 的实测）：
   - 载荷是 `null`、不是对象，或根上就不合时写 `$`。以前 .NET 对 `null` 写英文短语 `the payload is null`。
   - 某个值的类型不符时写它的路径：从 `$` 起，成员写 `.名字`，数组下标写 `[i]`，如 `$.lines[1].quantity`。成员名含下列任一字符时写 `['名字']`，名字原样、不转义，如 `$['unit price']`：`.`、空格、`'`、`/`、`"`、`[`、`]`、`(`、`)`、`\`、制表符、换行、回车、换页、退格、U+0085、U+2028、U+2029。其余字符照写，含 `-`、`:`、`{`、`,`、汉字与其他控制字符，如 `$.unit-price`；空的成员名写成 `$.`。
   - 解码先过 RFC-0001「JSON 文本」的共同检查（2026-11-16 修订，ADR-0236）：语法错误（截断、多余的逗号、BOM、嵌套超过 64 层、非法 UTF-8、孤立的代理项）一律写 `$`；任何一层有重复成员时写第一处重复的路径，不论它在已知成员、未知成员还是任意 JSON 里，也先于其他问题。以前语法错误只要求以 `$` 开头，重复成员 System.Text.Json 取最后一个。
   - 通过检查后按请求类型解码（2026-11-16 写明，ADR-0236，照 System.Text.Json 的缺省读取选项）：成员名区分大小写；未知成员忽略；数字不从字符串读，字符串也不从数字读；整数不接受小数点与指数（`1.0`、`1e2` 都不是整数），超出类型的范围即不符；浮点接受整数写法，上溢为无穷，下溢为 0。
   - `null`：字符串、数组、对象与任意 JSON 类型的成员与数组项接受 `null`，等于没有值；整数、浮点与布尔（含它们的数组项与字典值）不接受，按类型不符写它的路径。
   - 必填：请求类型声明为必填的成员（C# 的 `required`、Rust 不带缺省值的成员、Python 没有缺省值的字段等，各 SDK 在 README 写明）缺少时，在所在对象结束时报该对象的路径（根上为 `$`，嵌套时如 `$.inner`）；只要求出现，值为 `null` 也算出现。没有声明为必填的成员缺少时取缺省值。
   - 顺序：按文本顺序报第一处类型不符；缺少成员在所在对象结束时才发现，所以写在它前面的类型不符先报，嵌套对象里缺少的成员先于外层后面的类型不符。
   - 契约要求的成员另由宿主的 Schema 校验报 `KERNEL_VALIDATION_003`（「校验」）。
   - 载荷的文本（2026-11-16 写明，ADR-0236）：请求与响应由各语言按请求与响应类型的序列化写出，接收方按 JSON 值读。空白、成员顺序、字符串的转义与数字的写法（`2` 与 `2.0`、`1E+17` 与 `100000000000000000`）都不是契约，按声明的类型解码时结果相同。类型化的浮点成员是 NaN 或无穷时写不出（见规则 10 的「编码」），不写成 `null` 或字符串；字符串有孤立的代理项（或不是合法的 UTF-8）时同样写不出，不写成 U+FFFD 或转义（2026-11-26 写明，ADR-0318）；写出的整段响应文本还要过 RFC-0001「JSON 文本」的共同检查，嵌套超过 64 层或任何一层有重复的成员名同样写不出，由写出的一方在本地失败，不交给接收方去拒绝（2026-11-26 再写明，ADR-0319）；无类型的值（错误细节、模板参数）才按值模型写成字符串。
   - 任意 JSON 类型的成员原样保留读到的值：数字保留精确值（`1e400`、超出双精度的整数、`2.0` 与 `2` 的区别），写回时与读到的 JSON 值相等，不变成 `null`、无穷或近似值。
   - 向量 `conformance/vectors/operations/payload-reasons.json` 用三个各语言都能声明的请求类型（整数字典、带明细数组的订单、带必填成员与各种取值的 `profile`）给出载荷与期望的 `reason`，`null` 表示解码成功。
3. 解码后的请求对象与执行成功的响应对象记录在上下文（`FindOperationRequest` / `FindOperationResponse`），供 Validate、Egress 与适配器使用；原始载荷记录在 `FindOperationPayload`。
4. 宿主端点的载荷在 Validate 阶段才读（2026-11-12 修订，ADR-0176）：`Protocols.Http` 的端点元数据携带 `OperationPayloadBinder`，`UseXiHan()` 不在进管道前读请求体，只把它包成载荷来源 `OperationPayloadSource` 放进上下文（`SetOperationPayloadSource`）；内置的 `ValidationMiddleware` 先经 `ResolveOperationPayloadAsync` 读一次（把路由值、请求体与查询串绑定为载荷放进上下文），再校验 Schema 并解码。Validate 排在 Resilience、Authenticate、Tenant 与 Authorize 之后，被限流、没有认证或没有权限的调用不会让宿主缓冲请求体；读取失败（请求体超过上限、不是 JSON）是调用的失败结果，与其他失败一样写成 Problem Details。关掉内置中间件、没有 Validate 阶段时，执行操作的端点自己解析载荷来源。端点内 `ExecuteAsync` 用 Validate 阶段解码好的请求。
5. 操作抛出的异常由 Observe 阶段翻译为 `KERNEL_UNEXPECTED_001`，与普通调用一致。
6. 宿主端点可用 `OperationDescriptor` 作为端点元数据，`Hosting.AspNetCore` 的 `UseXiHan()` 在构造上下文时把它放入上下文，端点内再 `ExecuteAsync`。
7. 响应过滤（ADR-0061）：操作成功后、响应对象写进上下文之前，调用器从调用的服务作用域里取出全部 `IOperationResponseFilter`（任意生命周期），按登记顺序调用 `FilterAsync(context, descriptor, response)`，后一个拿到前一个的输出，最后的对象才写进上下文。
   - 四个入口（`InvokeAsync` / `ExecuteAsync` 的 XGI 与类型化形式）都经过它，HTTP、gRPC、MCP 编码出去的与类型化调用拿到的都是过滤后的响应。
   - 过滤器返回的对象必须是操作响应类型的实例（可以是新实例），否则抛出 `InvalidOperationException`，与过滤器自己抛出的异常一样由 Observe 阶段翻译为 `KERNEL_UNEXPECTED_001`。
   - 失败的调用不过滤；没有登记过滤器时不解析、不分配。
   - 用途是按调用者裁剪响应（字段级权限的掩码等）；改变响应结构或失败语义不在此列。
8. 幂等回放（RFC-0006，ADR-0064）：Idempotency 阶段回放成功的操作调用时，把记录的响应经 `OperationDescriptor.DecodeResponse`（`EncodeResponse` 的逆，缺省按 `ResponseInfo` 解码；插件代理原样包成载荷）解码后写进上下文，Handle 不执行。
   - `InvokeAsync` 的两种入口照常从上下文取响应：XGI 返回同样的载荷，类型化返回同样的响应对象，不是空载荷或 `KERNEL_UNEXPECTED_001`。
   - 宿主端点不执行时由宿主写出：`Protocols.Http` 把写出方式（`OperationResponseWriter`：状态码、内容类型与正文）挂在端点元数据上，`UseXiHan()` 在管道成功结束、响应未开始而上下文里有响应对象时用它写出，与端点执行时写出的一致。
   - 回放不再经过响应过滤：记录里的响应在首次调用时已经过滤，回放给的是同一个（租户、主体、键）。
9. 没有产出响应（2026-11-16 写明，ADR-0233）：管道以成功结束，上下文里却没有响应，说明某个中间件以成功短路、Handle 没有执行，而且这不是幂等回放。这时两种 `InvokeAsync` 入口都返回 `KERNEL_UNEXPECTED_001` + `kernel.operation.no_response`，不返回成功的空载荷，也不返回未初始化的结果。以前 Go SDK 返回 OK 加空载荷，各 SDK 的做法不一。
10. 语言 SDK 的范围：语言 SDK 的调用器必须实现规则 1、2、5 与 9、类型化入口与本节的错误。规则 5 在 SDK 里由调用器承担：处理器或中间件抛出的异常（Rust 的 panic）翻译为 `KERNEL_UNEXPECTED_001` + `kernel.invocation.unhandled_exception`，没有参数，异常是框架异常（带错误码的配置或编程错误）时它的错误放进 `inner`，与 .NET 的 Observe 阶段一致；取消不按异常翻译，按 RFC-0003 第 1 条归因。SDK 的调用器带三个内置步骤，在管道里的位置与 .NET 的内置中间件相同（2026-11-16 修订，ADR-0236；ADR-0235 曾写成在第一个中间件之前核对截止时间，比 .NET 早过了 Ingress 与 Observe 阶段），都按归属 `xihan.kernel.core` 放在所在阶段的 `Beginning`，与同位置的其他中间件按 RFC-0004 的规则排序：
    - Observe 阶段：异常翻译（规则 5），只接住排在它之后的中间件与处理器抛出的异常；排在它之前的（Ingress 阶段，或 Observe 阶段 `Beginning` 上归属排在 `xihan.kernel.core` 之前的）抛出的异常原样交给调用方，与 .NET 一致。
    - Resilience 阶段：截止时间。进入时已到即以 `KERNEL_TIMEOUT_001` + `kernel.invocation.deadline_before_start` 结束，后面的中间件与处理器不执行；构造上下文时不做这项判断，进入时不核对取消。途中的超时与取消按 RFC-0003 第 1 条归因。
    - Validate 阶段：解码（规则 2）。原始调用在这里把载荷解码成请求，失败即以 `KERNEL_VALIDATION_001` 结束；类型化调用跳过。
    - 调用器在进入管道之前只做两项核对，未登记（`KERNEL_NOTFOUND_001`）先于类型化调用的类型不符（`KERNEL_VALIDATION_002`）；几种失败同时成立时按这个顺序与管道里的位置先后报第一个。
    - 编码：XGI 入口在管道结束之后把响应对象编码成载荷，中间件看到的是编码之前的结果；写不出时 .NET 的 `xihan.invoke` 与两个指标按调用方拿到的结果记失败（RFC-0023「内核的遥测」第 3 条，2026-11-27 写明，ADR-0341）。写不出时（类型化的浮点成员是 NaN 或无穷，响应里有序列化不支持的值）以 `KERNEL_UNEXPECTED_001` + `kernel.invocation.unhandled_exception` 结束，异常是框架异常时它的错误放进 `inner`，不抛给调用方，响应没有载荷（2026-11-16 写明，ADR-0236；以前 .NET 把序列化的异常抛给调用方，TypeScript 把 NaN 写成 `null`）。写不成合法的 JSON 文本（RFC-0001「JSON 文本」）同样是写不出：响应里的字符串（成员名与值，含字典的键）有孤立的代理项（以 UTF-16 存放字符串的语言与 Python 的 `str`），或者在以字节存放字符串的语言（Go、PHP）里不是合法的 UTF-8（RFC-0001「写出与转交」）。这时不写成 U+FFFD，也不写成 `\ud800` 这样的转义，结果同上，不带 `inner`；.NET 的 XGI 入口（`OperationInvoker`）与 SDK 相同，插件一侧照这一条把写不出的应答报给宿主（`plugin/invocation.md` §1；2026-11-26 写明，ADR-0318；以前各家不一：.NET 与 Go 写成 U+FFFD 照常成功，TypeScript 与 Python 写成转义，插件交回之后由宿主以 `PLUGINS_UNEXPECTED_001` 拒绝，Java 在本地失败）。写出的整段文本还要过 RFC-0001「JSON 文本」的共同检查（语法、嵌套不超过 64 层、合法的 UTF-8 与 Unicode、任何一层没有重复的成员名），没过同样是写不出，结果同上，不带 `inner`，宿主与 SDK 相同。按类型写出的序列化器不一定拦得住这些：自定义的写法（转换器、`MarshalJSON`、`toJSON`）、原样嵌进去的 JSON 文本（`json.RawMessage`、`RawValue` 一类，嵌进去之后的层数从响应的根算起）、成员名的命名策略与扩展数据都可能写出超过 64 层或有重复成员的文本；可以写完之后核对整段文本，也可以边写边核对，结果相同（2026-11-26 再写明，ADR-0319；以前只写了字符串，各家核对的范围不一：Go 与 Java 写完之后过共同检查，.NET 只有 System.Text.Json 的深度上限、不查重复成员，TypeScript、Python、Rust 与 PHP 不查深度（PHP 在 512 层以内照写），前三者也不查重复成员，这样的应答交回之后由宿主以 `PLUGINS_UNEXPECTED_001` 拒绝）。Python 的 `str` 以码点存放，里面任何代理项码点（U+D800–U+DFFF）都写不出，成对出现的两个也一样：它们不是一个字符，`str` 严格编码成 UTF-8 时编码不成，读取一侧也按不合法的文本处理（RFC-0001「JSON 文本」，ADR-0301）；不把它们合成一个字符写出，也不写成 `\ud83d\ude00` 这样的一对转义（2026-11-26 写明，ADR-0319）。
    - 宿主能力：Schema 校验与 `IValidatableObject`（「校验」）、响应过滤（规则 7）、幂等回放（规则 8）与宿主端点（规则 4、6）是宿主能力，SDK 可以不提供；提供时按本文的规则。

## 校验

Validate 阶段的内置中间件 `ValidationMiddleware`（内核，`KernelOptions.UseBuiltInMiddleware` 控制）对带操作描述的调用按序执行，任一步失败即以 VALIDATION 种类的结果结束调用、不进 Idempotency / Transaction / Handle：

1. 取 JSON 载荷：原始调用用上下文里的载荷（空载荷视为 `{}`）；类型化调用只有请求对象，描述带 `OperationSchema` 时按描述的 `RequestInfo` 编码一次，只为下一步的 Schema 校验，没有 Schema 时不编码（2026-11-27 修订，ADR-0320；以前没有 Schema 也编码一次，编出的不用，请求写不出时照样失败）；都没有（插件代理的类型化调用）则跳过 Schema 校验。编码是严格的（RFC-0001「写出与转交」）：请求里的字符串（成员名与值，含字典的键）有孤立的代理项即编不成，以 `KERNEL_VALIDATION_001` 结束，`reason` 为 `$`，与原始调用里同样的请求（载荷里是转义出的孤立代理项，第 2 步的共同检查报 `$`）结果相同（2026-11-27 写明，ADR-0320；以前 .NET 写成 U+FFFD，Schema 校验的是另一份请求，操作照常执行）。序列化器写不出的同样以 `KERNEL_VALIDATION_001` 结束，`reason` 为 `$`，与原始调用里同样的内容相同（2026-11-27 修订，ADR-0329；以前按未处理的异常结束（规则 5），HTTP 500 一类）：浮点成员是 NaN 或无穷（JSON 没有这样的数，原始调用的载荷里写成 `NaN` 这样的字面量是语法错误，第 2 步的共同检查报 `$`），超过序列化上下文的深度上限（原始调用按同一个上下文解码时报 `$`）。层数照原始调用的读取：嵌套 64 层、最里层有值的请求编得出，原始调用里同样的 64 层读得进（2026-11-27 修订，ADR-0329；以前 .NET 的 System.Text.Json 写到第 64 层的值就失败，按未处理的异常结束）。编出的文本有重复成员或超过 64 层，照旧由第 2 步的共同检查报出。
2. 描述带 `OperationSchema` 时按请求 Schema 校验载荷：支持 `type`（含 `[type, "null"]`）、`properties`、`required`、`additionalProperties`、`items`、`enum`、`const`、`anyOf` / `oneOf` / `allOf`、`$ref`（`#/$defs/…`）、`minimum` / `maximum` / `exclusiveMinimum` / `exclusiveMaximum`、`minLength` / `maxLength`、`pattern`、`minItems` / `maxItems`；`format`、`propertyNames` 等其他关键字不断言（字典键的文本不合法时在解码时失败，返回 `KERNEL_VALIDATION_001`）。违规以 `$.path: reason` 列在 `KERNEL_VALIDATION_003` 的 `violations` 细节里（最多 32 条），`reason` 是第一条；载荷不是 JSON 返回 `KERNEL_VALIDATION_001`。
3. 解码（原始调用）并记录请求对象；请求实现 `IValidatableObject` 时调用 `Validate(ValidationContext)`（上下文带请求类型名与调用作用域的服务提供器），每条 `ValidationResult` 按成员名列为违规，返回 `KERNEL_VALIDATION_004`。`ErrorMessage` 是应用文案，应用按 RFC-0010 用消息键取（`key.L()`）。

`ExecuteAsync` 不经管道，不校验；需要校验的宿主路径按规则 4 先绑定载荷再进管道。

## 协议映射

见 `conventions/operation-ids.md` 的默认推导与显式覆盖；`Expose` 决定适配器是否发布该操作（`Ai` 让它成为 `ai.tools@1` 目录里的模型工具，RFC-0022）；`Stability.Internal` 的操作不对外发布。适配器发布描述文档时（如 `Protocols.Http` 的 `MapXiHanOpenApi()`、`Protocols.Mcp` 的 `tools/list`）只读登记表与 `OperationSchema`，不读源码、不反射类型。

面向人的操作标题与描述不写在契约里：放在消息目录，键为 `<操作 ID>.title` 与 `<操作 ID>.description`（ID 里的 `-` 换成 `_`，如 `order_lines.list.description`），由适配器按调用方区域取出（MCP tool 的 `title` / `description`，OpenAPI 的 `summary` / `description`）；没有就不给。标题是一个短语（如「删除订单行」），描述写行为与规则，不写授权要求：授权要求由适配器按契约统一呈现。

## 源生成器

`Kernel.Generators` 以分析器形式引用（`OutputItemType="Analyzer" ReferenceOutputAssembly="false"`），不进入运行时依赖；输入是 `[Operation]` 类与项目里标注 `[JsonSerializable]` 的 `JsonSerializerContext`，输出在 `RootNamespace` 下的 `GeneratedOperations`。诊断：`XHG001` 未实现 `IOperation<TRequest, TResponse>`、`XHG002` 请求或响应类型未被任何序列化上下文登记、`XHG003` 操作 ID 不合文法，`XHG008` `HttpRoute` 的写法不对，`XHG009` 声明了 `HttpRoute` 而没有暴露给 HTTP（后两个 2026-12-14 增补，ADR-0388）；任一诊断成立时不为这个操作生成代码。`XHG006`（警告）请求或响应里有 System.Text.Json 不支持的字典键类型，代码照常生成。生成的代码里命名空间、类型名与序列化上下文的属性名是 C# 关键字时带 `@`。

## 错误码

| 错误码 | 消息键 | 参数 | 含义 |
| --- | --- | --- | --- |
| `KERNEL_NOTFOUND_001` | `kernel.operation.unknown` | `id` | 操作未登记 |
| `KERNEL_VALIDATION_001` | `kernel.operation.invalid_payload` | `id`、`reason` | 操作载荷不合法；`reason` 只写出错位置的 JSON 路径（规则 2） |
| `KERNEL_VALIDATION_002` | `kernel.operation.type_mismatch` | `id` | 类型化调用的请求或响应类型与登记不符。只带 `id`（2026-11-16 修订，ADR-0236）：以前带实现语言里的类型名 `expected` / `actual`，各语言写不出同样的参数 |
| `KERNEL_VALIDATION_003` | `kernel.operation.schema_violation` | `id`、`reason`；细节另有 `violations` | 请求不符合契约的 Schema（宿主能力，见「校验」） |
| `KERNEL_UNEXPECTED_001` | `kernel.operation.no_response` | `id` | 管道以成功结束而没有响应（规则 9） |
| `KERNEL_UNEXPECTED_001` | `kernel.invocation.unhandled_exception` | 无；框架异常的错误在 `inner` | 处理器或中间件抛出了异常（规则 5、10） |
| `KERNEL_OPERATION_001` | `kernel.operation.duplicate` | `id`、`owner` | 操作 ID 重复登记（配置期） |
| `KERNEL_OPERATION_002` | `kernel.operation.registry_full` | `capacity` | 操作登记表已满（配置期，容量 10000） |

截止时间与取消的错误（RFC-0003 第 1 条、RFC-0004）与操作共用同一组码：`KERNEL_TIMEOUT_001` + `kernel.invocation.deadline_exceeded`，调用开始时截止时间已过用 `kernel.invocation.deadline_before_start`；`KERNEL_CANCELLED_001` + `kernel.invocation.cancelled`。这些都没有参数。

SDK 与宿主共用这张表（2026-11-16 修订，ADR-0233）。以前键与参数只在 .NET 的语言文件里，Go SDK 把载荷不合法写成了宿主目录里没有的 `kernel.operation.payload_invalid`，宿主翻译不出来。错误码、消息键、参数名与 en-US 模板逐字列在向量 `conformance/vectors/primitives/kernel-messages.json` 里，en-US 模板以 .NET 的 `Localization/en-US.json` 为准。SDK 自带的默认英文模板必须与向量一致，宿主收到插件的错误后按键用自己的目录翻译。配置期的两个错误怎么交给调用方（返回结果还是抛出）属于各语言自选的形态，码、键与参数不变。
