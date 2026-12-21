BEGIN;

SET LOCAL search_path = public, pg_catalog;

-- 一次性清理相关表并重置自增（包含外键依赖）
TRUNCATE TABLE public.sys_tenants,
               public.sys_users,
               public.sys_user_credentials,
               public.sys_org_units,
               public.sys_positions,
               public.sys_memberships,
               public.sys_membership_roles,
               public.sys_roles,
               public.sys_permissions,
               public.sys_role_permissions,
               public.sys_user_roles,
               public.sys_tasks,
               public.sys_login_policies,
               public.sys_dict_types,
               public.sys_dict_entries,
               public.sys_dict_entry_i18n,
               public.internal_message_categories,
               public.sys_plan_modules,
               public.sys_plan_quotas,
               public.sys_plans,
               public.sys_user_mfa_factors,
               public.oa_attendance_setting,
               public.oa_attendance_record,
               public.oa_business_trip_application,
               public.oa_expense_application,
               public.oa_expense_item,
               public.oa_holiday,
               public.oa_leave_application,
               public.oa_leave_balance,
               public.oa_leave_type,
               public.oa_outing_application,
               public.oa_overtime_application,
               public.oa_seal_application,
               public.oa_workflow_definition,
               public.oa_workflow_instance,
               public.oa_workflow_token,
               public.oa_workflow_log,
               public.oa_workflow_task,
               public.oa_workflow_delegation,
               public.oa_geofence,
               public.oa_wifi_fingerprint,
               public.internal_messages,
               public.internal_message_recipients,
               public.files
RESTART IDENTITY CASCADE;

-- ----------------------------
-- 插入 sys_tenants 租户
-- ----------------------------
INSERT INTO public.sys_tenants(id, name, code, type, audit_status, status, admin_user_id, created_at)
VALUES (1, '测试租户', 'super', 'PAID', 'APPROVED', 'ON', 2, now())
;
SELECT setval('sys_tenants_id_seq', (SELECT MAX(id) FROM sys_tenants));

-- ----------------------------
-- 插入 sys_users 租户用户（管理员 + 普通员工，普通员工用于委托/通讯录等演示）
-- ----------------------------
INSERT INTO public.sys_users (id, tenant_id, username, nickname, realname, email, gender, created_at)
VALUES
    -- 1. 平台超级管理员（tenant_id=0；密码同 admin）
    (1, 0, 'admin', '平台超管', '平台超管', 'admin@go-wind.local', 'MALE', now()),
    -- 2. 租户管理员（TENANT_ADMIN）
    (2, 1, 'tenant_admin', '租户管理', '张管理员', 'tenant@company.com', 'MALE', now()),
    -- 3. 普通员工（无管理角色，研发一部后端开发专员；审批委托 demo 的被委托人）
    (3, 1, 'zhangsan', '张三', '张三', 'zhangsan@company.com', 'MALE', now())
;
SELECT setval('sys_users_id_seq', (SELECT MAX(id) FROM sys_users));

-- ----------------------------
-- 插入 sys_user_credentials 用户凭证（密码统一为admin，哈希值与原admin一致，方便测试）
-- ----------------------------
INSERT INTO public.sys_user_credentials (tenant_id, user_id, identity_type, identifier, credential_type, credential, status,
                                         is_primary, created_at)
VALUES
    -- 平台超管（对应users表id=1，tenant_id=0，账号 admin/admin）
    (0, 1, 'USERNAME', 'admin', 'PASSWORD_HASH', '$2a$10$yajZDX20Y40FkG0Bu4N19eXNqRizez/S9fK63.JxGkfLq.RoNKR/a', 'ENABLED', true, now()),
    (0, 1, 'EMAIL', 'admin@go-wind.local', 'PASSWORD_HASH', '$2a$10$yajZDX20Y40FkG0Bu4N19eXNqRizez/S9fK63.JxGkfLq.RoNKR/a', 'ENABLED', false, now()),
    -- 租户管理员（对应users表id=2，tenant_id=1）
    (1, 2, 'USERNAME', 'tenant_admin', 'PASSWORD_HASH', '$2a$10$yajZDX20Y40FkG0Bu4N19eXNqRizez/S9fK63.JxGkfLq.RoNKR/a', 'ENABLED', true, now()),
    (1, 2, 'EMAIL', 'tenant@company.com', 'PASSWORD_HASH', '$2a$10$yajZDX20Y40FkG0Bu4N19eXNqRizez/S9fK63.JxGkfLq.RoNKR/a', 'ENABLED', false, now()),
    -- 普通员工（对应users表id=3，密码同 admin）
    (1, 3, 'USERNAME', 'zhangsan', 'PASSWORD_HASH', '$2a$10$yajZDX20Y40FkG0Bu4N19eXNqRizez/S9fK63.JxGkfLq.RoNKR/a', 'ENABLED', true, now())
;
SELECT setval('sys_user_credentials_id_seq', (SELECT MAX(id) FROM sys_user_credentials));

-- ----------------------------
-- 插入 sys_org_units 组织架构单元
-- ----------------------------
INSERT INTO public.sys_org_units (id, tenant_id, parent_id, type, name, code, description, path, sort_order, leader_id, status, created_at)
VALUES
    (1, 1, NULL, 'COMPANY', 'XX集团总部', 'HEADQUARTERS', '集团核心管理机构，统筹全集团战略规划、业务管控及资源调配', '/1', 1, 1, 'ON', now()),
    (2, 1, 1, 'DIVISION', '技术部', 'TECH', '负责集团整体技术架构规划、研发管理、系统运维及技术创新', '/1/2', 2, 5, 'ON', now()),
    (3, 1, 1, 'DIVISION', '财务部', 'FIN', '负责集团财务核算、资金管理、税务筹划、预算编制及财务风控', '/1/3', 3, 8, 'ON', now()),
    (4, 1, 1, 'DIVISION', '人事部', 'HR', '负责人力资源规划、招聘配置、薪酬绩效、员工培训及组织发展', '/1/4', 4, 9, 'ON', now()),
    (5, 1, 2, 'DEPARTMENT', '研发一部', 'DEV-1', '聚焦新能源领域产品研发、技术迭代及核心模块开发', '/1/2/5', 1, 6, 'ON', now()),
    (6, 1, 1, 'REGION', '华北大区', 'NORTH', '负责华北区域市场运营、客户维护、销售管理及本地化服务落地', '/1/6', 3, 12, 'ON', now()),
    (7, 1, 1, 'SUBSIDIARY', '广州分公司', 'GZ', '负责华南区域（广州及周边）业务拓展、客户服务及本地化运营', '/1/7', 5, 2, 'ON', now()),
    (8, 1, 1, 'SUBSIDIARY', '深圳子公司', 'SZ', '负责深圳区域市场开拓、科技创新业务落地及高端客户对接', '/1/8', 6, 4, 'ON', now()),
    (9, 1, 1, 'DIVISION', '销售部', 'SALES', '统筹集团整体销售策略制定、销售团队管理及业绩目标达成', '/1/9', 7, 16, 'ON', now()),
    (10, 1, 9, 'DEPARTMENT', '海外事业部', 'INTL', '负责海外市场拓展、国际客户合作、跨境业务管理及本地化运营', '/1/9/10', 1, 17, 'ON', now()),
    (11, 1, 10, 'TEAM', '海外销售组', 'INTL-SALES-1', '具体执行海外市场销售任务，跟进客户需求及订单落地', '/1/9/10/11', 1, 18, 'ON', now()),
    (12, 1, 5, 'PROJECT', '新能源项目组', 'NEO-PROJ', '专项负责新能源项目的研发、落地、运营及成果转化', '/1/2/5/12', 1, 6, 'ON', now()),
    (13, 1, 1, 'COMMITTEE', '审计委员会', 'AUDIT', '独立开展集团内部审计、风控检查、合规监督及问题整改跟进', '/1/13', 8, 12, 'ON', now()),
    (14, 1, 1, 'DEPARTMENT', '客服部', 'CS', '负责全集团客户咨询、投诉处理、售后服务及客户满意度提升', '/1/14', 9, 11, 'ON', now()),
    (15, 1, 14, 'TEAM', '客服一组', 'CS-1', '承接华南区域客户服务、售后问题处理及客户关系维护', '/1/14/15', 1, 20, 'ON', now())
;
SELECT setval('sys_org_units_id_seq', (SELECT MAX(id) FROM sys_org_units));

