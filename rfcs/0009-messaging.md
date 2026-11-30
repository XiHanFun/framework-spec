# RFC-0009 消息、CloudEvents 信封与发件箱

> 状态：已采纳（2026-10-23 修订：批量发布；2026-10-26 修订：流能力与 Kafka Provider；2026-11-01 修订：内存代理主题数上限、发布确认、发布侧补齐扩展、发件箱尝试上限与死信、流的死信发布失败回退重投；同日再修订：内存代理丢弃没人订阅的主题的消息、RabbitMQ 的队列只由订阅方声明并丢弃没有订阅者的消息、订阅方式与广播订阅；同日再修订：删除内存代理的主题数上限；同日再修订：实例标识可配置、Kafka 主题不存在维持失败并要求预建主题；2026-11-03 修订：发件箱把代理抛出与返回失败一样计入尝试、重试逐条发布、一轮遇到抛出即停止发布；2026-11-04 修订：框架异常的消息不拼代理的异常文字；2026-11-10 修订：Redis Streams Provider；2026-11-12 修订：投递覆盖租户分片库；2026-11-13 修订：插件投递带订阅方式；2026-11-24 修订：一次投递尝试的了结方式、停止打断的投递不计尝试、排空期间不原位重试；2026-11-24 修订：处理器不另传取消令牌；同日第三次修订：一致性向量、结构化 JSON 文档不合法的情形；同日第四次修订：发件箱的健康项与死信重投；同日第五次修订：被管道拒绝的派发不计尝试、无法解码的消息的了结收成一条规则、一致性套件读死信；同日第六次修订：信封的读取收紧——文档过 JSON 文本的共同检查、`time` 的文法、`data` 与 `data_base64` 互斥、`data_base64` 缺内容类型时的内容类型、扩展属性的值，发件箱的退避饱和在上限；同日第七次修订：Redis 上被停止打断的投递退回投递次数，再到达时仍是原来的尝试号，一致性套件加「最后一次尝试被停止打断」的用例；2026-11-25 修订：扩展属性名排除 CloudEvents 的规范属性名与结构化 JSON 格式的成员名，构造信封、设扩展属性时就拒绝，带 `dataschema` 的文档不合法；同日再修订：Redis 的消费循环收到停止信号之后不再发起新的读取与认领；同日第三次修订：Redis 上被放弃的条目退回投递次数时空闲时间设到回收阈值，别的实例下一次回收就接手；同日第四次修订：信封承载 CloudEvents 的可选属性 `dataschema`，结构化 JSON、各代理、binary 模式与插件协议原样收发，带它的文档又读得出；2026-11-26 写明：规范属性与扩展属性的字符串里有孤立的代理项时写出一侧拒绝，不写成 U+FFFD；同日再写明：HTTP 协议绑定的 binary 模式写头之前做同一道核对；2026-11-27 修订：死信后缀与各 Provider 配置的前缀与名字不含孤立的代理项；同日再修订：HTTP 协议绑定的 binary 模式两个方向都照结构化 JSON 核对声明为 JSON 的数据，空的 `ce-dataschema` 头不合法；同日第三次修订：领域事件、调度与工作流的框架事件按 `type` 带上应用登记的 `dataschema`；同日第四次修订：`subject` 出现时不能是空串，HTTP 协议绑定的 binary 模式空的 `ce-subject` 与 `ce-time` 头不合法、头值照 CloudEvents 1.0.2 编码空格与双引号并先解开双引号，框架事件的数据模式另可从配置节 `XiHan:Messaging:DataSchemas` 登记；2026-11-30 写明：没有 `worker` 角色的节点不消费，发布照常；同日修订：延迟投递 `messaging.delayed@1`，发件箱加 `NotBefore` 列、取到期行的索引带上 `NextAttemptAt`、积压只数该投递的行；2026-12-01 写明：发件箱的投递循环属于发布，没有 `worker` 角色的节点照常投递） | 日期：2026-10-21 | 对应 ADR：ADR-0019（流）、ADR-0064（发件箱死信）、ADR-0074（内存代理丢弃无人订阅的消息）、ADR-0079（RabbitMQ 队列只由订阅方声明、广播订阅）、ADR-0082（删除主题数上限）、ADR-0085（实例标识可配置、Kafka 预建主题）、ADR-0108（发件箱计入代理抛出）、ADR-0115、ADR-0130（Redis Streams Provider）、ADR-0211（投递覆盖分片库）、ADR-0226（插件投递带订阅方式）、ADR-0261（投递尝试收成一处）、ADR-0263（处理器不另传取消令牌）、ADR-0272（发件箱健康项与死信重投）、ADR-0275（被拒绝的派发与无法解码的消息）、ADR-0277（一致性向量）、ADR-0283（信封的读取与退避的饱和）、ADR-0284（Redis 上被停止打断的投递不计尝试）、ADR-0298（扩展属性的保留名、Redis 停止时不再读取、放弃的条目立即可被接手）、ADR-0305（信封承载 `dataschema`）、ADR-0315（信封属性里的孤立代理项）、ADR-0318（binary 模式的头值里的孤立代理项）、ADR-0321（配置的前缀、后缀与名字里的孤立代理项）、ADR-0323（binary 模式的数据与空的 `ce-dataschema` 头、框架事件的数据模式）、ADR-0332（空的 `subject` 与 binary 的空头、头值的空格双引号与 quoted-string、从配置登记数据模式）、ADR-0366（延迟投递）、ADR-0370（节点角色） | 参考实现：`XiHan.Framework.Messaging.Abstractions`、`XiHan.Framework.Messaging.InMemory`、`XiHan.Framework.Messaging.RabbitMQ`、`XiHan.Framework.Messaging.Kafka`、`XiHan.Framework.Messaging.Redis` | 一致性：`XiHan.Framework.Messaging.Conformance`，向量 `conformance/vectors/messaging/` | 一致性档：`messaging`

## 摘要

消息是跨进程的调用：信封用 CloudEvents 1.0，投递经过与请求相同的内核管道，传输只负责至少一次投递、重试与死信。事务性发件箱把"写业务数据"与"发消息"放进同一个工作单元。

## 能力

| 能力 | 含义 | 默认实现 |
| --- | --- | --- |
| `messaging.queue@1` | 工作队列：发布、按主题消费、至少一次、重试、死信 | `Messaging.InMemory`（单进程） |
| `messaging.stream@1` | 有序分区流：在队列语义之上，按分区键有序、按消费组保存位点、可按时刻重放 | —（`Messaging.Kafka`） |
| `messaging.delayed@1` | 延迟投递：在队列语义之上，消息不早于给定时刻投递（见「延迟投递」，2026-11-30，ADR-0366） | `Messaging.InMemory`（单进程） |

`Messaging.InMemory` 每个被订阅的主题（本进程登记了处理器，任一订阅方式）一条有界通道（`MaxQueuedMessages`，默认 10000），满时发布返回 `MESSAGING_UNAVAILABLE_002`；通道在首次发布或消费时创建、不回收；通道数不超过订阅表里的主题数，订阅表在装配时定好（代码与插件登记的处理器）、之后只读，不随发布增长，所以不另设主题数上限（2026-11-01 修订，ADR-0082：原来的 `MaxTopics` 选项删除，只为它登记的 `MESSAGING_UNAVAILABLE_003` 撤销登记、序号不复用）。发布到没人订阅的主题：消息丢弃，发布照常成功（批量逐项成功），不缓冲、不建通道，代理记一条 Debug 级别的日志（ADR-0074）——内存代理没有跨进程的消费者，缓冲没人消费的消息只会占着内存直到通道排满；调度、工作流等框架事件照常发布到应用不一定订阅的主题，这是常态，所以不按 Warning 记。需要先发后订的留存语义用 RabbitMQ（订阅方第一次启动建好持久队列之后，它离线期间的消息留在队列里）、Redis（订阅方第一次启动建好流与消费组之后同样如此）或 Kafka（按位点重放）。

## 信封

CloudEvents 1.0：`id`、`source`、`type` 必填；`time`、`subject`、`dataschema`、`datacontenttype`（默认 `application/json`）、`data`（`dataschema` 2026-11-25 补，ADR-0305；以前信封不承载它，见第 5 条）。线上编码为结构化 JSON（`application/cloudevents+json`）：JSON 数据内联在 `data`，其他数据放 `data_base64`，扩展属性是顶层成员。

`dataschema` 是数据遵循的模式，CloudEvents 1.0 的取值是 URI。它与 `source` 用同一条规则（2026-11-25 写明，ADR-0305）：出现时必须是字符串，不能是空字符串；规范不核对它是否合 RFC 3986 的 URI 语法，也不要求是绝对 URI（`source` 同样只核对非空），CloudEvents 要求的绝对 URI 由写出的一方负责。读出的值照原样交出，不规范化、不解析，框架也不按它取模式或校验数据。

读取时文档不合法即整个信封不合法（`MESSAGING_VALIDATION_002`），按下面五条判定（2026-11-24 写明，ADR-0277：不是 JSON 对象、规范版本、必填属性、时间、扩展属性名与 Base64，以前只在 `protocol/cloudevents.md` 列了规范版本、必填属性、时间与扩展名四类；同日修订，ADR-0283：各条里标出的几处，以前不作规定或只有一句「读不成时刻」，.NET 读得比这里宽）：

