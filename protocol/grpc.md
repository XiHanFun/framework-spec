# gRPC 载体

> 规范性。参考实现：`XiHan.Framework.Protocols.Grpc`。一元方法，HTTP/2，protobuf 线格式；`.proto` 由操作契约生成。

## 上下文映射（RFC-0003）

gRPC 元数据就是 HTTP/2 头，复用 HTTP 载体的映射（`protocol/http.md`）：`traceparent`、`baggage`、`authorization`、`accept-language`、`xihan-deadline`。截止时间另接受 gRPC 标准的 `grpc-timeout`（`{数值}{H|M|S|m|u|n}`，相对当前时刻；没有 `xihan-deadline` 时生效）。`xihan-deadline` 读不出也算没有（RFC-0003 规则 8、`protocol/http.md`）；`grpc-timeout` 的数值是 1 到 8 位十进制数字（gRPC 标准），按整串匹配，它读不出、出现多次同样当作没有（2026-11-24 写明，ADR-0276；向量 `conformance/vectors/context/http-deadline.json`）。`grpc-timeout` 换算出的时刻超出时间能表示的范围时截到最远的时刻（2026-11-12 修订，ADR-0203；以前溢出抛异常，调用以 500 结束）。`xihan-deadline` 读不出时宿主应当记一条不含原值的告警并限频，轮到 `grpc-timeout` 而它读不出时同样（2026-11-24 增补，ADR-0279；要求见 `protocol/http.md`「上下文映射」，两个头算同一类告警）；`xihan-deadline` 读得出时不看 `grpc-timeout`，它写成什么都不记。每次调用是一次独立调用：处理器以请求头构造上下文，经完整内核管道。

## 操作映射（RFC-0011）

- 方法名按 `conventions/operation-ids.md`：服务 `{Resource}`（资源段 PascalCase，连字符分段），方法 `{Verb}`（动词 PascalCase）；路径 `/{package}.{Service}/{Method}`，`package` 来自 `XiHan:Protocols:Grpc:Package`（空则无前缀）；显式覆盖 `XiHan:Protocols:Grpc:Methods:<操作 ID>` = `Service/Method`。名字文法 `^[A-Za-z_][A-Za-z0-9_]*$`；不合法或重复即启动失败（`PROTOCOLS_VALIDATION_007` / `PROTOCOLS_CONFLICT_004`）。
- 发布范围：`Expose` 含 `Grpc` 且非 `Stability.Internal` 的操作；必须有 `OperationSchema`，否则启动失败（`PROTOCOLS_VALIDATION_006`）。
- 消息：请求与响应的 JSON Schema 各对应一个 protobuf 消息（名字取 `title`；封闭泛型的 `title` 带实参名——`<外层名>Of<实参名>`，多个实参以 `And` 连接、嵌套递归，如 `PageResultOfUserResponse`，不同实参的同一泛型因此是不同消息；`$defs` 里的每个对象定义一个消息，不是对象的定义——字符串枚举——不建消息，`$ref` 到它的字段按其标量映射）。字段号按 `properties` 的声明顺序从 1 起；JSON 名就是属性名，`.proto` 里的字段名是其 lower_snake_case（proto 推导的 `json_name` 与属性名不同时显式标注）。

| JSON Schema | protobuf | 说明 |
| --- | --- | --- |
| `string` | `string` | `contentEncoding: base64` → `bytes`（JSON 侧 base64） |
| `boolean` | `bool` | |
| `integer` + `format: int32` / `int64` | `int32` / `int64` | 负数按补码 varint |
| `integer` 无格式 | `string` | 十进制文本，JSON 侧为数字（Int128、BigInteger） |
| `number` + `format: float` / `double` | `float` / `double` | |
| `number` 其他（decimal、无格式） | `string` | 十进制文本，JSON 侧为数字 |
| `array` | `repeated T` | 元素只能是标量或消息；数值与布尔打包写出，读取接受打包与不打包 |
| `object` + `additionalProperties` | `map<string, T>` | 值只能是标量或消息；键总是 `string`（JSON 属性名的文本），`propertyNames` 不影响映射（`Dictionary<int, T>` 也是 `map<string, T>`） |
| `$ref` | 消息 | 递归允许；指向字符串枚举这类标量定义时按该标量（`string`），不建 proto enum，线格式不变 |
| `type` 含 `null` / `anyOf` 含 `null` | `optional` | JSON `null` 与缺席等价，不上线 |
| 无约束（`{}`） | `string` | JSON 文本原样；作数组元素或映射值时同样（`JsonArray` → `repeated string`，`JsonObject` → `map<string, string>`，每个元素或值一段 JSON 文本） |