-- ----------------------------
-- 插入 sys_positions 岗位数据
-- ----------------------------
INSERT INTO public.sys_positions (id, tenant_id, type, name, code, org_unit_id, reports_to_position_id, description, job_family, job_grade, level, headcount, is_key_position, status, sort_order, created_at)
VALUES
    (1, 1, 'LEADER', '技术总监', 'TECH-DIRECTOR-001', 2, NULL, '负责公司整体技术战略规划、团队管理及核心技术决策', 'TECH', 1, 1, 1, true, 'ON', 1, now()),
    (2, 1, 'MANAGER', '技术部经理', 'TECH-MANAGER-001', 2, 1, '负责技术部日常管理、项目排期及团队协作', 'TECH', 2, 2, 1, true, 'ON', 2, now()),
    (3, 1, 'MANAGER', '前端主管', 'TECH-FE-LEADER-001', 2, 2, '负责前端团队开发管理、技术方案评审及需求落地', 'TECH', 3, 3, 3, false, 'ON', 3, now()),
    (4, 1, 'MANAGER', '后端主管', 'TECH-BE-LEADER-001', 2, 2, '负责后端服务架构设计、数据库优化及接口开发管理', 'TECH', 4, 3, 3, false, 'ON', 4, now()),
    (5, 1, 'REGULAR', '前端开发专员', 'TECH-FE-DEV-001', 2, 3, '负责Web/移动端前端页面开发、交互实现及兼容性优化', 'TECH', 5, 4, 5, false, 'ON', 5, now()),
    (6, 1, 'REGULAR', '后端开发专员', 'TECH-BE-DEV-001', 2, 4, '负责后端接口开发、业务逻辑实现及系统稳定性维护', 'TECH', 6, 4, 5, false, 'ON', 6, now()),
    (7, 1, 'REGULAR', '测试工程师', 'TECH-TEST-001', 2, 2, '负责项目功能测试、性能测试及自动化测试脚本开发', 'TECH', 3, 4, 3, false, 'ON', 7, now()),
    (8, 1, 'LEADER', '人力总监', 'HR-DIRECTOR-001', 2, NULL, '负责人力资源战略规划、组织架构设计及人才梯队建设', 'HR', 1, 1, 1, true, 'ON', 1, now()),
    (9, 1, 'MANAGER', '招聘主管', 'HR-RECRUIT-LEADER-001', 2, 8, '负责公司各部门招聘需求对接、简历筛选及面试安排', 'HR', 2, 2, 1, false, 'ON', 2, now()),
    (10, 1, 'REGULAR', '薪酬绩效专员', 'HR-C&P-001', 2, 8, '负责员工薪酬核算、绩效考核制度落地及社保公积金管理', 'HR', 3, 2, 1, false, 'ON', 3, now()),
    (11, 1, 'REGULAR', 'HRBP', 'HR-BP-001', 2, 8, '对接业务部门，提供人力资源支持（入离职、员工关系等）', 'HR', 4, 2, 1, false, 'ON', 4, now()),
    (12, 1, 'LEADER', '财务总监', 'FIN-DIRECTOR-001', 2, NULL, '负责公司财务战略、预算管理及财务风险控制', 'FIN', 1, 1, 1, true, 'ON', 1, now()),
    (13, 1, 'MANAGER', '会计主管', 'FIN-ACCOUNT-LEADER-001', 2, 12, '负责账务处理、财务报表编制及税务申报管理', 'FIN', 2, 2, 1, false, 'ON', 2, now()),
    (14, 1, 'REGULAR', '出纳专员', 'FIN-CASHIER-001', 2, 13, '负责日常资金收付、银行对账及票据管理', 'FIN', 3, 3, 1, false, 'ON', 3, now()),
    (15, 1, 'REGULAR', '成本会计', 'FIN-COST-001', 2, 13, '负责成本核算、成本分析及成本控制方案制定', 'FIN', 4, 3, 1, false, 'ON', 4, now()),
    (16, 1, 'LEADER', '市场总监', 'MKT-DIRECTOR-001', 4, NULL, '负责市场战略规划、品牌建设及营销活动策划', 'MKT', 1, 1, 1, true, 'ON', 1, now()),
    (17, 1, 'MANAGER', '新媒体运营主管', 'MKT-NEWS-LEADER-001', 4, 16, '负责新媒体平台内容运营及用户增长', 'MKT', 2, 2, 1, false, 'ON', 2, now()),
    (18, 1, 'REGULAR', '活动策划专员', 'MKT-EVENT-001', 4, 16, '负责线下活动策划、执行及效果复盘', 'MKT', 3, 3, 1, false, 'ON', 3, now()),
    (19, 1, 'REGULAR', '市场调研专员', 'MKT-RESEARCH-001', 4, 16, '负责行业动态调研、竞品分析及市场趋势报告撰写', 'MKT', 4, 3, 1, false, 'ON', 4, now()),
    (20, 1, 'REGULAR', '行政助理', 'ADMIN-ASSIST-001', 2, 8, '负责办公用品采购、会议安排等行政工作（已合并至HRBP）', 'ADMIN', 5, 5, 1, false, 'OFF', 5, now())
;
SELECT setval('sys_positions_id_seq', (SELECT COALESCE(MAX(id), 1) FROM sys_positions));

-- ----------------------------
-- 插入 sys_memberships 用户-租户关联关系
-- ----------------------------
INSERT INTO public.sys_memberships (id, tenant_id, user_id, org_unit_id, position_id, role_id, is_primary, status)
VALUES
    (2, 1, 2, null, null, 2, true, 'ACTIVE'),
    (3, 1, 3, 5, 6, null, true, 'ACTIVE');
SELECT setval('sys_memberships_id_seq', (SELECT COALESCE(MAX(id), 1) FROM sys_memberships));

-- ----------------------------
-- 插入 sys_membership_roles 租户成员-角色关联关系
-- ----------------------------
INSERT INTO public.sys_membership_roles (id, membership_id, tenant_id, role_id, is_primary, status)
VALUES (2, 2, 1, 2, true, 'ACTIVE');
SELECT setval('sys_membership_roles_id_seq', (SELECT COALESCE(MAX(id), 1) FROM sys_membership_roles));

-- ----------------------------
-- 登录权限链种子：登录闸门要求 角色→角色权限→权限码 sys:access_backend
-- （平台超管 tid=0/uid=1 与租户 1 全员 uid=2/3 各自贯通；表数据此前仅由
--   smokeseed 运行时创建，导入 demo SQL 的全新库缺这段会导致全部账号无法登录）
-- ----------------------------
INSERT INTO public.sys_roles (id, tenant_id, name, code, type, status, sort_order, is_protected, created_at, updated_at)
VALUES
    (1, 0, '平台管理员', 'PLATFORM_ADMIN', 'SYSTEM', 'ON', 1, true, now(), now()),
    (2, 1, '租户管理员', 'TENANT_ADMIN', 'TENANT', 'ON', 1, false, now(), now())
;
SELECT setval('sys_roles_id_seq', (SELECT COALESCE(MAX(id), 1) FROM sys_roles));

-- sys_permissions.code 全局唯一（uix_perm_code），权限单行（tenant_id=0），各租户角色经 role_permissions 引用。
INSERT INTO public.sys_permissions (id, tenant_id, name, code, status, created_at, updated_at)
VALUES
    (1, 0, '后台访问', 'sys:access_backend', 'ON', now(), now())
;
SELECT setval('sys_permissions_id_seq', (SELECT COALESCE(MAX(id), 1) FROM sys_permissions));

INSERT INTO public.sys_role_permissions (id, tenant_id, role_id, permission_id, effect, status, created_at, updated_at)
VALUES
    (1, 0, 1, 1, 'ALLOW', 'ON', now(), now()),
    (2, 1, 2, 1, 'ALLOW', 'ON', now(), now())
;
SELECT setval('sys_role_permissions_id_seq', (SELECT COALESCE(MAX(id), 1) FROM sys_role_permissions));

INSERT INTO public.sys_user_roles (id, tenant_id, user_id, role_id, is_primary, status, assigned_at, created_at, updated_at)
VALUES
    (1, 0, 1, 1, true, 'ACTIVE', now(), now(), now()),
    (2, 1, 2, 2, true, 'ACTIVE', now(), now(), now()),
    (3, 1, 3, 2, true, 'ACTIVE', now(), now(), now())
;
SELECT setval('sys_user_roles_id_seq', (SELECT COALESCE(MAX(id), 1) FROM sys_user_roles));

-- ----------------------------
-- 插入 sys_tasks 调度任务
-- ----------------------------
INSERT INTO public.sys_tasks(type, type_name, task_payload, cron_spec, enable, created_at)
VALUES
    ('PERIODIC', 'backup', '{ "name": "test"}', '0 * * * *', true, now())
;
SELECT setval('sys_tasks_id_seq', (SELECT MAX(id) FROM sys_tasks));

-- ----------------------------
-- 插入 sys_login_policies 登录策略
-- ----------------------------
INSERT INTO public.sys_login_policies(id, target_id, type, method, value, reason, created_at)
VALUES
    (1, 1, 'BLACKLIST', 'IP', '127.0.0.1', '无理由', now()),
    (2, 1, 'WHITELIST', 'MAC', '00:1B:44:11:3A:B7 ', '无理由', now())
;
SELECT setval('sys_login_policies_id_seq', (SELECT MAX(id) FROM sys_login_policies));

-- ----------------------------
-- 插入 sys_dict_types 字典类型
-- ----------------------------
INSERT INTO public.sys_dict_types (
    id, type_code, sort_order, is_enabled, created_at, updated_at
) VALUES
      (1, 'USER_STATUS', 10, true, now(), now()),
      (2, 'DEVICE_TYPE', 20, true, now(), now()),
      (3, 'ORDER_STATUS', 30, true, now(), now()),
      (4, 'GENDER', 40, true, now(), now()),
      (5, 'PAYMENT_METHOD', 50, true, now(), now())
;
SELECT setval('sys_dict_types_id_seq', (SELECT MAX(id) FROM sys_dict_types));

-- ----------------------------
-- 插入 sys_dict_entries 字典条目
-- ----------------------------
INSERT INTO public.sys_dict_entries (
    id, type_id, entry_value, numeric_value, sort_order, is_enabled, created_at, updated_at, tenant_id
) VALUES
      -- 用户状态
      (1, 1, 'NORMAL', 1, 1, true, now(), now(), 0),
      (2, 1, 'FROZEN', 2, 2, true, now(), now(), 0),
      (3, 1, 'CANCELED', 3, 3, true, now(), now(), 0),
      -- 设备类型
      (4, 2, 'TEMP_SENSOR', 101, 1, true, now(), now(), 0),
      (5, 2, 'CURRENT_METER', 102, 2, true, now(), now(), 0),
      (6, 2, 'GAS_DETECTOR', 103, 3, false, now(), now(), 0),
      -- 订单状态
      (7, 3, 'PENDING', 1, 1, true, now(), now(), 0),
      (8, 3, 'PAID', 2, 2, true, now(), now(), 0),
      (9, 3, 'SHIPPED', 3, 3, true, now(), now(), 0),
      (10, 3, 'COMPLETED', 4, 4, true, now(), now(), 0),
      (11, 3, 'CANCELED', 5, 5, true, now(), now(), 0),
      -- 性别
      (12, 4, 'MALE', 1, 1, true, now(), now(), 0),
      (13, 4, 'FEMALE', 2, 2, true, now(), now(), 0),
      (14, 4, 'UNKNOWN', 0, 3, true, now(), now(), 0),
      -- 支付方式
      (15, 5, 'ALIPAY', 1, 1, true, now(), now(), 0),
      (16, 5, 'WECHAT', 2, 2, true, now(), now(), 0),
      (17, 5, 'UNIONPAY', 3, 3, true, now(), now(), 0),
      (18, 5, 'CASH', 4, 4, false, now(), now(), 0)