1. 文档先过 RFC-0001「JSON 文本」的共同检查，没过即不合法：不是 JSON、嵌套超过 64 层（信封对象是第 1 层）、字符串或成员名不是合法的 Unicode、任何一层有重复的成员名。重复的成员不取第一个也不取最后一个，`data` 内部的也算（ADR-0283；以前信封不过这道检查，.NET 对重复的成员取最后一个，孤立的代理项转义读成 U+FFFD）。过了检查的文本不是 JSON 对象同样不合法。
2. `specversion` 不是 `1.0`，或 `id`、`source`、`type` 缺失或为空字符串，不合法。`dataschema` 可以没有，出现时不是字符串或是空字符串同样不合法（2026-11-25 写明，ADR-0305）。`subject` 可以没有，出现时是空字符串同样不合法：CloudEvents 1.0 规定它出现时必须是非空字符串（2026-11-27 修订，ADR-0332；以前读成空串的 `subject`）。只有空白的 `subject` 不是空字符串，照常读出。
3. `time` 与截止时间的文本是同一条文法（RFC-0003 规则 8 的「读法」）：`^[0-9]{4}-[0-9]{2}-[0-9]{2}[Tt][0-9]{2}:[0-9]{2}:[0-9]{2}(\.[0-9]{1,9})?([Zz]|[+-][0-9]{2}:[0-9]{2})\z`，按整串匹配，各段的取值范围与换算成 UTC 之后的范围都照规则 8。不合文法或越界即不合法，不换别的格式再试（ADR-0283；以前 .NET 用通用的日期解析，空格代替 `T`、没有偏移、没有秒、只有日期、偏移不带冒号、首尾带空白、小数点写成逗号、超过九位的小数、HTTP 日期与 `01/02/2026` 这样的写法都读得出，没有偏移的按本机时区读，同一份文档在不同时区的机器上读出不同的时刻）。读出的 `time` 是一个时刻，带偏移与写成 UTC 的同一时刻相等；比实现的时钟精度更细的小数截断，不进位。
4. 数据：`data` 与 `data_base64` 互斥，同时出现即不合法（ADR-0283；以前 .NET 读 `data`、不报错）。`data_base64` 不是 Base64 不合法。文档带 `data_base64` 而不写 `datacontenttype` 时，数据内容类型是 `application/octet-stream`，不是缺省的 `application/json`（ADR-0283；以前 .NET 读成 `application/json` 的非 JSON 数据，这个信封读得出、再写出时抛出异常）。
5. 规范属性之外的顶层成员是扩展属性，名字不合文法（含是保留名，见下面「框架扩展属性」一段）即不合法。`dataschema` 是信封承载的规范属性，按第 2 条读出，不落进扩展属性（2026-11-25 再修订，ADR-0305；ADR-0298 时信封不承载它，带着它的文档按这一条不合法；在那之前 .NET 把它读成名为 `dataschema` 的扩展属性、写出时照原样写回，线上的写法与现在相同）。值（ADR-0283；以前不作规定）：字符串照原样；数字与布尔保留 JSON 原文（`1.50` 读成 `1.50`，`1E3` 读成 `1E3`，`true` 读成 `true`）；`null` 视为没有这个属性；对象与数组不合法（以前 .NET 把 `null`、对象与数组读成空字符串）。

写出：`time` 写成合第 3 条文法的文本，`dataschema` 有则照原样写成同名的字符串成员、没有则不写这个成员（ADR-0305），扩展属性的值都写成字符串。写出的文档必须过得了上面的读取规则，写出一侧在发布时就拒绝过不了的信封，不把它交给代理（.NET 的 `CloudEventsFormat.Encode` 抛出携带 `MESSAGING_VALIDATION_002` 的异常）：声明为 JSON 的数据不是 JSON、数据里有重复的成员名、嵌套让文档超过 64 层或字符串与成员名里有不合法的 UTF-8 字节（后者 2026-11-27 写明，ADR-0323；以前 .NET 的写出器把它换成转义的 U+FFFD，处理器读到的是另一份数据），或者规范属性与扩展属性的字符串值里有孤立的代理项（RFC-0001「写出与转交」；2026-11-26 写明，ADR-0315；以前 .NET 照 JSON 写出器的缺省写成 U+FFFD，文档过得了读取一侧的检查，到达处理器的是另一个值）。扩展属性名是保留名的信封构造不出来（见下），写出一侧不会遇到与规范属性同名的扩展属性（2026-11-25 修订，ADR-0298；ADR-0283 时这样的信封要到写出时才被拒：写出来是重复的成员，以前 .NET 照写，读回时扩展属性的值顶掉规范属性）。HTTP 协议绑定的 binary 模式不写结构化 JSON，把这些属性写成 `ce-*` 头与 `Content-Type`，写头之前做同一道孤立代理项的核对（`protocol/cloudevents.md`「出站」；2026-11-26 再写明，ADR-0318）；声明为 JSON 的数据原样作请求体，写之前照样过上面关于数据的几条，binary 的读取一侧也拒收过不了的数据，读出的信封都写得成结构化 JSON（`protocol/cloudevents.md`「入站」与「出站」；2026-11-27 写明，ADR-0323；以前 binary 两个方向都不查数据，structured 会拒绝的数据照发照收）。

各传输上的 `dataschema`（2026-11-25 写明，ADR-0305）：内存代理传递信封本身，不经线上编码；RabbitMQ 的消息体、Kafka 的消息值、Redis 条目的 `envelope` 字段与发件箱行的载荷都是上面的结构化 JSON，`dataschema` 是其中的顶层成员，代理的消息头里不另写；HTTP 协议绑定的 structured 与 batch 同样是这个成员，binary 模式是 `ce-dataschema` 头（`protocol/cloudevents.md`），头值为空与结构化 JSON 的空串一样不合法（2026-11-27 修订，ADR-0323；以前空头与没有这个头相同，两种写法的空值读法不对称）；插件协议是 `Envelope.data_schema`，空串表示没有（`plugin/invocation.md` §4）。插件协议的空串不随 binary 一起改：proto3 的字符串字段分不出空串与没有，与 `subject`、`time` 同一个约定；HTTP 的头与 JSON 的成员分得出有没有，空值就是写错的值。`subject` 与 `time` 照同一个区别（2026-11-27 修订，ADR-0332）：结构化 JSON 的 `"subject": ""` 与 `"time": ""`、binary 模式的空 `ce-subject` 与 `ce-time` 头都不合法（以前 `"subject": ""` 读成空串，两个空头与没有这个头相同），插件协议的 `Envelope.subject` 与 `Envelope.time` 空串仍表示没有。信封本身也不承载空的 `subject`：构造信封时就拒绝（.NET 的 `MessageEnvelope.Subject` 抛出 `ArgumentException`），写出一侧不会写出读不回来的 `"subject": ""`。经哪一种传输收发，处理器读到的 `dataschema` 都与发出的相同，没有的仍是没有。

框架扩展属性：`xihantenant`（→ Baggage `xihan.tenant`）、`xihanprincipal`（→ `xihan.principal`）、`xihancorrelation`（→ `xihan.correlation`）、`xihanlocale`（→ `xihan.locale`）、`traceparent`（→ 追踪 ID、父跨度与采样标志）、`xihankey`（分区键，见「流」）。扩展属性名 `^[a-z0-9]{1,20}$`，且不是保留名：CloudEvents 1.0 的规范属性名与结构化 JSON 格式的成员名 `specversion`、`id`、`source`、`type`、`datacontenttype`、`dataschema`、`subject`、`time`、`data`、`data_base64`（最后一个本来就不合文法，列进来是为了清单完整）。保留名不随信封承载哪些规范属性变化：信封承载 `dataschema` 之后它照旧是保留名，只能作为规范属性出现（ADR-0305）。构造信封或给信封设扩展属性时名字不合法即拒绝，不等到写出，四个代理一致（.NET 的 `MessageEnvelope` 抛出 `ArgumentException`，`EnvelopeExtensions.IsValidName` 返回假，清单是 `EnvelopeExtensions.ReservedNames`；2026-11-25 修订，ADR-0298；以前文法收得下其中不带下划线的九个，`MessageEnvelope` 照样接受，要到 `CloudEventsFormat.Encode` 写出重复的成员时才拒绝，不经线上编码的内存代理照常投递）。前四个与 Baggage 的对应以 `conventions/baggage-keys.md` 的 CloudEvents 载体为准（`EnvelopeExtensions.BaggageMappings`）；幂等键 `xihan.idempotency-key` 不进入消息（投递第 4 条）。

发布侧补齐：`DirectPublisher` 与 `OutboxPublisher` 在调用内发布时（`IInvocationAccessor` 有当前上下文），给每个信封补上缺失的扩展：

| 扩展 | 取值 |
| --- | --- |
| `traceparent` | `00-<TraceId>-<父跨度>-<标志>`：当前 Activity 与调用同一 trace 且有采样决定（Observe 阶段的 `xihan.invoke` 或它的子 Span）时，父跨度与标志取它的；否则取调用的 `SpanId` 与 `TraceFlags`，上游「不采样」写 `00`，没有标志（链路的根）按已采样写 `01`（RFC-0003 规则 7） |
| `xihantenant` | 安全上下文的租户；没有再取 Baggage `xihan.tenant` |
| `xihanprincipal` | 已认证主体的 ID；匿名时取 Baggage `xihan.principal` |
| `xihancorrelation` | Baggage `xihan.correlation` |
| `xihanlocale` | Baggage `xihan.locale` |

- 信封上已有的扩展保持不变：调用方显式设置的值优先。
- 不在调用内（后台循环、调用之外的作用域）不补。
- 代理（`IMessageBroker`）与发件箱投递循环不补：发件箱里的信封在写入时已经补齐，投递时原样发出。
- 推给外部系统的 CloudEvents Webhook 发布者不补，也不外推任何内部标识（`protocol/cloudevents.md`「出站」，ADR-0074）：租户、主体、关联等是本系统的内部标识，不推给第三方。

派发侧按同一张对应表把扩展放进新调用的 Baggage，`traceparent` 合法时成为新调用的追踪 ID、父跨度与采样标志（与 HTTP 入站一致，上游「不采样」原样保留），不合法视为缺失。