- 线上没有的隐式存在字段按 proto3 默认值补进解码后的 JSON：布尔与数值写零值、`repeated` 写 `[]`、`map` 写 `{}`（契约 Schema 的 `required` 因此在 gRPC 上成立）；字符串、字节与任意 JSON 不补（空串对 date-time、uuid、枚举这类带格式的字符串不是合法值），`optional` 与嵌套消息缺席即缺席；描述里没有的字段号跳过；重复出现的单值字段取最后一个。
- `.proto`（proto3）由同一份消息描述生成，`GET /operations.proto`（`MapXiHanProto()`）发布；同名消息在不同操作里形状不同即启动失败（`PROTOCOLS_CONFLICT_003`）。
- 节点角色（2026-11-30 写明，ADR-0370）：本节点没有 `http` 角色（RFC-0002「节点角色」）时 `MapXiHanGrpc()` 与 `MapXiHanProto()` 都不映射端点，返回不含端点的路由组；没有装配 gRPC 协议特性照样在映射时报出。没有配置节点角色时照常映射。
- 稳定性是 `Deprecated` 的操作，`.proto` 里对应的 `rpc` 带 protobuf 标准的方法选项 `option deprecated = true;`（`google.protobuf.MethodOptions.deprecated`），其余级别不写这个选项（2026-11-24 增补，ADR-0280；以前 `.proto` 里看不出弃用，由它生成的客户端不会给方法加弃用标记）。实现另外发布方法描述（`MethodDescriptorProto`、gRPC 反射）时，同一个选项也要带上。只改描述：弃用的方法照常绑定、照常调用，状态与尾部元数据不变。

## 状态与错误

| 错误 KIND | gRPC 状态 |
| --- | --- |
| VALIDATION | `InvalidArgument` |
| NOTFOUND | `NotFound` |
| CONFLICT | `Aborted` |
| DENIED（`SECURITY_DENIED_001` 未认证、`SECURITY_DENIED_003` 凭据无效、`SECURITY_DENIED_007` 需要二次验证） | `PermissionDenied`（这三个为 `Unauthenticated`，与 HTTP 的 401 对应；`SECURITY_DENIED_007` 2026-11-30 增补，ADR-0365） |
| UNAVAILABLE | `Unavailable` |
| TIMEOUT | `DeadlineExceeded` |
| CANCELLED | `Cancelled` |
| 其他 | `Internal` |

- `grpc-message` 为按 `accept-language` 翻译的文案；尾部元数据 `xihan-error-code` 为框架错误码，`xihan-trace-id` 为 trace-id（成功时也有）。
- 请求不是合法 protobuf 或与 Schema 不符 → `InvalidArgument` + `PROTOCOLS_VALIDATION_005`；嵌套消息超过 64 层（根消息算第 1 层，与 JSON 请求体的深度上限相同）同为 `PROTOCOLS_VALIDATION_005`，在解析之前判定（2026-11-12 修订，ADR-0189；以前递归的消息描述能嵌套到写 JSON 时以非预期异常失败，调用方得到 `Internal`）；响应无法按 Schema 编码 → `Internal` + `PROTOCOLS_UNEXPECTED_001`；应用未就绪 → `Unavailable` + `KERNEL_UNAVAILABLE_001`；未登记的方法 → `Unimplemented`（gRPC 服务端默认）。