;
SELECT setval('sys_dict_entries_id_seq', (SELECT MAX(id) FROM sys_dict_entries));

-- ----------------------------
-- 插入 sys_dict_entry_i18n 字典条目国际化
-- ----------------------------
INSERT INTO public.sys_dict_entry_i18n (
    entry_id, language_code, entry_label, description, sort_order, tenant_id, created_at, updated_at
) VALUES
      -- 用户状态
      (1, 'zh-CN', '正常', '用户可正常登录和操作', 1, 0, now(), now()),
      (2, 'zh-CN', '冻结', '因违规被临时冻结，需管理员解冻', 2, 0, now(), now()),
      (3, 'zh-CN', '注销', '用户主动注销，数据保留但不可登录', 3, 0, now(), now()),
      -- 设备类型
      (4, 'zh-CN', '温湿度传感器', '支持温度（-20~80℃）和湿度（0~100%RH）采集', 1, 0, now(), now()),
      (5, 'zh-CN', '电流仪表', '交流/直流电流测量，精度0.5级', 2, 0, now(), now()),
      (6, 'zh-CN', '气体探测器', '暂不支持，待硬件适配（2025Q4计划启用）', 3, 0, now(), now()),
      -- 订单状态
      (7, 'zh-CN', '待支付', '下单后未支付，超时自动取消', 1, 0, now(), now()),
      (8, 'zh-CN', '已支付', '支付成功，等待发货', 2, 0, now(), now()),
      (9, 'zh-CN', '已发货', '商品已出库，物流配送中', 3, 0, now(), now()),
      (10, 'zh-CN', '已完成', '用户确认收货，订单结束', 4, 0, now(), now()),
      (11, 'zh-CN', '已取消', '用户或系统取消订单', 5, 0, now(), now()),
      -- 性别
      (12, 'zh-CN', '男', '', 1, 0, now(), now()),
      (13, 'zh-CN', '女', '', 2, 0, now(), now()),
      (14, 'zh-CN', '未知', '用户未填写时默认值', 3, 0, now(), now()),
      -- 支付方式
      (15, 'zh-CN', '支付宝', '支持花呗、余额宝', 1, 0, now(), now()),
      (16, 'zh-CN', '微信支付', '需绑定微信', 2, 0, now(), now()),
      (17, 'zh-CN', '银联支付', '支持信用卡、储蓄卡', 3, 0, now(), now()),
      (18, 'zh-CN', '现金支付', '线下支付，已废弃（2025-01停用）', 4, 0, now(), now()),

      -- User Status
      (1, 'en-US', 'Normal', 'User can log in and operate normally', 1, 0, now(), now()),
      (2, 'en-US', 'Frozen', 'Temporarily frozen due to violation; requires admin to unfreeze', 2, 0, now(), now()),
      (3, 'en-US', 'Canceled', 'User voluntarily canceled; data retained but login disabled', 3, 0, now(), now()),

      -- Device Type
      (4, 'en-US', 'Temperature & Humidity Sensor', 'Supports temperature (-20~80°C) and humidity (0~100% RH) measurement', 1, 0, now(), now()),
      (5, 'en-US', 'Current Meter', 'Measures AC/DC current with 0.5-class accuracy', 2, 0, now(), now()),
      (6, 'en-US', 'Gas Detector', 'Not supported yet; hardware integration planned for Q4 2025', 3, 0, now(), now()),

      -- Order Status
      (7, 'en-US', 'Pending Payment', 'Order placed but not paid; auto-canceled if timeout', 1, 0, now(), now()),
      (8, 'en-US', 'Paid', 'Payment successful; awaiting shipment', 2, 0, now(), now()),
      (9, 'en-US', 'Shipped', 'Item has left warehouse; in transit', 3, 0, now(), now()),
      (10, 'en-US', 'Completed', 'User confirmed receipt; order closed', 4, 0, now(), now()),
      (11, 'en-US', 'Canceled', 'Order canceled by user or system', 5, 0, now(), now()),

      -- Gender
      (12, 'en-US', 'Male', '', 1, 0, now(), now()),
      (13, 'en-US', 'Female', '', 2, 0, now(), now()),
      (14, 'en-US', 'Unknown', 'Default value when user does not specify', 3, 0, now(), now()),

      -- Payment Method
      (15, 'en-US', 'Alipay', 'Supports Huabei and Yu’ebao', 1, 0, now(), now()),
      (16, 'en-US', 'WeChat Pay', 'Requires WeChat account binding', 2, 0, now(), now()),
      (17, 'en-US', 'UnionPay', 'Supports credit and debit cards', 3, 0, now(), now()),
      (18, 'en-US', 'Cash', 'Offline payment; deprecated as of Jan 2025', 4, 0, now(), now())
;
SELECT setval('sys_dict_entry_i18n_id_seq', (SELECT MAX(id) FROM sys_dict_entry_i18n));

-- ----------------------------
-- 插入 internal_message_categories 站内信分类
-- ----------------------------
INSERT INTO public.internal_message_categories (id, code, name, remark, sort_order, is_enabled, created_at)
VALUES
    -- 订单相关分类（原主分类+子分类平级展示）
    (1, 'order', '订单通知', '包含订单支付、发货、退款等全流程通知', 1, true, NOW()),
    (101, 'order_paid', '支付成功', '订单支付完成时触发的通知', 2, true, NOW()),
    (102, 'order_unpaid', '支付超时', '订单未在规定时间内支付的提醒', 3, true, NOW()),
    (103, 'order_shipped', '已发货', '商家发货后通知用户', 4, true, NOW()),
    (104, 'order_refunded', '已退款', '订单退款流程完成的通知', 5, true, NOW()),

    -- 系统相关分类
    (2, 'system', '系统通知', '系统公告、维护提醒、版本更新等平台级通知', 6, true, NOW()),
    (201, 'system_announcement', '系统公告', '平台规则更新、重要通知等', 7, true, NOW()),
    (202, 'system_maintenance', '维护通知', '系统计划内维护的时间提醒', 8, true, NOW()),
    (203, 'system_upgrade', '版本更新', '客户端或功能升级的提示', 9, true, NOW()),

    -- 活动相关分类
    (3, 'activity', '活动通知', '营销活动报名、开始、结束等提醒', 10, true, NOW()),
    (301, 'activity_signup', '报名成功', '用户报名活动后确认通知', 11, true, NOW()),
    (302, 'activity_start', '活动开始', '活动即将开始的倒计时提醒', 12, true, NOW()),
    (303, 'activity_end', '活动结束', '活动结束及结果公示通知', 13, true, NOW()),

    -- 用户相关分类
    (4, 'user', '用户通知', '账号安全、信息变更、权限调整等个人相关通知', 14, true, NOW()),
    (401, 'user_login_abnormal', '异地登录', '账号在陌生设备登录的安全提醒', 15, true, NOW()),
    (402, 'user_profile_updated', '资料变更', '用户手机号、邮箱等信息修改后通知', 16, true, NOW()),
    (403, 'user_permission_changed', '权限变更', '账号角色或功能权限调整通知', 17, true, NOW())
;
SELECT setval('internal_message_categories_id_seq', (SELECT MAX(id) FROM internal_message_categories));

-- ============================================================
-- OA 业务域 demo 数据
-- 仅用于演示/冒烟。数据分两组，按调用者 tenant_id 隔离，互不可见：
--   · 租户管理员组：tenant_id=1，user/created_by/assignee=2（账号 tenant_admin）
--   · 平台超管组：  tenant_id=0，user/created_by/assignee=1（账号 admin）
-- OA「我的」列表均按 WHERE tenant_id=调用者tid AND (user/created_by/assignee)=调用者uid 过滤，
-- 故每组数据仅对对应账号可见。下方先列租户管理员组，再列平台超管组。
-- ============================================================

-- ----------------------------
-- oa_attendance_setting 考勤设置（每租户一行）
-- ----------------------------
INSERT INTO public.oa_attendance_setting (tenant_id, work_start_time, work_end_time, created_at, updated_at, created_by, updated_by)
VALUES (1, '09:00', '18:00', now(), now(), 2, 2);
SELECT setval('oa_attendance_setting_id_seq', (SELECT COALESCE(MAX(id), 1) FROM oa_attendance_setting));

-- ----------------------------
-- oa_leave_type 请假类型（ANNUAL/SICK/PERSONAL）
-- ----------------------------
INSERT INTO public.oa_leave_type (tenant_id, code, name, remark, created_at, updated_at, created_by, updated_by) VALUES
    (1, 'ANNUAL', '年假', '法定年休假', now(), now(), 2, 2),
    (1, 'SICK', '病假', '医疗期病假', now(), now(), 2, 2),
    (1, 'PERSONAL', '事假', '个人事务假', now(), now(), 2, 2);
SELECT setval('oa_leave_type_id_seq', (SELECT COALESCE(MAX(id), 1) FROM oa_leave_type));

-- ----------------------------
-- oa_holiday 2026 节假日（HOLIDAY 法定假 / WORKDAY 调休上班）
-- ----------------------------
INSERT INTO public.oa_holiday (tenant_id, date, holiday_type, name, created_at, updated_at, created_by, updated_by) VALUES
    (1, '2026-01-01', 'HOLIDAY', '元旦', now(), now(), 2, 2),
    (1, '2026-02-16', 'HOLIDAY', '春节', now(), now(), 2, 2),
    (1, '2026-02-17', 'HOLIDAY', '春节', now(), now(), 2, 2),
    (1, '2026-02-18', 'HOLIDAY', '春节', now(), now(), 2, 2),
    (1, '2026-02-15', 'WORKDAY', '春节调休上班', now(), now(), 2, 2),
    (1, '2026-02-28', 'WORKDAY', '春节调休上班', now(), now(), 2, 2),
    (1, '2026-04-04', 'HOLIDAY', '清明节', now(), now(), 2, 2),
    (1, '2026-05-01', 'HOLIDAY', '劳动节', now(), now(), 2, 2),
    (1, '2026-10-01', 'HOLIDAY', '国庆节', now(), now(), 2, 2),
    (1, '2026-10-02', 'HOLIDAY', '国庆节', now(), now(), 2, 2);
