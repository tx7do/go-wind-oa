# 更新日志

本项目遵循 [Keep a Changelog](https://keepachangelog.com/zh-CN/1.1.0/) 规范，
版本号遵循 [语义化版本](https://semver.org/lang/zh-CN/)。

> 本文件自 2026-12-26 起开始记录，只记录对使用者有影响的功能性变更；
> 已发布版本的内容取自各版本的发布说明；更早的未发版提交不逐条回溯。

## [Unreleased]

（暂无）

## [0.2.0] - 2026-12-25

> 发布说明原文：[GitHub Release v0.2.0](https://github.com/tx7do/go-wind-oa/releases/tag/v0.2.0)

本版本包含报销凭证网页端上传闭环、全后端安全与业务闭环审计修复，以及大量回归与覆盖率单元测试。

### ✨ 新功能
- **admin**：报销明细行支持发票凭证网页上传，补齐网页报销闭环（`12b2eb9`）

### 🔒 安全修复
- **app**：修复移动端 6 类 OA 单据详情接口横向越权（IDOR）漏洞，新增 `ensureOwner` 归属校验守卫（`e8d8c84`）
- **admin / app**：修复 `UserProfileService.UpdateUser` 批量赋值越权提权漏洞（补齐判空与 `update_mask` fail-closed 校验）（`cf4014b`）
- **core**：将 `LoginRateLimiter` 完整接入 `AuthenticationService` 与 `wiring.go`，修复密码登录无限流与 `IsLocked` 未调用缺口；修复 `MFAService.DisableMFA` 按 `credential_id` 救援重置漏加跨租户隐私放行；移除 `UserCredentialRepo.Update` 残留 `.Debug()` 敏感 SQL 日志并改用常量时间比较（`634ce0b`）
- **core**：防止 `RoleService.Update` 受保护角色过滤后空 `update_mask` 绕过字段保护（`460380b`）
- **logging**：`getClientRealIP` 复用 `netutil.ClientIPFromRequest` 可信代理防 XFF 伪造解析；`ApiAuditLogMiddleware` 补充请求体判空与 64 KiB 读取上限（`d608252`）
- **pkg/middleware/auth**：`FromContext` 拒绝 typed-nil 指针（`73a525a`）

### 🐛 缺陷修复
- **backend**：修复 multipart 上传缺少 oneof 分派标记导致文件上传端点无法跑通的问题（`54e2d45`）
- **core**：修复审批委托 `Upsert` 重复设置撞唯一索引冲突、工作流超时升级无上级时每小时重复通知、超时通知缺少系统 viewer 上下文、`TaskService.Update` 调度器判空、用印申请 `file_count <= 0` 校验、Wi-Fi BSSID 大小写敏感、请假跨年扣减年度、并发超扣防护（`SumPendingDays`）、6 类 OA 单据 `SetInstanceID` 失败孤儿实例补偿、地理围栏/Wi-Fi 参数校验与更新不存在返回 `NotFound`、`pkg/authorizer` 空指针防护（`73a525a`）
- **core**：`ExpenseApplicationRepo.CreateWithItems` 补充数据库事务保证单头与明细原子写入（`23c8560`）
- **backend**：补充退回日志标签（`LogActionReturn`）与 `admin` 验证码客户端 nil 判空保护（`bac5caa`）
- **pkg/middleware/ent**：移除残留的 `oa-viewer-diag` 临时诊断日志（`c16a111`）

### 🧪 单元测试与覆盖率
- 新增回归与覆盖率单测覆盖 OA 6 类单据、工作流委托/解析/日志、限流与 MFA 缓存、SSE `HandleAuthorize`、`pkg/authorizer`、`pkg/entgo/viewer`、`pkg/netutil`、`pkg/utils`、`pkg/serviceid`、`pkg/task`、`pkg/middleware/ent`、`pkg/middleware/logging`。
- 修复 `pkg/utils/converter` 过期断言。

---
**Full Changelog**: https://github.com/tx7do/go-wind-oa/compare/v0.1.0...v0.2.0

## [0.1.0] - 2026-12-21

> 发布说明原文：[GitHub Release v0.1.0](https://github.com/tx7do/go-wind-oa/releases/tag/v0.1.0)

首个正式 tagged 发布。本版本完成 OA 产品完整性的 A 档差距闭环，管理端与移动端能力完全对齐，端到端冒烟 16 项全通。

### 审批引擎
- **手动催办**：待办列表/详情一键提醒当前审批人，与 24h 自动催办独立互备
- **退回重走**：退回至上游人工节点重新流转（引擎 fail-closed：仅限祖先节点、并行在途拒绝），审批日志新增 RETURN 动作
- **流程定义导入导出**：服务端图校验的 JSON 导入导出（DRAFT 落库），定义页可视化编辑器补字段排序
- 请假类型编辑（名称/结转策略）

### 网页端发起申请（原移动端专属）
- 「发起申请」枢纽页：请假（含额度链路）/报销（多行明细）/出差/加班/外出/用印 六类业务表单 + 通用动态表单
- 审批中心「我的申请」页签：状态跟踪 + 撤回
- admin API 暴露 SubmitApply/Withdraw/GetApplyForm 与五类业务 Submit

### 站内信实时投递
- 通知总线提炼为独立库 [go-utils/pubsub v0.0.1](https://github.com/tx7do/go-utils/tree/main/pubsub)（Redis Pub/Sub 跨进程扇出）
- 工作流通知：core 落库 → 总线广播 → admin/app 边缘服务 → 在线 SSE 会话
- 移动端 SSE 订阅（断线指数退避重连），通知页实时刷新

### 假期额度跨年结转
- 请假类型可配结转上限（0=年底清零），每日结算任务自动结转，幂等防重

### 移动端
- **租户员工可登录**：登录页新增租户编号（原仅平台超管可登录）
- 审批操作对齐：加签 / 退回重走 / 催办 / 撤回
- 登录缓存：账号/密码/租户编号回填

### 单测
- 退回 BFS 计算/错误映射/租户上下文/导入校验/通知投递（miniredis 真总线往返）等 30+ 用例；int64 定版遗留的 86 个前端存量类型错误清零

### 修复
- demo 数据：登录权限链种子（sys_permissions.code 全局唯一索引对齐）、补平台超管账号、EXPENSE 网关条件与业务契约对齐
- 陈年坑：core 收件人服务补实现 proto 声明的 Create RPC（admin 公告/群发收件人落库此前一直 Unimplemented）
- app 边缘服务总线订阅生命周期（defer 误关连接致订阅静默死亡）

### 文档
- 快速上手/管理后台/移动端教程按当前状态重写（三端「提交→审批」闭环已可纯界面演示）
- 三语 README 功能表更新；设计文档 SSE 投递链路与结转机制重写

**已知限制**：平台超管（租户 0）不能发起申请（租户隔离预期）；报销等五类单据的发票凭证上传仍为移动端专属；移动端工程本版未在 CI 编译验证（Flutter SDK 环境）。