主题文法 `^[a-z0-9][a-z0-9._-]{0,127}$`；死信主题为主题加 `DeadLetterSuffix`（默认 `.dlq`）。

运营方配置的后缀、前缀与名字都不能有孤立的代理项（RFC-0001「孤立的代理项」），不合即启动失败：选项的初始化器与从配置读取都抛出 `ArgumentException`（2026-11-27 修订，ADR-0321；以前照收）。它们是 `DeadLetterSuffix`（另外不能只有空白），RabbitMQ 的 `QueuePrefix` 与 `Exchange`，Kafka 的 `TopicPrefix` 与 `ConsumerGroup`，Redis 的 `KeyPrefix`（Redis 的 `ConsumerGroup` 与 `InstanceId` 的文法只有 ASCII，本来就排除了它）。它们拼进队列名、交换机名、Kafka 的主题名与消费组、Redis 流的键，经各家客户端按宽松的 UTF-8 编码：只差在孤立代理项上的两套配置落到同一个队列、主题或流上，彼此收走对方的消息。

信封在 HTTP 上的 CloudEvents 协议绑定（binary / structured / batch 入站，binary / structured 出站 Webhook）由 `Protocols.CloudEvents` 提供，见 `protocol/cloudevents.md`。

## 投递

1. 应用用 `AddMessageHandler<THandler>(topic, mode)` 订阅，`mode` 缺省为竞争消费（见「订阅方式」）；处理器是作用域服务。订阅只在装配时登记：消息运行时与派发器取用订阅表之后它是只读的，再登记抛出 `InvalidOperationException`，交出的订阅与处理器列表是只读视图（2026-11-11 修订，ADR-0155）。
2. 代理为每个订阅（主题加订阅方式）消费，把投递交给派发器；投递带订阅方式（`MessageDelivery.Mode`）。派发器为每条消息开新作用域、构造调用上下文（Baggage 与追踪来自扩展属性）、经完整管道依次执行该主题、该方式的处理器，第一个失败即调用结果。处理器是 `IMessageHandler.HandleAsync(delivery, context)`：取消与截止时间在 `context.CancellationToken` 上，与操作的处理器、作业一样不另传令牌（2026-11-24 修订，ADR-0263）。
3. 处理器返回失败或抛异常都算投递失败。代理重试到 `MaxAttempts`（默认 3，含首次），之后竞争订阅进入死信，广播订阅丢弃并记日志。重试的顺序由代理决定（内存实现排到队尾）。一次投递尝试的判定只有一种写法（.NET：`MessageDeliveryAttempt.RunAsync`，给出确认、重投、进死信、丢弃或放弃五种了结方式之一），代理只把它翻译成自己的确认、重投与死信动作（2026-11-24 修订，ADR-0261）：
   - 派发抛出的异常记为 `MESSAGING_UNEXPECTED_001`：`reason` 只写异常类型的全名，框架异常写它的错误码、原错误作内部错误；完整异常进日志，不进错误（ADR-0115）。
   - 被停止打断的投递不是失败：代理的停止信号已经发出时，派发抛出取消、返回失败（管道把处理器的取消写成 `KERNEL_CANCELLED_001` 返回）或抛出别的异常，这次都不计入尝试上限，不重试、不进死信、不丢弃，也不了结原消息，留给代理重新投递。取消只认停止信号，不认错误码；停止信号没有发出时的取消异常（处理器自己的超时）照常是一次失败。处理器已经返回成功的照常了结。
   - 被放弃的投递再到达时的尝试号由代理决定，但不得因为这次放弃而超过上限：内存代理、RabbitMQ 与 Redis 是原来的，Kafka 重启后从 1 起（2026-11-24 修订，ADR-0284；以前 Redis 的回收让投递次数加一，被打断的那次实际上计入了尝试上限，赶上最后一次尝试时回收到的条目已经超过上限、不派发就进死信）。靠代理一侧的计数得出尝试号的代理，在放弃时把这一次从计数里退掉；来不及退（进程被强行终止、代理不可达）的照旧计入，所以让进程崩溃的消息仍然会在上限次投递之后进死信。
   - 无法解码的消息没有信封，不是一次投递（2026-11-24 写明，ADR-0275；此前只在「订阅方式」第 3 条、「流」第 2 条与各 Provider 一节里分别提到）：不派发、不重试，也不等应用进入服务状态；竞争订阅把收到的字节原样写进死信，广播订阅丢弃并记日志。判定同样只有一种写法（.NET：`MessageDeliveryAttempt.Undecodable`），代理按用完尝试次数时相同的动作了结。不经线上编码的代理（内存代理）没有这种消息。
4. 派发不写幂等键：重试必须重新执行处理器；去重由处理器按 `id` + `source` 自理，或在 P3 由操作契约提供消息级去重。
5. 代理在应用进入服务状态之前不派发，每次尝试之前都判断：原位重试的代理（Kafka、Redis）在应用排空期间不接着重试，等到停止信号后按第 3 条放弃（2026-11-24 修订，ADR-0261；此前原位重试不再判断，排空期间的重试被管道以 `KERNEL_HOSTING_004` 拒绝，尝试次数用完后进死信）。派发被管道以 `KERNEL_HOSTING_004` 拒绝（判断时应用在服务状态、调用进管道时已经不在，处理器没有执行）不是失败，不计入尝试上限（2026-11-24 再修订，ADR-0275；此前这次拒绝计一次尝试，赶上最后一次尝试时竞争订阅进死信、广播订阅丢弃）：回到本条的等待，应用再进入服务状态时以原尝试号重新派发，停止信号到来按第 3 条放弃。只认派发抛出的这个错误码，处理器自己返回的同码失败照常计入。两次派发之间要有间隔，状态与管道持续不一致时要有出口（.NET：每次被拒绝后等 10 毫秒再判断，同一次尝试里第 10 次被拒绝按派发抛出的异常计一次失败，`reason` 是 `KERNEL_HOSTING_004`）。
6. 发布是批量优先的（`conventions/batch-first.md`）：`IMessagePublisher` 与 `IMessageBroker` 提供 `PublishManyAsync(topic, envelopes)`，逐项结果与入参顺序一一对应，单条是它的特例。主题不合法时每一项都是 `MESSAGING_VALIDATION_001`；同一主题内保持入参顺序；重复 `id` 照发，去重是消费端的事。Provider 用代理的原生批量（RabbitMQ 在同一通道上连续发布并一次等待确认，Redis 在一个 `MULTI` / `EXEC` 事务里连续 `XADD`），内存实现一次入队。空集合不触代理。
7. 发布成功表示代理已收下：远程代理的发布等到代理的确认（RabbitMQ 的发布确认、Kafka 的投递报告、Redis 对 `XADD` 的应答）才返回成功，没有得到确认的发布不报告成功。重试与死信的重新发布同样等确认，确认了才了结原消息（确认或提交位点），否则原消息留给代理再投递，不丢消息。
8. 节点角色（2026-11-30 写明，ADR-0370；以前每个实例都消费全部订阅）：本节点没有 `worker` 角色（RFC-0002「节点角色」）时，消息运行时启动代理但交给它的订阅为空，本节点不消费任何主题，竞争与广播订阅都一样，消息留给有 `worker` 角色的节点；代理照常连接，发布、发件箱与 CloudEvents 入站的请求内派发不受影响。发件箱的投递循环是发布的后半段：它把本节点写进发件箱的消息发给代理，不消费任何主题，在每个节点上照常运行、不看节点角色（2026-12-01 写明，ADR-0370；以前「发件箱不受影响」没有说清投递循环归哪一边）。否则只有 `http` 节点、或发件箱表不在节点之间共享（内存持久化）的部署里，经发件箱发布的消息永远发不出去。订阅表照常登记与冻结。没有配置节点角色时是全部角色，照常消费。内存代理只在本进程投递：没有 `worker` 角色的进程里发布到有订阅的主题，消息只排队不投递，到容量后发布返回队列已满，所以内存代理不用于分角色的部署。

`Messaging.RabbitMQ`（ADR-0079）：

- 发布方只声明交换机：消息发到持久的 direct 交换机 `Exchange`（默认 `xihan`），路由键 `<QueuePrefix><topic>`（前缀默认 `xihan.`，不同前缀的应用共用一个交换机也互不串扰）。发布方不声明队列。
- 队列只由订阅方声明：订阅方启动时声明持久队列 `<QueuePrefix><topic>` 并以同名路由键绑定到交换机。订阅方第一次启动之前发布的消息没有队列可进；之后订阅方离线期间的消息留在队列里。
- 发布通道开启发布确认并由客户端跟踪，消息以 `mandatory` 发出。`basic.nack` 按未确认处理，逐项返回 `MESSAGING_UNAVAILABLE_001`（批量也逐项）；连接或通道异常整批抛出。
- `basic.return` 说明路由键上没有任何队列绑定，即没有订阅者：与内存代理一致，消息丢弃，发布照常成功（批量逐项成功），代理记一条 Debug 级别的日志。它不是发布失败，发件箱不为它重试、不把它记进死信——调度、工作流等框架事件照常发到应用不一定订阅的主题。
- 失败的投递经默认交换机定向重新发布：未到上限回到所消费队列的队尾（尝试次数在消息头 `x-xihan-attempt`），到了上限进死信队列 `<queue><DeadLetterSuffix>`。死信队列由死信的一方（订阅方）声明为持久队列，并以同名路由键绑定到交换机，即主题加后缀的竞争队列。定向重新发布被退回说明目标队列已不存在，按未确认处理。重新发布确认后才 `basic.ack` 原消息，未确认时 `basic.nack` 并重新入队。
- 先前版本由发布方声明、没有人订阅的队列（例如 `scheduling.job.*` 对应的队列）不再收到新消息；框架不删除任何队列，已经堆积的队列由运维删除。
- 以上队列都属于竞争订阅；广播订阅的队列见「订阅方式」。