SELECT setval('oa_holiday_id_seq', (SELECT COALESCE(MAX(id), 1) FROM oa_holiday));

-- ----------------------------
-- oa_workflow_definition 工作流定义（六域各一条，version=1，ENABLED）
-- node_config 为图格式（version:2），节点 id（node_0/node_1 等）与下方 task/log 的 node_id 对齐；
-- 审批引擎按图节点 id 定位任务所在节点，id 不一致会报 instance state corrupt。
-- 图形态：LEAVE/OUTING/SEAL 单级审批；EXPENSE 按金额条件分流（>1000 加签一级）；
-- BUSINESS_TRIP 两级串行；OVERTIME 并行会签（FORK/JOIN）。审批人统一 LEADER（按申请人主组织单元负责人解析）。
-- ----------------------------
INSERT INTO public.oa_workflow_definition (tenant_id, code, version, node_config, form_schema, definition_status, remark, created_at, updated_at, created_by, updated_by) VALUES
    (1, 'LEAVE', 1, '{"version":2,"nodes":[{"id":"start","type":"START"},{"id":"node_0","type":"TASK","approvers":[{"type":"LEADER"}],"strategy":"ALL"},{"id":"end","type":"END"}],"edges":[{"from":"start","to":"node_0"},{"from":"node_0","to":"end"}]}', NULL, 'ENABLED', '请假流程（单级会签）', now(), now(), 2, 2),
    (1, 'EXPENSE', 1, '{"version":2,"nodes":[{"id":"start","type":"START"},{"id":"node_0","type":"TASK","approvers":[{"type":"LEADER"}],"strategy":"ALL"},{"id":"gw_0","type":"EXCLUSIVE_GATEWAY"},{"id":"node_1","type":"TASK","approvers":[{"type":"LEADER"}],"strategy":"ANY"},{"id":"end","type":"END"}],"edges":[{"from":"start","to":"node_0"},{"from":"node_0","to":"gw_0"},{"from":"gw_0","to":"node_1","condition":"totalAmount > 1000"},{"from":"gw_0","to":"end","condition":"default"},{"from":"node_1","to":"end"}]}', NULL, 'ENABLED', '报销流程（>1000 加签一级或签）', now(), now(), 2, 2),
    (1, 'BUSINESS_TRIP', 1, '{"version":2,"nodes":[{"id":"start","type":"START"},{"id":"node_0","type":"TASK","approvers":[{"type":"LEADER"}],"strategy":"ALL"},{"id":"node_1","type":"TASK","approvers":[{"type":"LEADER"}],"strategy":"ANY"},{"id":"end","type":"END"}],"edges":[{"from":"start","to":"node_0"},{"from":"node_0","to":"node_1"},{"from":"node_1","to":"end"}]}', NULL, 'ENABLED', '出差流程（两级串行）', now(), now(), 2, 2),
    (1, 'OUTING', 1, '{"version":2,"nodes":[{"id":"start","type":"START"},{"id":"node_0","type":"TASK","approvers":[{"type":"LEADER"}],"strategy":"ALL"},{"id":"end","type":"END"}],"edges":[{"from":"start","to":"node_0"},{"from":"node_0","to":"end"}]}', NULL, 'ENABLED', '外出流程（单级会签）', now(), now(), 2, 2),
    (1, 'OVERTIME', 1, '{"version":2,"nodes":[{"id":"start","type":"START"},{"id":"fork_0","type":"PARALLEL_GATEWAY_FORK"},{"id":"node_0","type":"TASK","approvers":[{"type":"LEADER"}],"strategy":"ALL"},{"id":"node_1","type":"TASK","approvers":[{"type":"LEADER"}],"strategy":"ALL"},{"id":"join_0","type":"PARALLEL_GATEWAY_JOIN"},{"id":"end","type":"END"}],"edges":[{"from":"start","to":"fork_0"},{"from":"fork_0","to":"node_0"},{"from":"fork_0","to":"node_1"},{"from":"node_0","to":"join_0"},{"from":"node_1","to":"join_0"},{"from":"join_0","to":"end"}]}', NULL, 'ENABLED', '加班流程（并行会签）', now(), now(), 2, 2),
    (1, 'SEAL_APPLICATION', 1, '{"version":2,"nodes":[{"id":"start","type":"START"},{"id":"node_0","type":"TASK","approvers":[{"type":"LEADER"}],"strategy":"ALL"},{"id":"end","type":"END"}],"edges":[{"from":"start","to":"node_0"},{"from":"node_0","to":"end"}]}', NULL, 'ENABLED', '用印流程（单级会签）', now(), now(), 2, 2);
SELECT setval('oa_workflow_definition_id_seq', (SELECT COALESCE(MAX(id), 1) FROM oa_workflow_definition));

-- ----------------------------
-- oa_workflow_instance 工作流实例（引用上方定义；状态混合）
-- 实例2（EXPENSE）form_data 带 amount=5000：按定义走「>1000 加签」分支，与 log 在 node_1 的 APPROVE 记录自洽
-- ----------------------------
INSERT INTO public.oa_workflow_instance (tenant_id, definition_id, instance_status, form_data, business_type, business_id, created_at, updated_at, created_by, updated_by) VALUES
    (1, 1, 'PENDING', '{}', 'LEAVE', 101, now(), now(), 2, 2),
    (1, 2, 'APPROVED', '{"amount": 5000}', 'EXPENSE', 201, now(), now(), 2, 2),
    (1, 3, 'REJECTED', '{}', 'BUSINESS_TRIP', 301, now(), now(), 2, 2),
    (1, 4, 'PENDING', '{}', 'OUTING', 401, now(), now(), 2, 2);
SELECT setval('oa_workflow_instance_id_seq', (SELECT COALESCE(MAX(id), 1) FROM oa_workflow_instance));

-- ----------------------------
-- oa_workflow_task 审批任务（引用上方实例；部分指派 user=2 填充待办）
-- 实例2/3 为两级流程：node_0 通过后再经 node_1（与 log 呼应）；实例4 assignee 置空演示「无待办人」挂起态
-- ----------------------------
INSERT INTO public.oa_workflow_task (tenant_id, instance_id, node_id, assignee_user_id, task_status, created_at, updated_at, created_by, updated_by) VALUES
    (1, 1, 'node_0', 2, 'PENDING', now(), now(), 2, 2),
    (1, 2, 'node_0', 2, 'APPROVED', now(), now(), 2, 2),
    (1, 2, 'node_1', 2, 'APPROVED', now(), now(), 2, 2),
    (1, 3, 'node_0', 2, 'APPROVED', now(), now(), 2, 2),
    (1, 3, 'node_1', 2, 'REJECTED', now(), now(), 2, 2),
    (1, 4, 'node_0', NULL, 'PENDING', now(), now(), 2, 2);
SELECT setval('oa_workflow_task_id_seq', (SELECT COALESCE(MAX(id), 1) FROM oa_workflow_task));

-- ----------------------------
-- oa_workflow_log 审批日志（引用上方实例）
-- ----------------------------
INSERT INTO public.oa_workflow_log (tenant_id, instance_id, node_id, log_action, comment, created_at, updated_at, created_by, updated_by) VALUES
    (1, 1, 'node_0', 'SUBMIT', '申请人提交请假申请', now(), now(), 2, 2),
    (1, 2, 'node_0', 'SUBMIT', '申请人提交报销申请', now(), now(), 2, 2),
    (1, 2, 'node_1', 'APPROVE', '主管同意', now(), now(), 2, 2),
    (1, 3, 'node_0', 'SUBMIT', '申请人提交出差申请', now(), now(), 2, 2),
    (1, 3, 'node_1', 'REJECT', '主管驳回：行程不合理', now(), now(), 2, 2);
SELECT setval('oa_workflow_log_id_seq', (SELECT COALESCE(MAX(id), 1) FROM oa_workflow_log));

-- ----------------------------
-- oa_attendance_record 考勤记录（user=2，近期工作日，状态混合；含当日仅打卡上班的进行态）
-- work_date / 打卡时间均显式带 +08 时区：服务端按本地时区（Asia/Shanghai）零点做等值过滤，
-- 且 psql 会话时区多为 UTC，不带偏移会把日期存成 UTC 零点，导致按日查询查不到。
-- ----------------------------
INSERT INTO public.oa_attendance_record (tenant_id, user_id, work_date, check_in_at, check_in_latitude, check_in_longitude, check_in_wifi_bssid, check_out_at, check_out_latitude, check_out_longitude, check_out_wifi_bssid, day_result, created_at, updated_at, created_by, updated_by) VALUES
    (1, 2, '2026-10-26 00:00:00+08', '2026-10-26 08:55:00+08', 39.9042, 116.4074, 'AA:BB:CC:DD:00:01', '2026-10-26 18:02:00+08', 39.9042, 116.4074, 'AA:BB:CC:DD:00:01', 'NORMAL', now(), now(), 2, 2),
    (1, 2, '2026-10-27 00:00:00+08', '2026-10-27 10:12:00+08', 39.9042, 116.4074, 'AA:BB:CC:DD:00:01', '2026-10-27 18:05:00+08', 39.9042, 116.4074, 'AA:BB:CC:DD:00:01', 'LATE', now(), now(), 2, 2),
    (1, 2, '2026-10-28 00:00:00+08', NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, 'ABSENT', now(), now(), 2, 2),
    (1, 2, '2026-10-29 00:00:00+08', NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, 'ON_LEAVE', now(), now(), 2, 2),
    (1, 2, '2026-10-30 00:00:00+08', '2026-10-30 08:58:00+08', 39.9042, 116.4074, 'AA:BB:CC:DD:00:01', '2026-10-30 18:00:00+08', 39.9042, 116.4074, 'AA:BB:CC:DD:00:01', 'NORMAL', now(), now(), 2, 2),
    (1, 2, '2026-11-02 00:00:00+08', '2026-11-02 08:52:00+08', 39.9042, 116.4074, 'AA:BB:CC:DD:00:01', '2026-11-02 18:03:00+08', 39.9042, 116.4074, 'AA:BB:CC:DD:00:01', 'NORMAL', now(), now(), 2, 2),
    (1, 2, '2026-11-03 00:00:00+08', '2026-11-03 08:57:00+08', 39.9042, 116.4074, 'AA:BB:CC:DD:00:01', NULL, NULL, NULL, NULL, 'NORMAL', now(), now(), 2, 2);
