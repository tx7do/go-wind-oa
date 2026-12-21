import 'package:dio/dio.dart' show DioException;
import 'package:get_it/get_it.dart' show GetIt;
import 'package:cached_query/cached_query.dart' show Mutation, Query;

import 'package:flutter_app/src/core/services/base_service.dart';

// 生成代码由 buf.app.dart.gen.yaml 生成于
// generated/api/app/service/v1/index.dart。该包含 ApiClient（聚合所有
// app HTTP service client）及 OA 工作流的消息类型（OaServiceV1* 前缀）。
import 'package:flutter_app/generated/api/app/service/v1/index.dart' as oaApi;

/// OA 工作流服务。
///
/// 对齐 TagService 模式：extends [BaseService]，经 [GetIt] 取生成的
/// [oaApi.ApiClient].workflowService；用 cached_query 的 Query / Mutation
/// 管理列表/写操作。
///
/// 列表 query key 编码：
///   'oa-pending-tasks'     —— 待我审批（listType=PENDING）
///   'oa-done-tasks'        —— 已办（listType=DONE）
///   'oa-submitted-tasks'   —— 我发起的（listType=SUBMITTED）
class WorkflowService extends BaseService {
  WorkflowService() : super(tag: 'WorkflowService');

  oaApi.WorkflowServiceClient get _api =>
      GetIt.instance<oaApi.ApiClient>().workflowService;

  // ─── Queries ──────────────────────────────────────────

  /// 待我审批列表 Query。
  Query<List<oaApi.OaServiceV1MyTaskItem>> pendingTasksQuery() {
    return Query<List<oaApi.OaServiceV1MyTaskItem>>(
      key: 'oa-pending-tasks',
      queryFn: () async {
        final resp = await _api.getMyTasks(oaApi.OaServiceV1GetMyTasksRequest(
          listType: oaApi.OaServiceV1ListType.pending,
        ));
        return resp.items ?? const <oaApi.OaServiceV1MyTaskItem>[];
      },
    );
  }

  /// 我发起的列表 Query。
  Query<List<oaApi.OaServiceV1MyTaskItem>> submittedTasksQuery() {
    return Query<List<oaApi.OaServiceV1MyTaskItem>>(
      key: 'oa-submitted-tasks',
      queryFn: () async {
        final resp = await _api.getMyTasks(oaApi.OaServiceV1GetMyTasksRequest(
          listType: oaApi.OaServiceV1ListType.submitted,
        ));
        return resp.items ?? const <oaApi.OaServiceV1MyTaskItem>[];
      },
    );
  }

  // ─── Mutations ────────────────────────────────────────

  /// 审批 Mutation（同意/驳回/转交/加签）。完成后待办与我发起的列表自动失效刷新。
  Mutation<void,
      ({String taskId, oaApi.OaServiceV1AuditAction action, String? comment, int? forwardToUserId, int? additionalApprover})>
      auditMutation() {
    return Mutation<void,
        ({String taskId, oaApi.OaServiceV1AuditAction action, String? comment, int? forwardToUserId, int? additionalApprover})>(
      mutationFn: (p) => _api.auditTask(oaApi.OaServiceV1AuditTaskRequest(
        taskId: p.taskId,
        action: p.action,
        comment: p.comment,
        forwardTo: p.forwardToUserId,
        additionalApprover: p.additionalApprover,
      )),
      invalidateQueries: ['oa-pending-tasks', 'oa-submitted-tasks'],
    );
  }

  /// 撤回 Mutation。完成后“我发起的”与“待办”列表自动失效刷新。
  Mutation<void, String> withdrawMutation() {
    return Mutation<void, String>(
      mutationFn: (instanceId) => _api.withdrawApply(
          oaApi.OaServiceV1WithdrawApplyRequest(instanceId: instanceId)),
      invalidateQueries: ['oa-pending-tasks', 'oa-submitted-tasks'],
    );
  }

  // ─── 直接调用方法（页面用 Future 而非 Stream） ──

  /// 待我审批列表（直接调用）。
  Future<dynamic> pendingTasks({int page = 0, int pageSize = 0}) async {
    try {
      return await _api.getMyTasks(oaApi.OaServiceV1GetMyTasksRequest(
        listType: oaApi.OaServiceV1ListType.pending,
        page: page,
        pageSize: pageSize,
      ));
    } on DioException catch (e) {
      return handleDioError(e);
    }
  }