`Messaging.Redis`（ADR-0130，Redis 6.2 或更高）：

- 每个主题一条 Redis 流 `<KeyPrefix><topic>`（前缀默认 `xihan:messaging:`），条目字段 `envelope` 是 CloudEvents 结构化 JSON。竞争订阅用消费组 `ConsumerGroup`（默认 `xihan`，文法同实例标识，不含 `@`），消费者名是实例标识。
- 流只由订阅方建立：订阅方启动时以 `MKSTREAM` 建组，并在同一段 Lua 里建自己的消费者，组从 `$` 开始。订阅方第一次启动之前发布的消息不投递；之后订阅方离线期间的消息留在流里。
- 发布 `XADD <key> NOMKSTREAM MAXLEN ~ <MaxLength>`，Redis 应答了条目 ID 才是成功。键不存在即没有订阅者：与内存代理一致，消息丢弃，发布照常成功（批量逐项成功），代理记一条 Debug 级别的日志。批量发布在一个 `MULTI` / `EXEC` 事务里，整批写入或整批不写入。连接或超时异常整批抛出 `MESSAGING_UNAVAILABLE_001`。
- 每个订阅一个消费循环，`XREADGROUP ... >` 每次最多取 `BatchSize`（默认 10）条，单线程依次派发。没取到就等 `PollIntervalSeconds`（默认 0.2）再取：客户端的多路复用连接不支持 `BLOCK`。成功就 `XACK`。
- 失败在原位立即重试到 `MaxAttempts`，每次重试前把条目 `XCLAIM` 给自己（最小空闲 0）：投递次数记在消费组的待确认列表里，尝试号就是它，实例崩溃后由接手的实例接着计数。到了上限先 `XADD` 到死信流 `<KeyPrefix><topic><DeadLetterSuffix>`（`MKSTREAM`，同样 `MAXLEN ~`，另带字段 `attempt` 与 `error`），写入应答后才 `XACK` 原条目；写入失败时不确认，留给回收。无法解码的条目不重试，原样进死信流；没有 `envelope` 字段的条目按空文档解码，同样进死信流，死信条目的 `envelope` 字段写空串（2026-11-24 写明，ADR-0275）。停止期间的失败按「投递」第 3 条放弃，条目留给回收；放弃时把条目的投递次数退回一次（在一段 Lua 里核对条目仍在本消费者名下、次数没有变，再以 `XCLAIM … IDLE <空闲毫秒数> RETRYCOUNT <次数减一> JUSTID` 设回），回收之后仍是原来的尝试号（2026-11-24 修订，ADR-0284）。退回时空闲时间设到回收阈值 `ClaimIdleTimeSeconds`（原来已经更久的保留原值）：停下的实例不会再处理这些条目，别的实例下一次维护就能回收（2026-11-25 修订，ADR-0298；以前 `IDLE` 照原样写回，别的实例要再等满一个回收阈值才接手）。进程被强行终止、退回失败时没有这一步，条目照旧等满阈值才被回收，那一次照旧计入。停止时读到或认领到却还没派发的条目同样退回：读取与认领已经让它们的投递次数加一，而它们并没有被处理。退回失败只记 Warning，那一次照旧计入。停止信号一到，消费循环就不再发起新的 `XAUTOCLAIM` 与 `XREADGROUP`（维护或回收途中收到的也一样）：没读走的条目留在流里，别的实例下一次读取就能读到；已经发出的读取与认领拿到的条目照上一句退回（2026-11-25 修订，ADR-0298；以前回收途中收到停止信号时，消费循环退出之前还会再读一批新条目，它们被退回投递次数，却挂在停下的消费者名下，要等别的实例回收）。
- 回收：每个消费循环每过 `min(ClaimIdleTimeSeconds, 10)` 秒维护一次，用 `XAUTOCLAIM` 把组里空闲超过 `ClaimIdleTimeSeconds`（默认 60）的条目认领给自己并按投递次数继续投递，超过 `MaxAttempts` 的直接进死信，不等应用进入服务状态：次数超过上限说明已经投过上限次，实例崩溃、被强行终止或死信写入失败的那一次都计在内（被停止打断的已经退回，不在其中，而且空闲时间已在阈值上，下一次维护就被回收）。`ClaimIdleTimeSeconds` 必须大于一批条目的最长处理时间，否则还在处理的条目会被别的实例认领、重复处理。
- 容量：`MAXLEN ~` 是每条流的上限。维护时按全部组的下限（有待确认条目时取最早一条，否则取最后投递的 ID）`XTRIM MINID ~`，去掉已被全部组确认的条目，流里只留积压。消费者落后超过 `MaxLength` 时最旧的条目在投递前被裁掉，这些消息丢失。
- 实例标识每次启动不同，消费者与广播组会随重启增多，所以要清理：
  - 停止时，竞争订阅没有待确认条目就删除自己的消费者，广播订阅删除自己的组。
  - 维护时，删除竞争组里空闲超过 `ClaimIdleTimeSeconds`、没有待确认条目的消费者，删除没有消费者或消费者全部空闲超时的 `<ConsumerGroup>@*` 广播组。
  - 删组与「流上没有组了就删流」在同一段 Lua 里完成。
- 用作消息的 Redis 不能淘汰流的键（`maxmemory-policy` 为 `noeviction` 或 `volatile-*`），连接时发现 `allkeys-*` 记 Warning。发布成功只表示主节点收下，不等副本；持久性取决于部署的持久化与复制。

## 订阅方式

订阅登记带订阅方式（`SubscriptionMode`，ADR-0079）：

| 方式 | 谁收到 | 用途 |
| --- | --- | --- |
| `Competing`（缺省） | 订阅了这个主题的实例里只有一个收到（工作队列） | 业务事件、领域事件、需要恰好处理一次的工作 |
| `Broadcast` | 每个在线实例各收到一份 | 断开本实例上的连接、清本地缓存这类每个节点都要做的事 |

1. 登记：`AddMessageHandler<THandler>(topic, SubscriptionMode.Broadcast)`；不写方式即竞争消费。同一主题可以同时有两种方式的处理器：订阅表按（主题，方式）分组，代理按（主题，方式）各消费一份，派发器只执行与投递的方式相同的处理器。同一条消息到达一个实例的竞争订阅与广播订阅是两次独立的投递，各自计尝试次数、各自重试。插件在握手的 `Subscription.mode` 里声明，宿主投递时在 `HandleEventRequest.mode` 里带上这次投递的方式，插件据此只执行以这种方式订阅的处理器（`plugin/invocation.md` §4，2026-11-13 修订，ADR-0226）。
2. 广播是尽力而为：只有订阅时在线、与代理连着的实例收到；实例不在线、重启中、与代理断开期间发布的消息收不到，上线后也不回放历史。需要不丢的用竞争订阅。
3. 广播的失败：在本实例内按 `MaxAttempts` 重试，到上限后丢弃并记 Warning 日志，不进死信——死信是竞争订阅的共享留存，每个实例各自的一份失败没有地方可以重放；无法解码的消息同样丢弃并记日志。
4. 广播不共享去重：每个实例各自执行处理器，派发照旧不写幂等键；代理重投时同一实例可能收到重复的投递，处理器要能承受。
5. 流的重放（`IMessageReplayer`）只投给竞争订阅：广播订阅不回放历史。
6. 实例标识 `MessagingInstance.Id`：消息子系统登记的单例，每个宿主一个（ADR-0085）。
   - 来源：配置了 `XiHan:Messaging:InstanceId`（`MessagingOptions.InstanceId`）时取配置值；没有配置时在构造单例时生成，由机器名（小写，`[a-z0-9-]` 以外的字符换成 `-`，去掉开头的 `-`，最多 32 个字符，什么都不剩时取 `host`）、进程 ID 与 8 位随机十六进制以 `-` 连接，每次启动都不同。选项里只有配置值（没有配置时为空），生成的值不进选项：同样的配置读出同样的选项。
   - 文法 `^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$`：1 到 64 个字符，字母或数字开头，其余是字母、数字、`.`、`_`、`-`；不含 `@`（名字里实例标识前的分隔符）。合文法的值可直接用在 RabbitMQ 队列名与 Kafka 消费组名里；生成的标识也合这个文法。配置了但不合文法（空字符串、空白、其他字符、超长）在装配时抛出 `ArgumentException`，启动失败；不想配置就不写这个键。
   - 必须每个同时在线的实例各不相同。Kafka 上两个实例同一标识就是同一个广播消费组，组内分摊分区，广播静默退化成竞争（每条只有一个实例收到），不报错；RabbitMQ 上后启动的实例声明同名的独占队列被代理拒绝（`RESOURCE_LOCKED`），订阅失败、启动失败（`MESSAGING_UNAVAILABLE_001`）。适合配成部署平台保证唯一的值，如 Pod 名（Kubernetes 用下行 API 把 `metadata.name` 设进环境变量 `XiHan__Messaging__InstanceId`）或主机名加副本序号；多个副本共用的配置文件里不要写死。
   - 固定标识只换来在代理的管理界面里认得出实例，广播语义不变：Kafka 的广播消费组仍不提交位点、从最新位点开始，重启不回放；RabbitMQ 的广播队列仍随连接删除。代价是旧连接没有及时断开（节点失联、进程被冻结）时，用同一标识重启的实例要等代理发现旧连接已断：RabbitMQ 在旧连接的心跳超时、删除旧的独占队列之前声明失败、启动失败，Kafka 在旧成员的会话超时（`session.timeout.ms`）之前分不到分区、收不到广播。缺省的生成值每次都不同，没有这个问题。

Provider：