SELECT setval('oa_attendance_record_id_seq', (SELECT COALESCE(MAX(id), 1) FROM oa_attendance_record));

-- ----------------------------
-- oa_leave_balance 请假额度（user=2，每类型一行，year=2026）
-- ----------------------------
INSERT INTO public.oa_leave_balance (tenant_id, user_id, leave_type_id, year, total_days, used_days, created_at, updated_at, created_by, updated_by) VALUES
    (1, 2, 1, 2026, 5, 1, now(), now(), 2, 2),
    (1, 2, 2, 2026, 10, 0, now(), now(), 2, 2),
    (1, 2, 3, 2026, 0, 0, now(), now(), 2, 2);
SELECT setval('oa_leave_balance_id_seq', (SELECT COALESCE(MAX(id), 1) FROM oa_leave_balance));

-- ----------------------------
-- oa_leave_application 请假申请（引用 leave_type；状态混合；部分挂实例）
-- ----------------------------
INSERT INTO public.oa_leave_application (tenant_id, leave_type_id, start_date, end_date, days, reason, start_half, end_half, leave_status, instance_id, created_at, updated_at, created_by, updated_by) VALUES
    (1, 1, '2026-08-20', '2026-08-20', 1, '家中有事', 0, 1, 'PENDING', 1, now(), now(), 2, 2),
    (1, 2, '2026-09-01', '2026-09-02', 2, '感冒发烧', 0, 1, 'REJECTED', NULL, now(), now(), 2, 2),
    (1, 3, '2026-10-05', '2026-10-05', 1, '办理证件', 0, 1, 'APPROVED', NULL, now(), now(), 2, 2),
    (1, 1, '2026-11-01', '2026-11-01', 1, '事假一天', 0, 1, 'WITHDRAWN', NULL, now(), now(), 2, 2);
SELECT setval('oa_leave_application_id_seq', (SELECT COALESCE(MAX(id), 1) FROM oa_leave_application));

-- ----------------------------
-- oa_expense_application 报销申请（状态混合；部分挂实例）
-- ----------------------------
INSERT INTO public.oa_expense_application (tenant_id, title, total_amount, expense_status, instance_id, created_at, updated_at, created_by, updated_by) VALUES
    (1, '差旅费报销-北京', 1500, 'APPROVED', 2, now(), now(), 2, 2),
    (1, '办公用品采购', 320, 'PENDING', NULL, now(), now(), 2, 2),
    (1, '会议费报销', 800, 'REJECTED', NULL, now(), now(), 2, 2);
SELECT setval('oa_expense_application_id_seq', (SELECT COALESCE(MAX(id), 1) FROM oa_expense_application));

-- ----------------------------
-- oa_expense_item 报销明细（引用上方报销单；每单两条）
-- ----------------------------
INSERT INTO public.oa_expense_item (tenant_id, expense_application_id, category, amount, expense_date, description, invoice_file_id, created_at, updated_at, created_by, updated_by) VALUES
    (1, 1, '交通', 800, '2026-08-15', '北京高铁往返', NULL, now(), now(), 2, 2),
    (1, 1, '住宿', 700, '2026-08-15', '北京酒店一晚', NULL, now(), now(), 2, 2),
    (1, 2, '办公用品', 320, '2026-08-16', '打印纸和墨盒', NULL, now(), now(), 2, 2),
    (1, 3, '会议', 500, '2026-08-10', '场地租赁费', NULL, now(), now(), 2, 2),
    (1, 3, '餐饮', 300, '2026-08-10', '会议工作餐', NULL, now(), now(), 2, 2);
SELECT setval('oa_expense_item_id_seq', (SELECT COALESCE(MAX(id), 1) FROM oa_expense_item));

-- ----------------------------
-- oa_business_trip_application 出差申请（状态混合）
-- ----------------------------
INSERT INTO public.oa_business_trip_application (tenant_id, title, destination, start_date, end_date, itinerary, trip_status, instance_id, created_at, updated_at, created_by, updated_by) VALUES
    (1, '北京客户拜访', '北京市朝阳区', '2026-09-10', '2026-09-11', '拜访客户A洽谈合作', 'REJECTED', 3, now(), now(), 2, 2),
    (1, '上海技术交流', '上海市浦东新区', '2026-10-01', '2026-10-02', '参加技术峰会', 'PENDING', NULL, now(), now(), 2, 2),
    (1, '广州分公司支持', '广州市天河区', '2026-11-05', '2026-11-06', '协助分公司系统上线', 'APPROVED', NULL, now(), now(), 2, 2);
SELECT setval('oa_business_trip_application_id_seq', (SELECT COALESCE(MAX(id), 1) FROM oa_business_trip_application));

-- ----------------------------
-- oa_outing_application 外出申请（状态混合）
-- ----------------------------
INSERT INTO public.oa_outing_application (tenant_id, reason, destination, start_time, end_time, outing_status, instance_id, created_at, updated_at, created_by, updated_by) VALUES
    (1, '拜访客户', '北京市海淀区中关村', '2026-08-22 09:00:00', '2026-08-22 12:00:00', 'PENDING', 4, now(), now(), 2, 2),
    (1, '参加会议', '上海市徐汇区某会议中心', '2026-09-05 13:00:00', '2026-09-05 18:00:00', 'REJECTED', NULL, now(), now(), 2, 2),
    (1, '现场技术支持', '深圳市南山区科技园', '2026-10-10 09:00:00', '2026-10-10 17:00:00', 'APPROVED', NULL, now(), now(), 2, 2);
SELECT setval('oa_outing_application_id_seq', (SELECT COALESCE(MAX(id), 1) FROM oa_outing_application));

-- ----------------------------
-- oa_overtime_application 加班申请（状态混合；compensation_type 混合）
-- ----------------------------
INSERT INTO public.oa_overtime_application (tenant_id, reason, start_time, end_time, compensation_type, overtime_status, instance_id, created_at, updated_at, created_by, updated_by) VALUES
    (1, '版本发布前紧急修复', '2026-08-22 18:30:00', '2026-08-22 22:00:00', 'COMP_LEAVE', 'PENDING', NULL, now(), now(), 2, 2),
    (1, '系统迁移', '2026-09-01 18:00:00', '2026-09-01 23:00:00', 'OVERTIME_PAY', 'APPROVED', NULL, now(), now(), 2, 2),
    (1, '客户故障处理', '2026-10-01 18:00:00', '2026-10-01 20:00:00', 'COMP_LEAVE', 'REJECTED', NULL, now(), now(), 2, 2);
SELECT setval('oa_overtime_application_id_seq', (SELECT COALESCE(MAX(id), 1) FROM oa_overtime_application));

-- ----------------------------
-- oa_seal_application 用印申请（状态混合；seal_type 混合）
-- ----------------------------
INSERT INTO public.oa_seal_application (tenant_id, purpose, seal_type, file_count, recipient, seal_status, instance_id, created_at, updated_at, created_by, updated_by) VALUES
    (1, '合同用印', 'CONTRACT_SEAL', 2, '法务部李经理', 'PENDING', NULL, now(), now(), 2, 2),
    (1, '公文用印', 'OFFICIAL_SEAL', 1, '行政部王主管', 'REJECTED', NULL, now(), now(), 2, 2),
    (1, '财务报表用印', 'FINANCE_SEAL', 1, '财务部张总监', 'APPROVED', NULL, now(), now(), 2, 2);
SELECT setval('oa_seal_application_id_seq', (SELECT COALESCE(MAX(id), 1) FROM oa_seal_application));

-- ############################################################
-- # 平台超管测试组（tenant_id=0、user/created_by/assignee=1） #
-- # 仅 admin 账号登录后可见，供 Flutter app 端测试。           #
-- # 结构与上方租户管理员组对称，仅 tenant_id 与身份字段不同。   #
-- ############################################################

-- ----------------------------
-- oa_attendance_setting 考勤设置（超管组，每租户一行）
-- ----------------------------
INSERT INTO public.oa_attendance_setting (tenant_id, work_start_time, work_end_time, created_at, updated_at, created_by, updated_by)
VALUES (0, '09:00', '18:00', now(), now(), 1, 1);
SELECT setval('oa_attendance_setting_id_seq', (SELECT COALESCE(MAX(id), 1) FROM oa_attendance_setting));

-- ----------------------------
-- oa_leave_type 请假类型（超管组，ANNUAL/SICK/PERSONAL）
-- ----------------------------
INSERT INTO public.oa_leave_type (tenant_id, code, name, remark, created_at, updated_at, created_by, updated_by) VALUES
    (0, 'ANNUAL', '年假', '法定年休假', now(), now(), 1, 1),
    (0, 'SICK', '病假', '医疗期病假', now(), now(), 1, 1),
    (0, 'PERSONAL', '事假', '个人事务假', now(), now(), 1, 1);
SELECT setval('oa_leave_type_id_seq', (SELECT COALESCE(MAX(id), 1) FROM oa_leave_type));

-- ----------------------------
-- oa_holiday 2026 节假日（超管组）
-- ----------------------------
INSERT INTO public.oa_holiday (tenant_id, date, holiday_type, name, created_at, updated_at, created_by, updated_by) VALUES
    (0, '2026-01-01', 'HOLIDAY', '元旦', now(), now(), 1, 1),
    (0, '2026-02-16', 'HOLIDAY', '春节', now(), now(), 1, 1),
    (0, '2026-02-17', 'HOLIDAY', '春节', now(), now(), 1, 1),
    (0, '2026-02-18', 'HOLIDAY', '春节', now(), now(), 1, 1),
    (0, '2026-02-15', 'WORKDAY', '春节调休上班', now(), now(), 1, 1),
    (0, '2026-02-28', 'WORKDAY', '春节调休上班', now(), now(), 1, 1),
    (0, '2026-04-04', 'HOLIDAY', '清明节', now(), now(), 1, 1),
    (0, '2026-05-01', 'HOLIDAY', '劳动节', now(), now(), 1, 1),
    (0, '2026-10-01', 'HOLIDAY', '国庆节', now(), now(), 1, 1),
    (0, '2026-10-02', 'HOLIDAY', '国庆节', now(), now(), 1, 1);
