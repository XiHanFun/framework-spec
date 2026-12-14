# 操作 ID

```text
OperationId = Resource "." Verb
Resource    = 小写复数名词，连字符分隔（orders、order-lines）
Verb        = 小写动词（create、get、list、update、delete、cancel、...）
```

示例：`orders.create`、`orders.get`、`order-lines.list`。

整个 ID 不超过 128 个字符（2026-11-24 写明，ADR-0276；.NET 的 `OperationId.MaxLength` 一直是 128，规范没写，各语言 SDK 与清单 Schema 都不设上限）。文法只含 ASCII 字符，字符数就是 UTF-8 字节数；正则见 RFC-0011「操作 ID」，按整串匹配（RFC-0001「文法的匹配」）。操作契约、调用请求、清单的 `contributes.operations` 与插件握手声明的操作都用这一条规则：129 个字符的 ID 别处都合文法也不合法。向量 `conformance/vectors/primitives/operation-ids.json`。

## 协议映射（默认推导，可显式覆盖）

| 动词 | HTTP | gRPC | MCP tool |
| --- | --- | --- | --- |
| `create` | `POST /{resource}` | `{Resource}.Create` | `{resource}_create` |
| `list` | `GET /{resource}`；请求带嵌套对象时 `POST /{resource}:list` | `{Resource}.List` | `{resource}_list` |
| `get` | `GET /{resource}/{id}`；请求不含 `id` 时 `GET /{resource}`；请求带嵌套对象时 `POST …:get` | `{Resource}.Get` | `{resource}_get` |
| `update` | `PUT /{resource}/{id}`；请求不含 `id` 时 `PUT /{resource}` | `{Resource}.Update` | `{resource}_update` |
| `delete` | `DELETE /{resource}/{id}`；请求不含 `id` 时 `DELETE /{resource}`；请求带嵌套对象时 `POST …:delete` | `{Resource}.Delete` | `{resource}_delete` |
| 其他 | `POST /{resource}/{id}:{verb}`；请求不含 `id` 时 `POST /{resource}:{verb}`；契约声明只读（RFC-0011）且请求没有嵌套对象时改用 `GET`（`GET /{resource}:{verb}`、`GET /{resource}/{id}:{verb}`，Google AIP-136） | `{Resource}.{Verb}` | `{resource}_{verb}` |

HTTP 路由按请求对象是否声明 `id` 属性（序列化名，不分大小写）分实例级与集合级：有 `id` 的路径带 `/{id}` 段（`GET /orders/{id}`、`POST /orders/{id}:cancel`），没有的落在集合或单例资源上（`GET /profile`、`PUT /profile`、`POST /orders:export`；Google AIP 的两种形态）。`create` 与 `list` 恒为集合级。GET / DELETE 不读请求体，`get` / `list` / `delete` 的请求带嵌套对象字段（对象、字典、元素是对象的集合，如分页请求的 `page` 与 `conditions`）时进不了查询串，改用 POST 自定义动词（`POST /orders:list`、`POST /orders/{id}:get`）。两个操作推导出同一条路由（如无 `id` 的 `get` 与 `list`）时 HTTP 适配器启动失败（`PROTOCOLS_CONFLICT_002`），用显式覆盖解决。HTTP 适配器从操作描述的请求序列化元数据判定，不用反射；没有类型化元数据的描述（插件代理）看请求 Schema 的 `properties`，两者都没有按集合级处理。

HTTP 路由按下面的次序取先有的那个（2026-12-14 增补，ADR-0388；以前只有第 1、3 项），之后都加上统一前缀 `XiHan:Protocols:Http:RoutePrefix`：

1. 部署配置的覆盖 `XiHan:Protocols:Http:Routes:<操作 ID>` = `METHOD /template`。
2. 操作契约声明的 `HttpRoute`（RFC-0011「契约」）：`METHOD /template`，或只有 `/template`，这时方法取上表推导出的那个。
3. 上表的推导。

声明与覆盖都是替换，推导出的那条路由不再发布；它们只改方法与路径，成功状态码仍按动词（`create` 201，其余 200），`{name}` 参数绑定到请求的同名属性，没有进路径的字段照 `protocol/http.md` 从请求体或查询串取。不经特性登记的操作（插件握手声明的）没有 `HttpRoute`，用部署配置覆盖。

命令行：`<resource> <verb> [--field value ...]`，即 `invoke <resource>.<verb>`（`protocol/commandline.md`）。

一份契约一份 Schema；HTTP 错误用 RFC 9457 Problem Details。