- `Messaging.InMemory`：单进程就是一个实例，竞争订阅与广播订阅都在本进程收到一次（各一次投递）；广播投递失败到上限后丢弃，不进死信列表。没有跨进程的语义。
- `Messaging.RabbitMQ`：广播订阅为每个实例声明独占、非持久、随连接删除的队列 `<QueuePrefix><topic>@<InstanceId>`（`@` 不在主题文法里，不会与竞争队列或死信队列重名），以主题的路由键绑定到交换机；与代理断开时队列随连接删除，客户端自动恢复连接时重新声明，断开期间的消息不进它。重试经默认交换机定向发回这个队列。
- `Messaging.Kafka`：广播订阅用本实例独占的消费组 `<ConsumerGroup>@<InstanceId>`（组内只有本实例，分到全部分区），没有已提交位点时从最新位点开始（`auto.offset.reset=latest`），不提交位点：消费组空了不留位点，重启时没有已提交的位点（生成的标识每次不同，是新的消费组；配置了固定标识时组名不变，但从未提交过位点），不回放历史。分区分配是异步的，启动后要等消费组分到分区（通常几秒）才开始收；组内再均衡同样从最新位点续上。
- `Messaging.Redis`：广播订阅用本实例独占的消费组 `<ConsumerGroup>@<InstanceId>`，从 `$` 开始，不回放历史；重试与回收与竞争订阅相同，到上限或无法解码时确认掉并记 Warning，不进死信。停止时删除这个组；实例崩溃留下的组由还订阅这个主题的实例在维护时删除。两个实例同一标识就是同一个组，广播静默退化成竞争。

## 流

`messaging.stream@1` 的 Provider 同时提供 `messaging.queue@1`，在队列语义之上保证：

1. 分区键：信封扩展属性 `xihankey` 决定分区，同一主题内同键的消息按发布顺序投递；没有键的消息由 Provider 分配分区，只在主题只有一个分区时全局有序。
2. 消费位点：按消费组保存，投递完成（成功、重试耗尽进死信、无法解码进死信）后提交；重启续接，仍是至少一次。重试在原位进行（不重新入队），保持分区内顺序。死信发布没有得到确认（投递第 7 条）、或投递因代理不可达等异常没有完成时，投递未完成：不提交位点，消费者回退到这条消息，等 `RedeliveryDelay` 后重新投递（处理器重新执行），期间该分区不往后读；消费者本身出错（不是某条消息的错误）同样等一会儿再取。消费循环只在停止时退出，停止时未完成的消息不提交，重启后重新投递。重放中的死信发布没有得到确认时，重放返回 `MESSAGING_UNAVAILABLE_001`。
3. 重放：`IMessageReplayer.ReplayAsync(topic, since)` 用独立的消费位点把该时刻起的消息重新投递给当前竞争订阅的处理器（广播订阅不回放），经完整管道、按同样的重试与死信规则；不影响正常消费的位点；主题不存在或该时刻之后没有消息时成功返回。重放是有意的重复投递，去重仍由处理器自理。

`Messaging.Kafka`：主题映射为 `<TopicPrefix><topic>`（默认 `xihan.`），竞争订阅的消费组 `ConsumerGroup`（默认 `xihan`），每个订阅（主题加订阅方式）一个消费者；生产者幂等且 `acks=all`，批量发布用客户端的原生批量后一次等待全部投递报告；无法解码或重试耗尽的消息发布到 `<topic><DeadLetterSuffix>`，没有落盘或发布失败时按「流」第 2 条回退，`RedeliveryDelaySeconds`（默认 5）秒后重新投递；`Properties:<key>` 透传 librdkafka 配置（`security.protocol`、`sasl.*`、`ssl.*`）。连接不上在启动时失败。发布到不存在的主题时，主题由 broker 按 `auto.create.topics.enable`（Kafka 缺省开启）自动建出；没人订阅的主题里的消息只占到保留期（`retention.ms`，缺省 7 天）为止，没有消费组也就没有积压，不会像队列那样无限堆积（ADR-0079）。broker 关闭了自动建主题时，主题不存在是部署错误，框架不替它建，也不把它当作没有订阅者（ADR-0085）：
- 发布：客户端判定主题不存在后失败（`MESSAGING_UNAVAILABLE_001`，librdkafka 的 `topic.metadata.propagation.max.ms`，缺省 30 秒），批量发布整批抛出；直接发布的把异常抛给发布方，经发件箱的按发件箱的规则退避重试、到上限进死信（「发件箱」；2026-11-03 之前发件箱遇到抛出整轮回滚、不计尝试，这条消息与同批的消息会一直卡住，ADR-0108）。
- 订阅：消费者每次取消息都报主题不存在，记 Warning 日志后继续等，主题建好之后才开始收。
- 死信：死信主题不存在时死信发布失败，按「流」第 2 条回退、重新投递，这条消息所在的分区停在原地。
- 所以这类部署必须预先建好（名字都带 `TopicPrefix`）：应用发布与订阅的主题；被订阅主题的死信主题 `<topic><DeadLetterSuffix>`；框架自己发布的事件主题——装配了调度时 `scheduling.job.*` 与 `scheduling.run.*` 共 9 个（RFC-0013「事件」），装配了工作流时 `workflow.*`（RFC-0021「事件」），没人订阅的也要建。
- 不把「主题不存在」当作没有订阅者丢弃：Kafka 的主题是否存在与有没有订阅者无关，主题名写错、`TopicPrefix` 配错也会被吞成 Debug 日志，消息无声丢失。

## 延迟投递

`messaging.delayed@1`（2026-11-30 新增，ADR-0366）：消息不早于给定的时刻投递。信封不加字段：`MessageEnvelope` 是 Stable 类型，在它上面加一个「最早投递时间」，不认识它的 Provider 会照常立即投递，调用方察觉不到。延迟投递是独立的能力与接口，没有提供它的 Provider 时解析失败，不退化成立即投递。

1. 契约：应用经 `IMessageScheduler` 排期（.NET：`ScheduleManyAsync(topic, messages)`，`ScheduledMessage` 是信封加 `NotBefore`），批量优先（`conventions/batch-first.md`）：逐项结果与入参同序、等长，单条（`ScheduleAsync`）是它的特例；空集合不触代理，返回空列表；主题不合法时每一项都是 `MESSAGING_VALIDATION_001`；重复的 `id` 照排，去重是消费端的事。Provider 实现传输一侧的 `IDelayedMessageBroker`（形同 `IMessageBroker` 的发布），应用不直接用它。
2. 语义：
   - 不早于 `NotBefore` 投递，不保证准点。到期之后进入主题，此后与发布的消息相同：按订阅方式投递、重试、进死信，至少一次。`NotBefore` 不晚于现在的照常排期，尽快投递。
   - 到期之前不进主题，不占主题的队列，也不计投递尝试。到期时与发布一样：内存代理、RabbitMQ 与 Redis 上没有订阅者的主题丢弃并记 Debug 日志，Kafka 照常写进主题。
   - 不保证顺序：同一主题里同一时刻到期的消息之间，以及与直接发布的消息之间，都没有先后。
   - 不提供取消：消息失效由处理方判断（例如以 `WHERE status = 'Pending'` 做条件更新），已经失效的投递当作成功了结。
   - 判定到期的时钟由实现决定（见下面各实现）。那一侧的时钟回拨让投递推迟，不让它提前；时钟向前跳会让到期提前同样的量。
   - 发布侧补齐照「信封」一节：`DirectScheduler` 与 `OutboxScheduler` 在调用内给信封补上缺失的扩展，代理与投递循环不补。
3. 成功表示已收下：内存实现放进了排期，持久化的实现得到存储的确认（Redis 的应答、RabbitMQ 的发布确认、Kafka 的投递报告、发件箱随事务提交），与「投递」第 7 条相同。排期的容量不足时整批每一项都是 `MESSAGING_UNAVAILABLE_006`，不写入半批，不阻塞，已排的不丢；代理不可达整批抛出携带 `MESSAGING_UNAVAILABLE_001` 的异常。
4. 与工作单元的关系同发布：装配了发件箱时 `IMessageScheduler` 是 `OutboxScheduler`，有活动工作单元时写进发件箱表、随业务事务提交或回滚，到期由投递循环发布（「发件箱」）；没有活动工作单元时直接交给 Provider。没有装配发件箱时是 `DirectScheduler`，直接交给 Provider。
5. 能力：提供 `messaging.delayed@1` 的 Provider 同时提供 `messaging.queue@1`，四个代理都提供。要用延迟投递的特性在清单里依赖 `messaging.delayed@1`：装配的 Provider 不提供时能力解析失败（`KERNEL_CAPABILITY_001`），启动失败。Provider 不提供时容器里也没有 `IMessageScheduler`，不经清单直接取它同样失败，不会拿到一个立即发布的替代；发件箱只在 Provider 提供了它时才换成 `OutboxScheduler`。
6. 档位（RabbitMQ 与 Kafka）：延迟按档位分段经过代理。档位是一组各不相同的时长（.NET：`MessageDelayTiers`；配置 `DelayTiersSeconds`，整秒，每个 1 秒到 1 天，1 到 32 个，次序不限；缺省 1、5、10、30 秒，1、5、10、30 分钟，1、2、6、12 小时，1 天）。剩余延迟（`NotBefore` 减去现在）不大于 0 时投递；否则进不超过剩余延迟的最大档位，剩余延迟不到最小档位时进最小档位。档位到期回到路由点，按新的剩余延迟再分档，直到到期才进主题。投递最多晚一个最小档位加各段的转发耗时，不会提前；超过最大档位的延迟分多段经过最大档位。向量 `delay-tiers.json`。

`Messaging.InMemory`（默认实现）：