SELECT setval('oa_holiday_id_seq', (SELECT COALESCE(MAX(id), 1) FROM oa_holiday));

-- ----------------------------
-- oa_workflow_definition 工作流定义（超管组，六域各一条，ENABLED）
-- 图形态与租户组同构（版本均 version:2）
-- ----------------------------
INSERT INTO public.oa_workflow_definition (tenant_id, code, version, node_config, form_schema, definition_status, remark, created_at, updated_at, created_by, updated_by) VALUES
    (0, 'LEAVE', 1, '{"version":2,"nodes":[{"id":"start","type":"START"},{"id":"node_0","type":"TASK","approvers":[{"type":"LEADER"}],"strategy":"ALL"},{"id":"end","type":"END"}],"edges":[{"from":"start","to":"node_0"},{"from":"node_0","to":"end"}]}', NULL, 'ENABLED', '请假流程（单级会签）', now(), now(), 1, 1),
    (0, 'EXPENSE', 1, '{"version":2,"nodes":[{"id":"start","type":"START"},{"id":"node_0","type":"TASK","approvers":[{"type":"LEADER"}],"strategy":"ALL"},{"id":"gw_0","type":"EXCLUSIVE_GATEWAY"},{"id":"node_1","type":"TASK","approvers":[{"type":"LEADER"}],"strategy":"ANY"},{"id":"end","type":"END"}],"edges":[{"from":"start","to":"node_0"},{"from":"node_0","to":"gw_0"},{"from":"gw_0","to":"node_1","condition":"totalAmount > 1000"},{"from":"gw_0","to":"end","condition":"default"},{"from":"node_1","to":"end"}]}', NULL, 'ENABLED', '报销流程（>1000 加签一级或签）', now(), now(), 1, 1),
    (0, 'BUSINESS_TRIP', 1, '{"version":2,"nodes":[{"id":"start","type":"START"},{"id":"node_0","type":"TASK","approvers":[{"type":"LEADER"}],"strategy":"ALL"},{"id":"node_1","type":"TASK","approvers":[{"type":"LEADER"}],"strategy":"ANY"},{"id":"end","type":"END"}],"edges":[{"from":"start","to":"node_0"},{"from":"node_0","to":"node_1"},{"from":"node_1","to":"end"}]}', NULL, 'ENABLED', '出差流程（两级串行）', now(), now(), 1, 1),
    (0, 'OUTING', 1, '{"version":2,"nodes":[{"id":"start","type":"START"},{"id":"node_0","type":"TASK","approvers":[{"type":"LEADER"}],"strategy":"ALL"},{"id":"end","type":"END"}],"edges":[{"from":"start","to":"node_0"},{"from":"node_0","to":"end"}]}', NULL, 'ENABLED', '外出流程（单级会签）', now(), now(), 1, 1),
    (0, 'OVERTIME', 1, '{"version":2,"nodes":[{"id":"start","type":"START"},{"id":"fork_0","type":"PARALLEL_GATEWAY_FORK"},{"id":"node_0","type":"TASK","approvers":[{"type":"LEADER"}],"strategy":"ALL"},{"id":"node_1","type":"TASK","approvers":[{"type":"LEADER"}],"strategy":"ALL"},{"id":"join_0","type":"PARALLEL_GATEWAY_JOIN"},{"id":"end","type":"END"}],"edges":[{"from":"start","to":"fork_0"},{"from":"fork_0","to":"node_0"},{"from":"fork_0","to":"node_1"},{"from":"node_0","to":"join_0"},{"from":"node_1","to":"join_0"},{"from":"join_0","to":"end"}]}', NULL, 'ENABLED', '加班流程（并行会签）', now(), now(), 1, 1),
    (0, 'SEAL_APPLICATION', 1, '{"version":2,"nodes":[{"id":"start","type":"START"},{"id":"node_0","type":"TASK","approvers":[{"type":"LEADER"}],"strategy":"ALL"},{"id":"end","type":"END"}],"edges":[{"from":"start","to":"node_0"},{"from":"node_0","to":"end"}]}', NULL, 'ENABLED', '用印流程（单级会签）', now(), now(), 1, 1);
SELECT setval('oa_workflow_definition_id_seq', (SELECT COALESCE(MAX(id), 1) FROM oa_workflow_definition));

-- ----------------------------
-- oa_workflow_instance 工作流实例（超管组，引用上方超管组定义；状态混合）
-- ----------------------------
INSERT INTO public.oa_workflow_instance (tenant_id, definition_id, instance_status, form_data, business_type, business_id, created_at, updated_at, created_by, updated_by) VALUES
    (0, 7, 'PENDING', '{}', 'LEAVE', 5, now(), now(), 1, 1),
    (0, 8, 'APPROVED', '{"amount": 5000}', 'EXPENSE', 4, now(), now(), 1, 1),
    (0, 9, 'REJECTED', '{}', 'BUSINESS_TRIP', 4, now(), now(), 1, 1),
    (0, 10, 'PENDING', '{}', 'OUTING', 4, now(), now(), 1, 1),
    (0, 11, 'PENDING', '{}', 'OVERTIME', 4, now(), now(), 1, 1),
    (0, 12, 'PENDING', '{"purpose": "合同用印"}', 'SEAL_APPLICATION', 4, now(), now(), 1, 1);
SELECT setval('oa_workflow_instance_id_seq', (SELECT COALESCE(MAX(id), 1) FROM oa_workflow_instance));

-- ----------------------------
-- oa_workflow_task 审批任务（超管组，引用上方实例；部分指派 user=1 填充待办）
-- ----------------------------
INSERT INTO public.oa_workflow_task (tenant_id, instance_id, node_id, assignee_user_id, task_status, created_at, updated_at, created_by, updated_by) VALUES
    (0, 5, 'node_0', 1, 'PENDING', now(), now(), 1, 1),
    (0, 6, 'node_0', 1, 'APPROVED', now(), now(), 1, 1),
    (0, 6, 'node_1', 1, 'APPROVED', now(), now(), 1, 1),
    (0, 7, 'node_0', 1, 'APPROVED', now(), now(), 1, 1),
    (0, 7, 'node_1', 1, 'REJECTED', now(), now(), 1, 1),
    (0, 8, 'node_0', NULL, 'PENDING', now(), now(), 1, 1),
    (0, 9, 'node_0', 1, 'PENDING', now(), now(), 1, 1),
    (0, 10, 'node_0', 1, 'PENDING', now(), now(), 1, 1);
SELECT setval('oa_workflow_task_id_seq', (SELECT COALESCE(MAX(id), 1) FROM oa_workflow_task));

-- ----------------------------
-- oa_workflow_log 审批日志（超管组，引用上方实例）
-- ----------------------------
INSERT INTO public.oa_workflow_log (tenant_id, instance_id, node_id, log_action, comment, created_at, updated_at, created_by, updated_by) VALUES
    (0, 5, 'node_0', 'SUBMIT', '申请人提交请假申请', now(), now(), 1, 1),
    (0, 6, 'node_0', 'SUBMIT', '申请人提交报销申请', now(), now(), 1, 1),
    (0, 6, 'node_1', 'APPROVE', '主管同意', now(), now(), 1, 1),
    (0, 7, 'node_0', 'SUBMIT', '申请人提交出差申请', now(), now(), 1, 1),
    (0, 7, 'node_1', 'REJECT', '主管驳回：行程不合理', now(), now(), 1, 1),
    (0, 9, 'node_0', 'SUBMIT', '申请人提交加班申请', now(), now(), 1, 1),
    (0, 10, 'node_0', 'SUBMIT', '申请人提交用印申请', now(), now(), 1, 1);
SELECT setval('oa_workflow_log_id_seq', (SELECT COALESCE(MAX(id), 1) FROM oa_workflow_log));

-- ----------------------------
-- oa_workflow_delegation 审批委托（租户管理员外出期间审批委托给张三）
-- 引擎在解析审批人时查本表自动替换：node_config 中解析到 user2 的审批任务会派给 user3。
-- 超管组（tid=0）仅有 user=1 一个账号，无法自委托，故无数据。
-- ----------------------------
INSERT INTO public.oa_workflow_delegation (tenant_id, delegator_user_id, delegate_user_id, created_at, updated_at, created_by, updated_by) VALUES
    (1, 2, 3, now(), now(), 2, 2);
SELECT setval('oa_workflow_delegation_id_seq', (SELECT COALESCE(MAX(id), 1) FROM oa_workflow_delegation));

-- ----------------------------
-- oa_workflow_token 保持空表：
-- 令牌是 go-wind-flow 引擎的执行游标（运行时状态），由引擎在推进实例时自动
-- 写入。demo 实例为静态展示数据（不经过引擎推进），人工造令牌会留下与图结构
-- 不一致的脏状态，故不插入。「我的申请」列表的挂起推断查询空表时返回空集，
-- 兼容正常。（并行分支由引擎令牌等待语义承担，旧的 join 计数表与父子挂起
-- 链接表已随引擎替换移除。）
-- ----------------------------

