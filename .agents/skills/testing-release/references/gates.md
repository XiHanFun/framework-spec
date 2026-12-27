# 门禁

## CI（`.github/workflows/ci.yml`）

在 `main` 与 `dev` 的 push 和 pull request 上跑，可手动触发；同一引用的新运行取消旧运行。单个作业「插件协议」在 `ubuntu-latest` 上依次执行：

| 步骤 | 命令 | 失败时 |
| --- | --- | --- |
| 安装 buf | `bufbuild/buf-action`，`setup_only: true`，固定版本 | 升版本改 `ci.yml`，本机同步安装 |
| 协议 lint | `buf lint` | 改 `plugin/plugin.proto`；确需例外时写进 `buf.yaml` 并注明理由 |
| 协议格式 | `buf format --diff --exit-code` | `buf format -w` |
| 破坏性变更（PR） | `buf breaking --against ".git#branch=origin/<目标分支>"` | 线上不兼容只能新增协议版本并存（RFC-0024） |
| 破坏性变更（推送） | `buf breaking --against ".git#ref=<推送前的提交>"`，新建分支时跳过 | 同上 |

协议的生成代码在各实现的仓库里，改协议后由它们各自重新生成。

## XiHan.Framework 的架构测试核对什么

- `SpecRegistryTests`：错误码与能力 ID 的登记表自洽；正文、向量与协议里出现的框架错误码都在 `conventions/error-codes.md` 登记或撤销。
- `SpecProfileTests`：档表覆盖每个规范文件与每个向量文件，向量文件名不重复，子系统档名来自术语表，每个 RFC 状态行写的档与档表一致。
- `SpecSchemaTests`：两份 JSON Schema 能用；清单 Schema 对每个清单向量都与 RFC-0002 的读取步骤一致；应用清单 Schema 拒绝 `packaging/app-manifest.md` 字段表禁止的写法。
- `SpecVectorCoverageTests`：认领的档要求的向量都被回放或列为缺口。

这些检查不在本仓库的 CI 里：推送前没跑，就要到 XiHan.Framework 升子模块时才发现。

## 本机环境

- buf 从它的 [发布页](https://github.com/bufbuild/buf/releases) 下载单个可执行文件，或用包管理器安装，版本照 `ci.yml`。