- 一个进程一份排期：有容量上限的最小堆（`MaxScheduledMessages`，缺省 10000，配置 `XiHan:Messaging:InMemory:MaxScheduledMessages`）加一个计时器，按 `NotBefore` 的先后取出。一批装不下即整批 `MESSAGING_UNAVAILABLE_006`。
- 判定到期用宿主的时钟（.NET 的 `TimeProvider`）。计时器到点时只取 `NotBefore` 不晚于此刻的；时钟回拨之后到点时还没到期，按新的差值重新定时。计时器一次最长等 1 分钟就重新核对时钟：时钟向前跳时最迟晚这么久发出。
- 到期的消息按主题成批交给内存代理发布，一批至多 1000 条，余下的接着发。代理返回失败（主题的队列已满）或抛出时这些消息留在排期里、占着容量，1 秒后再试，不丢弃，也不计投递尝试。
- 没有持久性：进程退出时排期里的消息与队列里的一样丢失。

`Messaging.Redis`：

- 每个主题一个有序集合，与主题的流落在同一个集群槽：流键 `<KeyPrefix><topic>` 不带花括号时是 `{<KeyPrefix><topic>}:delayed`，带花括号时是 `<KeyPrefix><topic>:delayed`（前缀要自带合法的哈希标签，否则集群里两个键不在一个槽）。分数是 `NotBefore` 的 Unix 毫秒数，有不足一毫秒的部分时向上取整；成员是 32 个十六进制字符的随机前缀接信封的结构化 JSON，同一个信封排两次是两个成员。
- 排期在一段 Lua 里：流不存在（没有订阅者）时与发布一样丢弃、照常成功；集合的条数加上这一批超过 `MaxScheduledMessages`（每个主题，缺省 100000）时整批 `MESSAGING_UNAVAILABLE_006`；否则一次 `ZADD`。Redis 应答了才是成功。
- 搬运：每个订阅的消费循环每次读取之前跑一段 Lua，以 Redis 的 `TIME` 判定到期，取分数不大于此刻的至多 100 条，流还在时逐条 `XADD <key> MAXLEN ~ <MaxLength>`（字段 `envelope`），再从集合里删掉；一次搬满 100 条就接着搬，直到不满或收到停止信号。脚本是原子的：同一主题的几个订阅、几个实例同时搬，每条只搬一次。
- 判定到期用 Redis 主节点的时钟，客户端的时钟不影响。持久性同流，取决于部署的持久化与复制。订阅方都走了、维护删除了流之后集合照留着：排期一侧见流不存在即丢弃，不再往里写，集合不会再长；有订阅方回来时它的消费循环接着搬，到期的照常进流。

`Messaging.RabbitMQ`：

- 档位队列 `<QueuePrefix>delay:<档位的毫秒数>`：持久，`x-message-ttl` 是档位，`x-dead-letter-exchange` 是默认交换机，`x-dead-letter-routing-key` 是路由队列 `<QueuePrefix>delay:route`（持久）。`:` 不在主题文法与实例标识文法里，不会与主题、死信与广播的队列重名。它们不是订阅方的队列：排期的一方在第一次排期前声明路由队列与全部档位队列（路由队列不在时，档位到期的消息经死信交换机无处可去、被丢掉），启动消费的一方声明路由队列。
- 排期：剩余延迟不大于 0 的与发布相同；否则经默认交换机定向发布到所选档位的队列（`mandatory`，持久消息），消息头 `x-xihan-topic` 是主题、`x-xihan-not-before` 是 `NotBefore` 的 Unix 毫秒数（不足一毫秒的部分向上取整），消息体是结构化 JSON；在发布通道上等确认，逐项结果与发布相同。
- 路由：每个实例启动消费时也消费路由队列（竞争）。到期回来的消息按剩余延迟发到交换机、路由键 `<QueuePrefix><topic>`（尝试号 1；没有订阅者退回即丢弃并成功，同发布），或定向发到下一个档位；得到确认之后才确认路由队列上的消息，否则 `basic.nack` 并重新入队。缺少这两个消息头或值不合法的消息记 Error 日志后确认掉。
- 剩余延迟按应用的时钟算，档位里的停留由 RabbitMQ 计时。档位队列、路由队列与消息都持久，重启不丢；没有实例在消费路由队列时，到期的消息留在路由队列里，下一个实例启动之后接着路由。
- 改了档位：新档位按新名字声明，旧档位队列里的消息照旧到期回到路由队列，由新档位接着走；排空的旧队列由运维删除。

`Messaging.Kafka`：

- 档位主题 `<TopicPrefix>_delay.<档位的毫秒数>`：主题文法不以 `_` 开头，不与应用的主题重名。消息键是信封的 `xihankey`，值是结构化 JSON，消息头 `x-xihan-topic` 与 `x-xihan-not-before` 同 RabbitMQ，时间戳是写入时应用的时钟。
- 排期：剩余延迟不大于 0 的与发布相同；否则写进所选档位的主题，一次等全部投递报告。
- 转发：每个实例启动消费时以消费组 `<ConsumerGroup>:delay` 按正则 `^<TopicPrefix>_delay\.[0-9]+$` 订阅全部档位主题（竞争，没有已提交的位点时从最早位点开始）：还不存在的档位主题不报错，建出之后在下一次元数据刷新时加入（转发消费者把刷新间隔设成 30 秒，`Properties` 里写了 `topic.metadata.refresh.interval.ms` 时照它）。档位消息在 `时间戳 + 档位` 之前不处理：暂停它所在的分区、把位点退回这条，到时恢复，别的分区照常走。到了时间按剩余延迟写进目标主题 `<TopicPrefix><topic>`（尝试号 1，键与值原样）或下一个档位，得到投递报告之后才提交位点；写入失败按「流」第 2 条回退，`RedeliveryDelaySeconds` 后再来。缺少消息头或值不合法的消息记 Error 日志后提交过去。
- 预建主题：关闭了自动建主题的部署，除了「流」一节列出的主题，还要预建全部档位主题。档位主题的保留期（`retention.ms`）要大于最大的档位加上转发可能的停顿，否则还没到期的消息会被删掉。

## 领域事件

聚合（`IAggregateRoot<TKey>`，RFC-0005）在工作单元内记录的领域事件由 Messaging 子系统派发：

1. 应用登记事件类型：`services.AddDomainEvent<OrderPlaced>(topic: "orders", type: "orders.placed", jsonContext.OrderPlaced, subject: e => $"order/{e.OrderId:N}")`——主题（主题文法）、CloudEvents `type`、源生成的序列化元数据（不经反射）与可选的 `subject` 选择器进 `DomainEventRegistry`（容量 10000）；首次登记同时注册 `IDomainEventDispatcher` 的实现 `DomainEventDispatcher`（作用域，用当前作用域的 `IMessagePublisher`）。同一事件类型重复登记抛 `FrameworkException`（`MESSAGING_VALIDATION_004`）。
2. 派发时机由 Transaction 阶段决定（RFC-0005）：处理器成功后、提交前，把工作单元登记的聚合的事件按登记映射成信封：`id` 为新 UUID v7（`N` 格式）、`source` 为 `/{topic}`、`type` 为登记的类型、`subject` 由选择器给出（没有则省略）、`time` 为 `IDomainEvent.OccurredAt`、`dataschema` 为这个 `type` 登记的数据模式（见「框架事件的数据模式」，没有登记则省略；2026-11-27 写明，ADR-0323）、`data` 为事件对象的 JSON；当前工作单元有租户时带 `xihantenant` 扩展；其余扩展由发布者按「信封」一节从当前调用补齐（追踪链、关联 ID 不断开）。
3. 同一主题的事件一次 `PublishManyAsync`（批量优先），主题按首次出现顺序；任一项失败即派发失败（返回第一个失败），调用回滚。全部成功后清空每个聚合的缓冲。
4. 装配了发件箱时 `IMessagePublisher` 是 `OutboxPublisher`：事件随业务写入同一事务落进发件箱表；没有发件箱时直接发布到代理。
5. 事件类型未登记 → `MESSAGING_VALIDATION_003`（不静默跳过）。

## 框架事件的数据模式

框架自己构造、发布的事件按 CloudEvents `type` 带上应用登记的 `dataschema`（2026-11-27 写明，ADR-0323；以前领域事件、调度与工作流发布的信封都不带它，要带只能由应用自己构造信封发布）：

1. 应用登记：`services.AddMessageDataSchema(type: "orders.placed", dataSchema: "https://example.com/schemas/order-placed.json")`，一个 `type` 一个数据模式，进一张登记表（.NET 的 `MessageDataSchemas`，以实例注册为单例，按 `type` 的序数比较查找）。也可以从配置登记（2026-11-27 写明，ADR-0332；以前只能在代码里登记，`type` 带点号，写不成环境变量的配置键）：配置节 `XiHan:Messaging:DataSchemas` 是一个数组，每项两个成员 `Type` 与 `DataSchema`，环境变量写成 `XiHan__Messaging__DataSchemas__0__Type` 与 `XiHan__Messaging__DataSchemas__0__DataSchema`。
   - 配置在消息子系统装配时读一次（.NET 是 `MessagingOptions.FromConfiguration` 读出 `MessagingOptions.DataSchemas`，消息 Provider 的特性经 `MessagingRegistration.Configure` 把它们登记进同一张表），之后与代码登记的没有分别；数组为空或没有这个节时不登记任何模式。
   - 每项两个成员都要有：缺一个、值是空串或只有空白、有孤立的代理项，都是装配错误，启动即失败（.NET 读配置时抛出 `ArgumentException`，消息带出错的配置键，如 `XiHan:Messaging:DataSchemas:0:Type`）。
   - 重复与冲突照第 4 条：配置里两项是同一个 `type` 同一个值只记一次，值不同即启动失败；配置与代码登记了同一个 `type`，值相同只记一次，值不同即启动失败（不论谁先登记），不取先登记的、也不取后登记的，配置不悄悄顶掉代码登记的。