-- ----------------------------
-- oa_attendance_record 考勤记录（超管组，user=1，近期工作日，状态混合；含当日仅打卡上班的进行态）
-- 时区说明同上方租户组。
-- ----------------------------
INSERT INTO public.oa_attendance_record (tenant_id, user_id, work_date, check_in_at, check_in_latitude, check_in_longitude, check_in_wifi_bssid, check_out_at, check_out_latitude, check_out_longitude, check_out_wifi_bssid, day_result, created_at, updated_at, created_by, updated_by) VALUES
    (0, 1, '2026-10-26 00:00:00+08', '2026-10-26 08:55:00+08', 39.9042, 116.4074, 'AA:BB:CC:DD:00:01', '2026-10-26 18:02:00+08', 39.9042, 116.4074, 'AA:BB:CC:DD:00:01', 'NORMAL', now(), now(), 1, 1),
    (0, 1, '2026-10-27 00:00:00+08', '2026-10-27 10:12:00+08', 39.9042, 116.4074, 'AA:BB:CC:DD:00:01', '2026-10-27 18:05:00+08', 39.9042, 116.4074, 'AA:BB:CC:DD:00:01', 'LATE', now(), now(), 1, 1),
    (0, 1, '2026-10-28 00:00:00+08', NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, 'ABSENT', now(), now(), 1, 1),
    (0, 1, '2026-10-29 00:00:00+08', NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, 'ON_LEAVE', now(), now(), 1, 1),
    (0, 1, '2026-10-30 00:00:00+08', '2026-10-30 08:58:00+08', 39.9042, 116.4074, 'AA:BB:CC:DD:00:01', '2026-10-30 18:00:00+08', 39.9042, 116.4074, 'AA:BB:CC:DD:00:01', 'NORMAL', now(), now(), 1, 1),
    (0, 1, '2026-11-02 00:00:00+08', '2026-11-02 08:52:00+08', 39.9042, 116.4074, 'AA:BB:CC:DD:00:01', '2026-11-02 18:03:00+08', 39.9042, 116.4074, 'AA:BB:CC:DD:00:01', 'NORMAL', now(), now(), 1, 1),
    (0, 1, '2026-11-03 00:00:00+08', '2026-11-03 08:57:00+08', 39.9042, 116.4074, 'AA:BB:CC:DD:00:01', NULL, NULL, NULL, NULL, 'NORMAL', now(), now(), 1, 1);
SELECT setval('oa_attendance_record_id_seq', (SELECT COALESCE(MAX(id), 1) FROM oa_attendance_record));

-- ----------------------------
-- oa_leave_balance 请假额度（超管组，user=1，每类型一行，year=2026）
-- ----------------------------
INSERT INTO public.oa_leave_balance (tenant_id, user_id, leave_type_id, year, total_days, used_days, created_at, updated_at, created_by, updated_by) VALUES
    (0, 1, 4, 2026, 5, 1, now(), now(), 1, 1),
    (0, 1, 5, 2026, 10, 0, now(), now(), 1, 1),
    (0, 1, 6, 2026, 0, 0, now(), now(), 1, 1);
SELECT setval('oa_leave_balance_id_seq', (SELECT COALESCE(MAX(id), 1) FROM oa_leave_balance));

-- ----------------------------
-- oa_leave_application 请假申请（超管组，引用 leave_type；状态混合；部分挂实例）
-- ----------------------------
INSERT INTO public.oa_leave_application (tenant_id, leave_type_id, start_date, end_date, days, reason, start_half, end_half, leave_status, instance_id, created_at, updated_at, created_by, updated_by) VALUES
    (0, 4, '2026-08-20', '2026-08-20', 1, '家中有事', 0, 1, 'PENDING', 5, now(), now(), 1, 1),
    (0, 5, '2026-09-01', '2026-09-02', 2, '感冒发烧', 0, 1, 'REJECTED', NULL, now(), now(), 1, 1),
    (0, 6, '2026-10-05', '2026-10-05', 1, '办理证件', 0, 1, 'APPROVED', NULL, now(), now(), 1, 1),
    (0, 4, '2026-11-01', '2026-11-01', 1, '事假一天', 0, 1, 'WITHDRAWN', NULL, now(), now(), 1, 1);
SELECT setval('oa_leave_application_id_seq', (SELECT COALESCE(MAX(id), 1) FROM oa_leave_application));

-- ----------------------------
-- oa_expense_application 报销申请（超管组，状态混合；部分挂实例）
-- ----------------------------
INSERT INTO public.oa_expense_application (tenant_id, title, total_amount, expense_status, instance_id, created_at, updated_at, created_by, updated_by) VALUES
    (0, '差旅费报销-北京', 1500, 'APPROVED', 6, now(), now(), 1, 1),
    (0, '办公用品采购', 320, 'PENDING', NULL, now(), now(), 1, 1),
    (0, '会议费报销', 800, 'REJECTED', NULL, now(), now(), 1, 1);
SELECT setval('oa_expense_application_id_seq', (SELECT COALESCE(MAX(id), 1) FROM oa_expense_application));

-- ----------------------------
-- oa_expense_item 报销明细（超管组，引用上方报销单；每单两条）
-- ----------------------------
INSERT INTO public.oa_expense_item (tenant_id, expense_application_id, category, amount, expense_date, description, invoice_file_id, created_at, updated_at, created_by, updated_by) VALUES
    (0, 4, '住宿', 700, '2026-08-15', '北京酒店一晚', NULL, now(), now(), 1, 1),
    (0, 4, '餐饮', 300, '2026-08-15', '会议工作餐', NULL, now(), now(), 1, 1),
    (0, 5, '办公用品', 320, '2026-08-16', '打印纸和墨盒', NULL, now(), now(), 1, 1),
    (0, 5, '住宿', 700, '2026-08-16', '住宿费', NULL, now(), now(), 1, 1),
    (0, 6, '会议', 500, '2026-08-10', '场地租赁费', NULL, now(), now(), 1, 1),
    (0, 6, '餐饮', 300, '2026-08-10', '会议工作餐', NULL, now(), now(), 1, 1);
SELECT setval('oa_expense_item_id_seq', (SELECT COALESCE(MAX(id), 1) FROM oa_expense_item));

-- ----------------------------
-- oa_business_trip_application 出差申请（超管组，状态混合）
-- ----------------------------
INSERT INTO public.oa_business_trip_application (tenant_id, title, destination, start_date, end_date, itinerary, trip_status, instance_id, created_at, updated_at, created_by, updated_by) VALUES
    (0, '北京客户拜访', '北京市朝阳区', '2026-09-10', '2026-09-11', '拜访客户A洽谈合作', 'REJECTED', 7, now(), now(), 1, 1),
    (0, '上海技术交流', '上海市浦东新区', '2026-10-01', '2026-10-02', '参加技术峰会', 'PENDING', NULL, now(), now(), 1, 1),
    (0, '广州分公司支持', '广州市天河区', '2026-11-05', '2026-11-06', '协助分公司系统上线', 'APPROVED', NULL, now(), now(), 1, 1);
SELECT setval('oa_business_trip_application_id_seq', (SELECT COALESCE(MAX(id), 1) FROM oa_business_trip_application));

-- ----------------------------
-- oa_outing_application 外出申请（超管组，状态混合）
-- ----------------------------
INSERT INTO public.oa_outing_application (tenant_id, reason, destination, start_time, end_time, outing_status, instance_id, created_at, updated_at, created_by, updated_by) VALUES
    (0, '拜访客户', '北京市海淀区中关村', '2026-08-22 09:00:00', '2026-08-22 12:00:00', 'PENDING', 8, now(), now(), 1, 1),
    (0, '参加会议', '上海市徐汇区某会议中心', '2026-09-05 13:00:00', '2026-09-05 18:00:00', 'REJECTED', NULL, now(), now(), 1, 1),
    (0, '现场技术支持', '深圳市南山区科技园', '2026-10-10 09:00:00', '2026-10-10 17:00:00', 'APPROVED', NULL, now(), now(), 1, 1);
SELECT setval('oa_outing_application_id_seq', (SELECT COALESCE(MAX(id), 1) FROM oa_outing_application));

-- ----------------------------
-- oa_overtime_application 加班申请（超管组，状态混合；compensation_type 混合）
-- ----------------------------
INSERT INTO public.oa_overtime_application (tenant_id, reason, start_time, end_time, compensation_type, overtime_status, instance_id, created_at, updated_at, created_by, updated_by) VALUES
    (0, '版本发布前紧急修复', '2026-08-22 18:30:00', '2026-08-22 22:00:00', 'COMP_LEAVE', 'PENDING', 9, now(), now(), 1, 1),
    (0, '系统迁移', '2026-09-01 18:00:00', '2026-09-01 23:00:00', 'OVERTIME_PAY', 'APPROVED', NULL, now(), now(), 1, 1),
    (0, '客户故障处理', '2026-10-01 18:00:00', '2026-10-01 20:00:00', 'COMP_LEAVE', 'REJECTED', NULL, now(), now(), 1, 1);
SELECT setval('oa_overtime_application_id_seq', (SELECT COALESCE(MAX(id), 1) FROM oa_overtime_application));

-- ----------------------------
-- oa_seal_application 用印申请（超管组，状态混合；seal_type 混合）
-- ----------------------------
INSERT INTO public.oa_seal_application (tenant_id, purpose, seal_type, file_count, recipient, seal_status, instance_id, created_at, updated_at, created_by, updated_by) VALUES
    (0, '合同用印', 'CONTRACT_SEAL', 2, '法务部李经理', 'PENDING', 10, now(), now(), 1, 1),
    (0, '公文用印', 'OFFICIAL_SEAL', 1, '行政部王主管', 'REJECTED', NULL, now(), now(), 1, 1),
    (0, '财务报表用印', 'FINANCE_SEAL', 1, '财务部张总监', 'APPROVED', NULL, now(), now(), 1, 1);
SELECT setval('oa_seal_application_id_seq', (SELECT COALESCE(MAX(id), 1) FROM oa_seal_application));

-- ----------------------------
-- oa_geofence 考勤地理围栏（租户管理员组：总部 + 分公司两处）
-- ----------------------------
INSERT INTO public.oa_geofence (tenant_id, name, latitude, longitude, radius_meters, created_at, updated_at, created_by, updated_by) VALUES
    (1, '北京总部办公区', 39.9042, 116.4074, 300, now(), now(), 2, 2),
    (1, '广州分公司办公区', 23.1291, 113.2644, 500, now(), now(), 2, 2);
SELECT setval('oa_geofence_id_seq', (SELECT COALESCE(MAX(id), 1) FROM oa_geofence));

-- ----------------------------
-- oa_wifi_fingerprint 考勤 Wi-Fi 指纹（租户管理员组：办公 + 访客两枚）
-- ----------------------------
INSERT INTO public.oa_wifi_fingerprint (tenant_id, ssid, bssid, created_at, updated_at, created_by, updated_by) VALUES
    (1, 'GoWind-Office-5G', 'AA:BB:CC:DD:00:01', now(), now(), 2, 2),
    (1, 'GoWind-Guest', 'AA:BB:CC:DD:00:02', now(), now(), 2, 2);