  /// 已办列表（直接调用）。
  Future<dynamic> doneTasks({int page = 0, int pageSize = 0}) async {
    try {
      return await _api.getMyTasks(oaApi.OaServiceV1GetMyTasksRequest(
        listType: oaApi.OaServiceV1ListType.done,
        page: page,
        pageSize: pageSize,
      ));
    } on DioException catch (e) {
      return handleDioError(e);
    }
  }

  /// 我发起的列表（直接调用）。
  Future<dynamic> submittedTasks({int page = 0, int pageSize = 0}) async {
    try {
      return await _api.getMyTasks(oaApi.OaServiceV1GetMyTasksRequest(
        listType: oaApi.OaServiceV1ListType.submitted,
        page: page,
        pageSize: pageSize,
      ));
    } on DioException catch (e) {
      return handleDioError(e);
    }
  }

  /// 审批（同意/驳回/转交/加签）。供详情页按钮使用。
  /// ID 已随 int64 定版改为字符串（生成 Dart 字段为 String?）。
  Future<dynamic> audit({
    required String taskId,
    required oaApi.OaServiceV1AuditAction action,
    String? comment,
    int? forwardToUserId,
    int? additionalApprover,
  }) async {
    try {
      return await _api.auditTask(oaApi.OaServiceV1AuditTaskRequest(
        taskId: taskId,
        action: action,
        comment: comment,
        forwardTo: forwardToUserId,
        additionalApprover: additionalApprover,
      ));
    } on DioException catch (e) {
      return handleDioError(e);
    }
  }

  /// 撤回申请（仅本人进行中的实例）。供“我发起的”列表撤回按钮使用。
  Future<dynamic> withdraw({required String instanceId}) async {
    try {
      return await _api.withdrawApply(
          oaApi.OaServiceV1WithdrawApplyRequest(instanceId: instanceId));
    } on DioException catch (e) {
      return handleDioError(e);
    }
  }

  /// 手动催办：立即向当前审批人发送提醒站内信。
  Future<dynamic> remind({required String taskId}) async {
    try {
      return await _api.remindTask(oaApi.OaServiceV1RemindTaskRequest(taskId: taskId));
    } on DioException catch (e) {
      return handleDioError(e);
    }
  }

  /// 查询可退回节点（当前节点的 userTask 祖先列表）。
  Future<dynamic> returnableNodes({required String taskId}) async {
    try {
      return await _api.listReturnableNodes(
          oaApi.OaServiceV1ListReturnableNodesRequest(taskId: taskId));
    } on DioException catch (e) {
      return handleDioError(e);
    }
  }

  /// 退回重走：取消当前待办，自目标节点重新生成任务。
  Future<dynamic> returnTask({
    required String taskId,
    required String targetNodeId,
    String? comment,
  }) async {
    try {
      return await _api.returnTask(oaApi.OaServiceV1ReturnTaskRequest(
        taskId: taskId,
        targetNodeId: targetNodeId,
        comment: comment,
      ));
    } on DioException catch (e) {
      return handleDioError(e);
    }
  }

  /// 提交通用申请（按流程定义 code/version）。请假/报销走各自的业务服务，
  /// 它们会在服务端自动创建对应流程实例。
  Future<dynamic> submitApply({
    required String code,
    required int version,
    required String formData,
  }) async {
    try {
      return await _api.submitApply(oaApi.OaServiceV1SubmitApplyRequest(
        code: code,
        version: version,
        formData: formData,
      ));
    } on DioException catch (e) {
      return handleDioError(e);
    }
  }

  /// 获取申请表单定义（按流程 code+version，仅 ENABLED 定义）。
  /// 返回 form_schema JSON 字段描述数组；空串表示无表单定义（调用方回退自由 JSON）。
  Future<dynamic> fetchApplyForm({required String code, required int version}) async {
    try {
      return await _api.getApplyForm(
          oaApi.OaServiceV1GetApplyFormRequest(code: code, version: version));
    } on DioException catch (e) {
      return handleDioError(e);
    }
  }

  /// 获取单个待办任务详情（含申请表单与审批历史）。
  Future<dynamic> getTaskDetail({required String taskId}) async {
    try {
      return await _api.getTask(oaApi.OaServiceV1GetTaskRequest(id: taskId));
    } on DioException catch (e) {
      return handleDioError(e);
    }
  }
}
