# 贡献指南

感谢关注 GoWind OA（风行协同办公）！提交 PR 前请花两分钟读完本页。

## 行为准则

参与本项目即代表你同意遵守[行为准则](./.github/CODE_OF_CONDUCT.md)。请在讨论、Issue 与 PR 中保持友善与专业。

## 开发环境

前置工具与中间件的启动方式见 [backend/README.md](./backend/README.md)；各服务的构建命令见 [README「后端构建」](./README.md#后端构建)（Go 版本以 `backend/go.mod` 为准）。日常开发最常用的命令：

```bash
cd backend/app/core/service  && make ent api build   # core 无 openapi（纯 gRPC）
cd backend/app/admin/service && make openapi api build
cd backend/app/app/service    && make openapi api build
cd backend/api && buf generate --template buf.admin.typescript.gen.yaml   # 生成管理后台的 TS 客户端
cd backend/api && buf generate --template buf.app.dart.gen.yaml           # 生成移动端的 Dart 客户端
cd frontend/admin && pnpm i && pnpm dev     # 管理后台（Vue 3 + Element Plus）
cd frontend/mobile && flutter run           # 移动端（Flutter）
```

## 提交前自检

1. **先读仓内的开发指南**，它们是评审依据：后端见 [backend/AGENTS.md](./backend/AGENTS.md)（三服务架构、分层规约、错误处理、「新增业务模块 Checklist」），管理后台见 [frontend/admin/AGENTS.md](./frontend/admin/AGENTS.md)（编码规范、「新建 CRUD 模块清单」、常见陷阱、构建命令），移动端见 [frontend/mobile/AGENTS.md](./frontend/mobile/AGENTS.md)。
2. **不要手改生成产物**。改了 `.proto` 或 ent schema 后重新生成，并连同产物一并提交。`make ent` 的 `--feature privacy` 不可省——它是 `TenantPrivacy` 策略生效的前提。
3. **本地验证**。本仓目前没有 CI，合并前以你的本地结果为准：

   ```bash
   cd backend && go vet ./... && make test && make lint              # 后端（lint 需已安装 golangci-lint）
   cd frontend/admin && pnpm type-check && pnpm lint                 # 管理后台；lint 会自动修复格式，提交前看一眼 diff
   ```

4. **多租户与审批边界**：业务数据的读写必须带租户过滤；审批的办理 / 转交 / 撤回必须由服务端校验办理人身份，移动端单据详情要校验归属；不引入硬编码的密钥 / 凭据，catch 到的错误不要静默吞掉。
5. **文档**：README 是三语（`README.md` / `README.en-US.md` / `README.ja-JP.md`），改了功能或命令请三份同步；对使用者可见的变更在 [CHANGELOG.md](./CHANGELOG.md) 的 Unreleased 下加一条。

## 提交规范

采用 [Conventional Commits](https://www.conventionalcommits.org/zh-hans/)：`<type>(<scope>): <subject>`，常用 type 有 `feat` / `fix` / `docs` / `refactor` / `perf` / `test` / `build` / `ci` / `chore`；`scope` 可选，对应受影响的服务（`admin` / `app` / `core`）。标题中英文均可，结尾不加句号。

## 提交 Pull Request

1. 基于最新的 `main` 创建特性分支（如 `feat/your-feature`），不要直接在 `main` 上开发
2. 标题遵循提交规范；描述里写清动机、改动内容与自测方式
3. 涉及数据库迁移、配置项或接口契约变更的，在描述里单独列出
4. 一个 PR 只解决一个问题，便于评审与回退

## 报告问题

提 Issue 请附：版本（tag 或 commit hash）、环境（操作系统、Go / Node / pnpm 版本）、最小复现步骤、期望与实际行为。**安全漏洞请按 [SECURITY.md](./SECURITY.md) 私下上报，勿开公开 Issue。**