SELECT setval('oa_wifi_fingerprint_id_seq', (SELECT COALESCE(MAX(id), 1) FROM oa_wifi_fingerprint));

-- ----------------------------
-- internal_messages / internal_message_recipients 站内信（租户管理员组：公告 + 维护通知）
-- ----------------------------
INSERT INTO public.internal_messages (tenant_id, title, content, sender_id, category_id, status, type, created_at, updated_at, created_by, updated_by) VALUES
    (1, '关于国庆节放假安排的通知', '各位同事：2026 年 10 月 1 日至 10 月 2 日国庆节放假，共 2 天，10 月 3 日（周六）正常调休上班。请各部门提前安排好工作。', 2, 201, 'PUBLISHED', 'NOTIFICATION', now(), now(), 2, 2),
    (1, '系统维护通知', 'OA 系统将于本周六 22:00 - 24:00 进行例行维护，期间服务可能短暂不可用，请提前保存工作内容。', 2, 202, 'PUBLISHED', 'NOTIFICATION', now(), now(), 2, 2),
    (1, '考勤制度更新提醒', '自本月起，考勤打卡新增 Wi-Fi 围栏校验，请在办公区内完成打卡，避免打卡失败。', 2, 402, 'DRAFT', 'NOTIFICATION', now(), now(), 2, 2);
SELECT setval('internal_messages_id_seq', (SELECT COALESCE(MAX(id), 1) FROM internal_messages));

INSERT INTO public.internal_message_recipients (tenant_id, message_id, recipient_user_id, status, received_at, read_at, created_at, updated_at) VALUES
    (1, 1, 3, 'READ', now(), now(), now(), now()),
    (1, 2, 3, 'RECEIVED', now(), NULL, now(), now()),
    (1, 2, 2, 'READ', now(), now(), now(), now());
SELECT setval('internal_message_recipients_id_seq', (SELECT COALESCE(MAX(id), 1) FROM internal_message_recipients));

-- ----------------------------
-- files 文件记录（租户管理员组：报销发票 + 公告附件示例）
-- ----------------------------
INSERT INTO public.files (tenant_id, provider, bucket_name, file_directory, file_guid, save_file_name, file_name, extension, size, size_format, link_url, remark, created_at, updated_at, created_by, updated_by) VALUES
    (1, 'MINIO', 'images', 'oa/expense/2026/', 'a1b2c3d4-inv-001', 'inv-20260815-001.pdf', '北京高铁发票.pdf', 'pdf', 245760, '240.00 KB', 'http://127.0.0.1:9000/images/oa/expense/2026/inv-20260815-001.pdf', '差旅费报销-北京发票', now(), now(), 2, 2),
    (1, 'MINIO', 'images', 'oa/expense/2026/', 'e5f6a7b8-inv-002', 'inv-20260816-002.jpg', '办公用品小票.jpg', 'jpg', 1048576, '1.00 MB', 'http://127.0.0.1:9000/images/oa/expense/2026/inv-20260816-002.jpg', '办公用品采购小票', now(), now(), 2, 2);
SELECT setval('files_id_seq', (SELECT COALESCE(MAX(id), 1) FROM files));

-- ----------------------------
-- oa_geofence 考勤地理围栏（超管组：总部 + 研发中心两处）
-- ----------------------------
INSERT INTO public.oa_geofence (tenant_id, name, latitude, longitude, radius_meters, created_at, updated_at, created_by, updated_by) VALUES
    (0, '北京总部大厦', 39.9042, 116.4074, 300, now(), now(), 1, 1),
    (0, '深圳研发中心', 22.5431, 114.0579, 400, now(), now(), 1, 1);
SELECT setval('oa_geofence_id_seq', (SELECT COALESCE(MAX(id), 1) FROM oa_geofence));

-- ----------------------------
-- oa_wifi_fingerprint 考勤 Wi-Fi 指纹（超管组：办公 + 会议室两枚）
-- ----------------------------
INSERT INTO public.oa_wifi_fingerprint (tenant_id, ssid, bssid, created_at, updated_at, created_by, updated_by) VALUES
    (0, 'GoWind-HQ-5G', 'AA:BB:CC:DD:00:01', now(), now(), 1, 1),
    (0, 'GoWind-MeetingRoom', 'AA:BB:CC:DD:00:02', now(), now(), 1, 1);
SELECT setval('oa_wifi_fingerprint_id_seq', (SELECT COALESCE(MAX(id), 1) FROM oa_wifi_fingerprint));

-- ----------------------------
-- internal_messages / internal_message_recipients 站内信（超管组：公告 + 提醒）
-- ----------------------------
INSERT INTO public.internal_messages (tenant_id, title, content, sender_id, category_id, status, type, created_at, updated_at, created_by, updated_by) VALUES
    (0, '欢迎使用风行协同办公', '欢迎使用风行协同办公平台！平台覆盖审批流转、人事考勤、请假报销等日常办公场景，祝使用愉快。', 1, 201, 'PUBLISHED', 'NOTIFICATION', now(), now(), 1, 1),
    (0, '审批待办提醒', '您有一条待办审批任务请及时处理，避免影响同事的申请进度。', 1, 402, 'PUBLISHED', 'NOTIFICATION', now(), now(), 1, 1);
SELECT setval('internal_messages_id_seq', (SELECT COALESCE(MAX(id), 1) FROM internal_messages));

INSERT INTO public.internal_message_recipients (tenant_id, message_id, recipient_user_id, status, received_at, read_at, created_at, updated_at) VALUES
    (0, 4, 1, 'READ', now(), now(), now(), now()),
    (0, 5, 1, 'RECEIVED', now(), NULL, now(), now());
SELECT setval('internal_message_recipients_id_seq', (SELECT COALESCE(MAX(id), 1) FROM internal_message_recipients));

-- ----------------------------
-- files 文件记录（超管组：发票 + 附件示例）
-- ----------------------------
INSERT INTO public.files (tenant_id, provider, bucket_name, file_directory, file_guid, save_file_name, file_name, extension, size, size_format, link_url, remark, created_at, updated_at, created_by, updated_by) VALUES
    (0, 'MINIO', 'images', 'oa/expense/2026/', 'b9c0d1e2-inv-003', 'inv-20260815-003.pdf', '酒店住宿发票.pdf', 'pdf', 189440, '185.00 KB', 'http://127.0.0.1:9000/images/oa/expense/2026/inv-20260815-003.pdf', '差旅费报销-北京住宿发票', now(), now(), 1, 1),
    (0, 'MINIO', 'images', 'oa/announcement/2026/', 'f0a1b2c3-ann-001', 'ann-20261101-001.pdf', '国庆节放假安排.pdf', 'pdf', 512000, '500.00 KB', 'http://127.0.0.1:9000/images/oa/announcement/2026/ann-20261101-001.pdf', '国庆节放假通知附件', now(), now(), 1, 1);
SELECT setval('files_id_seq', (SELECT COALESCE(MAX(id), 1) FROM files));

-- ############################################################
-- # 未插入数据的表（保持空表，均为系统运行时自动产生）：      #
-- #   oa_workflow_token                                      #
-- #   （go-wind-flow 引擎执行令牌，推进实例时自动写入）       #
-- #   sys_api_audit_logs / sys_operation_audit_logs /        #
-- #   sys_data_access_audit_logs / sys_login_audit_logs /    #
-- #   sys_permission_audit_logs / sys_policy_evaluation_logs #
-- #   （审计/登录日志，运行时自动记录）                       #
-- ############################################################

-- 套餐目录种子（三版本：免费/标准/企业，移植自 go-wind-admin）
INSERT INTO public.sys_plans (id, name, version, expiry_policy, data_retention_days, description, created_at)
VALUES
    (1, '免费版', 'FREE', 'READONLY', 0, '免费版套餐，仅基础功能', now()),
    (2, '标准版', 'STANDARD', 'BLOCK_LOGIN', 30, '标准版套餐，含核心业务模块', now()),
    (3, '企业版', 'ENTERPRISE', 'FREEZE', 90, '企业版套餐，全功能模块', now())
;
SELECT setval('sys_plans_id_seq', (SELECT MAX(id) FROM sys_plans));

-- 测试租户订阅企业版
UPDATE public.sys_tenants SET plan_id = 3 WHERE id = 1;

-- 套餐配额种子
INSERT INTO public.sys_plan_quotas (plan_id, quota_type, quota_value, created_at)
VALUES
    (1, 'USER_LIMIT', 5, now()),
    (1, 'STORAGE', 1073741824, now()),
    (1, 'API_CALL', 1000, now()),
    (2, 'USER_LIMIT', 50, now()),
    (2, 'STORAGE', 10737418240, now()),
    (2, 'API_CALL', 10000, now()),
    (3, 'USER_LIMIT', 500, now()),
    (3, 'STORAGE', 107374182400, now()),
    (3, 'API_CALL', 100000, now())
;

-- 套餐模块白名单种子
-- 免费版（plan_id=1）：DASHBOARD + TENANT
INSERT INTO public.sys_plan_modules (plan_id, module, created_at)
VALUES
    (1, 'DASHBOARD', now()),
    (1, 'TENANT', now())
;

-- 标准版（plan_id=2）：DASHBOARD + OPM + SYSTEM + DICT + LOG + TENANT
INSERT INTO public.sys_plan_modules (plan_id, module, created_at)
VALUES
    (2, 'DASHBOARD', now()),
    (2, 'OPM', now()),
    (2, 'SYSTEM', now()),
    (2, 'DICT', now()),
    (2, 'LOG', now()),
    (2, 'TENANT', now())
;

-- 企业版（plan_id=3）：全模块
INSERT INTO public.sys_plan_modules (plan_id, module, created_at)
VALUES
    (3, 'DASHBOARD', now()),
    (3, 'OPM', now()),
    (3, 'SYSTEM', now()),
    (3, 'DICT', now()),
    (3, 'TENANT', now()),
    (3, 'PERMISSION', now()),
    (3, 'LOG', now()),
    (3, 'INTERNAL_MESSAGE', now()),
    (3, 'FILE', now()),
    (3, 'TASK', now())
;

COMMIT;