2. 构造信封时按自己的 `type` 查这张表，查到即带上这个 `dataschema`，查不到不带。查的是这三类信封：
   - 领域事件（上一节）：`type` 是 `AddDomainEvent` 登记的类型。
   - 调度的事件（RFC-0013「引擎」的事件）：`scheduling.job.*` 与 `scheduling.run.*`。
   - 工作流的事件（RFC-0021「实例与执行」的事件），含 `PublishEvent` 活动发布的 `workflow.custom`。
3. 值的规则就是「信封」的 `dataschema`：非空字符串，与 `source` 一样不核对 URI 语法、不要求绝对 URI（.NET 照 `MessageEnvelope.DataSchema` 也拒绝只有空白的值）；另外不能有孤立的代理项（RFC-0001「孤立的代理项」），这样的值写不进结构化 JSON 与 binary 的头（「信封」的写出）。`type` 不能是空串、只有空白或有孤立的代理项。不合即登记时抛出参数异常（.NET 的 `ArgumentException`），装配失败，不等到发布时才发现。
4. 同一个 `type` 再登记同一个值只记一次；登记另一个值是装配错误，抛出参数异常，不取先登记的，也不取后登记的。登记表有界：10000 个 `type`，满了再登记新的 `type` 抛出（.NET 的 `InvalidOperationException`）。
5. 只作用于第 2 条的三类信封。应用自己构造的信封、CloudEvents 入站读进来的信封、插件发布的信封与 Webhook 发布者发出的信封都照原样，不按这张表补；发布者（`DirectPublisher`、`OutboxPublisher`）与代理也不补。框架不按它取模式或校验数据（同「信封」）。
6. 没有登记任何数据模式时，三类信封与以前相同。

## 发件箱

`OutboxFeature` 需要 `messaging.queue@1` 与 `persistence.relational@1`：

- 把 `IMessagePublisher` 换成 `OutboxPublisher`：有活动工作单元时写入 `OutboxMessage` 表（随业务事务提交或回滚；批量发布用仓储的 `AddRangeAsync` 一次写入），没有时直接发布。
- Provider 提供 `messaging.delayed@1`（容器里有 `IMessageScheduler`）时同样把它换成 `OutboxScheduler`（2026-11-30，ADR-0366）：有活动工作单元时写入发件箱表，`NotBefore` 与 `NextAttemptAt` 都是 `NotBefore` 与写入时刻中较晚的那个，与业务写入同一事务、批量一次写入；没有时交给 Provider 的 `IDelayedMessageBroker`。投递循环到了 `NextAttemptAt` 才取到这一行，与首次投递的消息一样按主题成批发布，之后的退避、死信与重投与别的行相同（重投把 `NextAttemptAt` 设为现在，`NotBefore` 不变）。
- 后台循环按 `PollInterval`（默认 1 秒）每轮一个工作单元（只覆盖发件箱行的状态写回与保留期清理；代理不在事务里，发出去的收不回来）：取到期的消息（未投递、未进死信、`NextAttemptAt` 为空或已到；按创建时间，最多 `BatchSize`，默认 100，取 1 到 `EntityQuery.DefaultMaxTake`（1000）：每轮按它分页查发件箱表，超出在解析配置时拒绝），按下面的发布单元发布，发布过的每条计一次尝试：
  - 成功记投递时间 `DispatchedAt`。
  - 失败记原因 `LastError`，`NextAttemptAt` 推后 `RetryDelay`（默认 5 秒）乘以 2 的（尝试次数减一）次方，不超过 `MaxRetryDelay`（默认 5 分钟）。对任何尝试次数、任何一对间隔与上限都如此：乘积超过上限（含超出实现的数值范围）即取上限，不截断指数（2026-11-24 写明，ADR-0283；以前 .NET 把指数截在 30，`MaxRetryDelay` 大于 `RetryDelay` 的 2 的 30 次方倍时停在 `RetryDelay × 2^30`，到不了上限）。
  - 尝试达到 `MaxAttempts`（默认 10），或载荷无法解码（`MESSAGING_VALIDATION_002`，重试也解不开），记 `DeadLetteredAt` 进死信：不再取到，行保留供排查，经重投入口重新投递（见下面「死信重投」；2026-11-24 修订，ADR-0272，以前写的是自己把 `DeadLetteredAt` 置空、`NextAttemptAt` 设为现在）。
  - 退避中与死信的消息不占批次，永久失败的消息不挡后面的消息。
- 发布单元：首次投递的消息按主题合成一次 `PublishManyAsync`（主题按首次出现的顺序，组内保持创建顺序）；重试的消息（`Attempts` 不为 0）每条单独一次 `PublishManyAsync`。代理整批抛出时分不出是哪一条，上一次失败时它可能就是让整批失败的那条，单独发布才不会让同批的别的消息跟着它一起退避、一起进死信。
- 代理抛出与返回失败同样计入（2026-11-03 修订，ADR-0108；此前整轮回滚、不计尝试，某条消息让代理一直抛出时它永远进不了死信，同批与排在后面的消息也一直发不出去）：
  - 抛出的那次调用里的每条记一次失败的尝试，按上面的规则退避或进死信。`LastError` 与代理返回的失败同形，是 `MESSAGING_UNAVAILABLE_001`，原因 `reason` 取框架异常（`FrameworkException`，代理契约里的基础设施失败）的消息；别的异常的消息可能带连接串、主机名等，不进发件箱行，原因只写异常类型名。框架异常的消息只写框架自己的文字，不拼代理的异常消息（2026-11-04，ADR-0115）：Kafka 与 RabbitMQ 把代理异常放在 `InnerException`，Kafka 投递报告的失败只写错误码，原文进日志；`ReplayAsync` 遇到代理异常时 `reason` 只写异常类型的全名，完整异常进日志。
  - 每次抛出的调用记一条 Warning 日志（带异常，不带载荷）；每条消息的失败与进死信照旧各记一条。
  - 本轮随即停止发布：代理可能整体不可用，余下的消息不计尝试、不写回，留到下一轮；本轮已有的结果照常提交。一轮至多一次抛出的调用，代理不可达时不会把整批逐条试一遍，一轮的时长以一次调用的超时为界。
  - 不是调用方取消引起的 `OperationCanceledException`（代理客户端自己的超时）也是一次失败。
- 调用方取消（宿主停止：`OperationCanceledException` 且循环的令牌已取消）不是失败：本轮回滚，不计尝试、不进死信，本轮已发出的下一轮重发。存储失败（读不出、写不回、提交失败）同样回滚本轮，循环记日志后继续。
- 代理长时间不可达时，积压的消息按同样的规则累计尝试；一轮只有一次调用抛出，消息累计尝试比逐条失败更慢。缺省参数下一条消息连续失败约 20 分钟才进死信，需要更长的容忍度时调大 `MaxAttempts` 或 `MaxRetryDelay`；进了死信的经「死信重投」重投。
- 投递覆盖租户分片库（2026-11-12 修订，ADR-0211；此前只轮询默认库，EF Core Provider 在带分片的调用里把发件箱行连同业务写入一起写进租户库，这些消息永远发不出去）：
  - 装配了租户分片（容器里有 `ITenantStore`、`ITenantShardResolver` 与 `TenantShardScope`）且 `IncludeShards` 为真（默认）时，一轮先投递默认库，再逐个投递分片库；每个库各自一个工作单元、各自最多 `BatchSize` 条，返回值是各库之和。
  - 分片清单：从租户目录逐页读出全部租户（含停用的：停用之前写进发件箱的消息照常发出），经 `ITenantShardResolver` 解析，按连接串与数据库种类去重，每个分片库取它的第一个租户。投递这个库时新建作用域，先以 `TenantShardScope` 绑定这个分片、再取工作单元与仓储，工作单元的租户是这个租户。
  - 清单每 `ShardRefreshInterval`（默认 1 分钟）重读一次，新建的分片库最迟在这之后纳入。重读失败（租户目录或解析器返回失败）记 Warning 日志、沿用上一次的清单，下一轮再读。
  - 一个库的存储失败不影响其他库：余下的库照常投递，全部轮完之后再抛出（一个库失败抛出它的异常，多个库失败抛出 `AggregateException`）。调用方取消立即抛出，余下的库不再投递。
  - 发件箱行落在哪个库由持久化 Provider 决定。SqlSugar 把不实现 `IMultiTenant` 的发件箱行留在默认连接，分片轮次查到的仍是默认库，投递的结果不变、只多出查询，健康项却会重复计数（见下面的健康项），这时应当把 `IncludeShards` 设为假。分片库没有建发件箱表时分片轮次每轮失败；带分片的调用要发消息，分片库就必须有发件箱表。
- 投递成功的行保留 `DispatchedRetention`（默认 1 天）后由循环删除，每轮最多 `BatchSize` 行，与投递同一工作单元；为 0 时投递成功即在同一工作单元删除。死信行不自动删除。
- 死信重投（2026-11-24 增补，ADR-0272；.NET：`OutboxDeadLetters.RedriveManyAsync(ids)`）：批量优先（`conventions/batch-first.md`），逐项结果与入参同序、等长，单条是它的特例。
  - 行在死信里：`DeadLetteredAt` 置空、`NextAttemptAt` 设为现在、`Attempts` 归零，该项成功；`LastError` 保留，直到下一次投递的结果覆盖它。下一轮与首次投递的消息一样按主题成批发出。
  - 哪个库里都没有这一行 → `MESSAGING_NOTFOUND_001`。行存在但不在死信里（待投递、退避中或已投递）→ 不改动，`MESSAGING_CONFLICT_001`。写回时仓储逐项返回的失败原样作为该项的结果。
  - 重复的标识看见第一次的效果：第一次重投成功的，后面是 `MESSAGING_CONFLICT_001`；第一次没有改动行的，后面与第一次相同。空集合返回空列表，不触存储。
  - 覆盖的库与投递相同，按默认库、各分片库的顺序查找：每个库一个工作单元，一次读出、一次写回，全部标识有了着落即停。一个库的存储失败（含提交返回失败）不挡其他库；全部库看完之后还有标识没有着落时抛出（一个库失败抛出它的异常，多个库失败抛出 `AggregateException`），已经在别的库里重投的行保持已重投；全部标识都有着落时照常返回，失败的库只记 Warning 日志。取消在进入每个库之前与库内的读写上生效，已经提交的库不回退。
