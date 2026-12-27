---
name: xihan-spec-testing-release
description: 在 XiHan Spec 仓库跑门禁、提交前验证或排查 CI 失败时使用，适用于 buf 的协议检查，以及用 XiHan.Framework 的架构测试核对登记表、档表、Schema 与向量；向量怎么写用 conformance，打规范标签用 version-release。
---

# XiHan Spec 门禁与验证

先读 `references/gates.md`，再以当前 `.github/workflows/ci.yml` 为事实源；本文与 CI 不一致时以 CI 为准并更新本文。

## 标准验证

动了 `plugin/plugin.proto` 时，在仓库根执行：

```bash
buf lint
buf format --diff --exit-code
buf breaking --against ".git#branch=origin/dev"
```

动了登记表、档表、RFC 状态行、Schema、向量或规范正文里的错误码时，在 XiHan.Framework 的检出里把 `framework/spec` 指到这个提交，再跑架构测试：

```bash
git -C framework/spec fetch <本仓库的本地克隆> dev
git -C framework/spec checkout --detach FETCH_HEAD
pwsh -File framework/scripts/Test-Project.ps1 Architecture
```

- 改了向量的用例或期望值，再跑回放它的那个测试项目。一次一个项目，绝对禁止全量单测（见 `AGENTS.md`「核对」）。
- 核对完不提交指针时，把 `framework/spec` 放回原来的提交。
- 不删向量用例、不改 CI 门槛制造通过；失败时保留输出作为证据。

推送、打标签与触发工作流会改变外部状态，只在用户明确要求时执行；推送后用 `gh run list --branch <分支>` 与 `gh run view <id>` 核对 CI。