- 健康项 `messaging.outbox.backlog`（2026-11-24 增补，ADR-0272；以前发件箱没有健康项，积压与死信只进日志）：
  - 按 `HealthProbeInterval`（默认 15 秒，同时是单次探测的超时）探测，特性启动时先同步探一次。覆盖的库与投递相同：在默认库与每个分片库上各开一个只读工作单元（不经管道，RFC-0005「管道外的工作单元」；配了从库时读从库），数该投递的未投递行（没有投递成功、没有进死信、`NotBefore` 为空或已到，含退避中的）的条数与其中最老一条开始等待的时刻（`NotBefore`，为空时取创建时间），以及死信行的条数。还没到 `NotBefore` 的排期行不是积压，不计条数也不计等待时间；到了之后从 `NotBefore` 起算，失败退避中的照样计入（2026-11-30 修订，ADR-0366；以前不看 `NotBefore`，排在一天之后的消息让条目一直降级）。向量 `outbox-backlog.json`。条数各库相加，等待时间取各库里最长的。
  - 阈值都是超过才算：未投递的条数超过 `HealthMaxPending`（默认 1000）或最老一条等过 `HealthMaxPendingAge`（默认 5 分钟）时条目以 `MESSAGING_UNAVAILABLE_004` 降级（Degraded），死信的条数超过 `HealthMaxDeadLettered`（默认 0：有死信就降级）时以 `MESSAGING_UNAVAILABLE_005` 降级，都超过时报告前者。条目降级时应用照常接收调用。
  - 任何一个库读不出（连不上、没有发件箱表、提交返回失败、探测超时）即整次探测失败：条目以 `KERNEL_UNAVAILABLE_005` 降级，不报告不完整的数字，上一次的数字作废。
  - 条目的数据是最近一次成功数出的数字：`pending`、`oldestPendingSeconds`（整秒，没有未投递的行时为空值）、`deadLettered`、`databases`（数过的库数）；没有可用的数字时不带这些键。
  - 持久化 Provider 把发件箱行留在默认库时（SqlSugar），分片轮次读到的仍是默认库，默认库的行会按库数重复计数，这时应当把 `IncludeShards` 设为假。
- 表结构：`Topic` 长 128（主题文法上限），`LastError` 为长文本，`NextAttemptAt` 与 `DeadLetteredAt` 可空（加在已有数据的表上时旧行为空，视为到期、未进死信）。`NotBefore` 可空：立即发布的行为空，排期写入的行是开始该投递的时刻，此后不变（2026-11-30 加，ADR-0366；加在已有数据的表上时旧行为空，与立即发布的行相同）。索引 `(DispatchedAt, DeadLetteredAt, NextAttemptAt, CreatedAt)`：投递循环取到期的行在前三列上取范围，还没到期的排期行不被扫过；保留期清理按投递时间的范围，死信的计数落在前两列上（2026-11-30 修订，ADR-0366；以前是 `(DispatchedAt, DeadLetteredAt, CreatedAt)`，排期的行一多，取到期的行要逐条扫过它们）。
- 投递是至少一次：循环提交前崩溃会重复投递。

## 一致性

Provider 必须继承 `MessageBrokerConformance` 并通过全部用例，含信封的规范属性（含 `dataschema`，2026-11-25 补，ADR-0305）、扩展与数据完整到达处理器，批量发布：一次发布多条保持顺序、逐项结果、空集合、主题不合法逐项失败；发布到没人订阅的主题（单条与批量）成功；同一主题的竞争订阅与广播订阅各收到一次；两个实例连同一个代理时广播每个实例都收到、竞争只有一个实例收到（跨宿主共享代理的 Provider，内存代理以 `SupportsMultipleInstances = false` 跳过）。套件要能读到死信（2026-11-24 增补，ADR-0275；以前「进死信」只在各 Provider 自己的测试里核对）：Provider 的测试实现 `ReadDeadLettersAsync`（读出一个主题此刻的竞争订阅的死信里能解码的信封，按进入的顺序，不取走，还没有死信时返回空）；据此核对竞争订阅的投递用完尝试次数后带原信封进死信、只进一次，处理成功的消息与别的主题不受牵连，以及处理器正在处理时停止消费，这次投递不在原位重试、不进死信，重新开始消费后重新投递且尝试号不超过上限；最后一次尝试上被停止打断的同样如此——前几次尝试照常失败、最后一次正在处理时停止消费，重新开始消费后处理器必须再执行一次，不得不经处理就进死信（2026-11-24 增补，ADR-0284；以前这种情形留在各代理自己的测试里，Redis 与另外三家不一致）。提供 `messaging.stream@1` 的 Provider 还要继承 `MessageStreamConformance`（同键有序、按时刻重放）。提供 `messaging.delayed@1` 的 Provider 还要继承 `MessageSchedulerConformance`（2026-11-30，ADR-0366）：不早于 `NotBefore` 投递（按处理器收到的时刻与 Provider 判定到期的时钟核对）；`NotBefore` 已过的尽快投递；信封完整到达；批量的逐项结果、空集合、主题不合法逐项失败；同一时刻大量到期（多于实现一次搬运的条数）全部投递；持久化的 Provider 在排期之后、到期之前停掉宿主，以同样的配置起新宿主之后照样投递；有容量上限的实现排满时整批失败，已排的照常投递；判定到期用宿主时钟的实现另跑按时钟推进逐步到期与时钟回拨（回拨之后不提前投递）的用例。

向量（档 `messaging`，`conformance/vectors/messaging/`；2026-11-24，ADR-0277，以前这个档没有向量，各语言只能靠上面的行为套件对照 .NET）：

| 文件 | 内容 |
| --- | --- |
| `topics.json` | 主题文法的合法与不合法样例（含 128 个字符的上限两侧）、死信后缀的缺省值与死信主题 |
| `envelope-extensions.json` | 扩展属性名的文法与保留名（2026-11-25 补，ADR-0298），扩展属性与 Baggage 键的对应，承载追踪与分区键的扩展，不进入消息的 Baggage 键 |
| `instance-ids.json` | 实例标识文法的合法与不合法样例（含 64 个字符的上限两侧） |
| `outbox-backoff.json` | 发件箱失败之后的退避间隔（含次数很大时截在上限而不溢出，上限远大于间隔时照样到得了上限）与进死信的时机 |
| `delay-tiers.json` | 延迟投递的档位（2026-11-30，ADR-0366）：缺省档位，档位配置的合法与不合法样例，按剩余延迟选档（不超过剩余延迟的最大档位，不到最小档位时取最小档位，不大于 0 时投递） |
| `outbox-backlog.json` | 发件箱健康项数的积压（2026-11-30，ADR-0366）：一组行与此刻，算出该投递的未投递条数、最老一条的等待时间与死信条数（还没到 `NotBefore` 的不算，退避中的算，从 `NotBefore` 或创建时间起算） |
| `cloudevents-envelopes.json` | 信封的结构化 JSON 编码：必须读得出的文档与读出的信封，必须拒绝的文档（含「信封」五条里的每一类）；`dataschema` 的有、没有与不合法（2026-11-25 补，ADR-0305）；空的 `subject`（2026-11-27 补，ADR-0332） |

向量只收正文写明的规则。结构化 JSON 的这几类写法规范不作规定，向量不收，实现之间可以不同：只有空白的必填属性与 `dataschema`；规范属性的值写成 `null`（含 `data` 为 `null`，.NET 都当作没有写这个成员）；内容类型不是 JSON 而数据写在 `data` 里；内容类型是 JSON 而 `data_base64` 里不是 JSON；Base64 文本里的空白。`time` 的写法、扩展属性的非字符串值、`data` 与 `data_base64` 同时出现、重复的成员以前也在这张单子上，现在由「信封」写明并收进向量（2026-11-24 修订，ADR-0283）。生成的实例标识里机器名的归一化（「订阅方式」第 6 条）与各代理上的队列名、主题名、消费组名同样没有向量。

发件箱的存储经仓储，内存持久化与数据库 Provider 都要通过 `OutboxConformance`（Preview，`CreateFeature()` 返回持久化特性；2026-11-03，ADR-0108）：代理对某条消息一直抛出时按尝试上限、退避进死信，同批的其他消息照常发出；返回失败与抛出逐轮状态相同；调用方取消回滚本轮、不计尝试；不是调用方取消的 `OperationCanceledException` 计为失败；死信行经重投入口回到待投递（进死信时间写回空值、下一次投递时间设为现在、尝试次数归零），不存在的行、不在死信里的行与重复的标识各有各的结果，逐项结果与入参同序，空集合返回空列表，下一轮照常发出（2026-11-24 增补，ADR-0272）；工作单元内排期写进发件箱（`NotBefore` 与 `NextAttemptAt` 是给定的时刻），到期之前投递循环不取它、之后按主题成批发布，工作单元之外排期直接交给 Provider、不写行，还没到期的行不算积压、到了之后从 `NotBefore` 起算等待时间（2026-11-30 增补，ADR-0366）。

## 错误码

见 `conventions/error-codes.md` 中 `MESSAGING_*`。
