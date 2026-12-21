import 'dart:convert';

import 'package:flutter/material.dart';

import 'package:flutter_app/generated/l10n.dart';
import 'package:flutter_app/src/features/oa/services/workflow_service.dart';
import 'package:flutter_app/src/core/transport/http/status.dart';
import 'package:flutter_app/generated/api/app/service/v1/index.dart' as oaApi;
import 'package:flutter_app/src/core/utilities/date_time.dart';

/// 任务详情页。
///
/// 调 [WorkflowService.getTaskDetail] 取单任务详情（任务信息、申请表单数据、
/// 该实例的审批历史），渲染为只读摘要 + 表单数据 + 历史轨迹。鉴权由后端
/// GetTask 服务强制（task 必须指派给 caller 且 PENDING），前端无需二次校验。
///
/// 审批按钮调 [WorkflowService.audit]，传入 APPROVE/REJECT/FORWARD/ADD_APPROVER，
/// 另有退回重走（ReturnTask，目标须为当前节点的 userTask 祖先）。
/// 转交/加签弹 dialog 收集目标用户 ID；退回弹 dialog 选目标节点。完成后返回列表。
class OaTaskDetailPage extends StatefulWidget {
  final String taskId;
  const OaTaskDetailPage({super.key, required this.taskId});

  @override
  State<OaTaskDetailPage> createState() => _OaTaskDetailPageState();
}

class _OaTaskDetailPageState extends State<OaTaskDetailPage> {
  final _service = WorkflowService();
  final _commentCtrl = TextEditingController();
  final _forwardToCtrl = TextEditingController();

  @override
  void dispose() {
    _commentCtrl.dispose();
    _forwardToCtrl.dispose();
    super.dispose();
  }

  Future<void> _doAudit(oaApi.OaServiceV1AuditAction action,
      {int? forwardTo, int? additionalApprover}) async {
    final result = await _service.audit(
      taskId: widget.taskId,
      action: action,
      comment: _commentCtrl.text.isEmpty ? null : _commentCtrl.text,
      forwardToUserId: forwardTo,
      additionalApprover: additionalApprover,
    );
    if (!mounted) return;
    if (result is Status) {
      ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(content: Text(result.message ?? 'audit failed')));
    } else {
      ScaffoldMessenger.of(context).showSnackBar(
          const SnackBar(content: Text('OK')));
      Navigator.of(context).maybePop();
    }
  }

  /// 转交/加签共用：弹 dialog 收集目标用户 ID（数字）。
  void _showUserIdDialog({
    required String title,
    required String fieldLabel,
    required void Function(int userId) onConfirm,
  }) {
    final loc = S.of(context);
    _forwardToCtrl.clear();
    showDialog<void>(
      context: context,
      builder: (ctx) => AlertDialog(
        title: Text(title),
        content: TextField(
          controller: _forwardToCtrl,
          keyboardType: TextInputType.number,
          decoration: InputDecoration(labelText: fieldLabel),
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.of(ctx).pop(),
            child: Text(loc.oaTaskDetailCancel),
          ),
          TextButton(
            onPressed: () {
              final uid = int.tryParse(_forwardToCtrl.text);
              Navigator.of(ctx).pop();
              if (uid == null || uid <= 0) {
                ScaffoldMessenger.of(context).showSnackBar(
                    SnackBar(content: Text(loc.errorOccurred)));
                return;
              }
              onConfirm(uid);
            },
            child: Text(loc.oaTaskDetailConfirm),
          ),
        ],
      ),
    );
  }

  void _showForwardDialog() {
    final loc = S.of(context);
    _showUserIdDialog(
      title: loc.oaTaskDetailForwardDialogTitle,
      fieldLabel: loc.oaTaskDetailForwardTo,
      onConfirm: (uid) =>
          _doAudit(oaApi.OaServiceV1AuditAction.forward, forwardTo: uid),
    );
  }

  void _showAddApproverDialog() {
    final loc = S.of(context);
    _showUserIdDialog(
      title: loc.oaTaskDetailAddSign,
      fieldLabel: loc.oaTaskDetailForwardTo,
      onConfirm: (uid) => _doAudit(oaApi.OaServiceV1AuditAction.addApprover,
          additionalApprover: uid),
    );
  }


  /// 退回重走：先拉可退回节点，弹窗选择目标节点后执行。
  Future<void> _showReturnDialog() async {
    final loc = S.of(context);
    final result = await _service.returnableNodes(taskId: widget.taskId);
    if (!mounted) return;
    if (result is Status) {
      ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(content: Text(result.message ?? loc.errorOccurred)));
      return;
    }
    final items = (result as oaApi.OaServiceV1ListReturnableNodesResponse?)
            ?.items ??
        const <oaApi.OaServiceV1ReturnableNode>[];
    if (items.isEmpty) {
      ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(content: Text(loc.oaTaskDetailNoReturnableNode)));
      return;
    }
    String? selected = items.first.nodeId;
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (ctx) => StatefulBuilder(
        builder: (ctx, setDialogState) => AlertDialog(
          title: Text(loc.oaTaskDetailReturn),
          content: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              for (final n in items)
                RadioListTile<String>(
                  value: n.nodeId ?? '',
                  groupValue: selected,
                  title: Text(n.nodeName?.isNotEmpty == true
                      ? n.nodeName!
                      : (n.nodeId ?? '-')),
                  onChanged: (v) => setDialogState(() => selected = v),
                ),
            ],
          ),
          actions: [
            TextButton(
              onPressed: () => Navigator.pop(ctx, false),
              child: Text(loc.oaTaskDetailCancel),
            ),
            FilledButton(
              onPressed: () => Navigator.pop(ctx, true),
              child: Text(loc.oaTaskDetailConfirm),
            ),
          ],
        ),
      ),
    );
    if (confirmed != true || !mounted || selected == null) return;
    final result2 = await _service.returnTask(
      taskId: widget.taskId,
      targetNodeId: selected,
      comment: _commentCtrl.text.isEmpty ? null : _commentCtrl.text,
    );
    if (!mounted) return;
    if (result2 is Status) {
      ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(content: Text(result2.message ?? loc.errorOccurred)));
    } else {
      ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(content: Text(loc.oaTaskDetailReturnDone)));
      Navigator.of(context).maybePop();
    }
  }

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final loc = S.of(context);

    return Scaffold(
      appBar: AppBar(
        backgroundColor: theme.colorScheme.surface,
        surfaceTintColor: Colors.transparent,
        elevation: 0,
        title: Text(loc.oaTaskDetailTitle),
      ),
      body: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Text('Task ID: ${widget.taskId}',
                style: theme.textTheme.titleMedium),
            const SizedBox(height: 8),
            Expanded(
              child: FutureBuilder(
                future: _service.getTaskDetail(taskId: widget.taskId),
                builder: (context, snapshot) {
                  if (snapshot.connectionState != ConnectionState.done) {
                    return Center(
                        child: CircularProgressIndicator(
                            valueColor: AlwaysStoppedAnimation<Color>(
                                theme.colorScheme.onSurface.withAlpha(120))));
                  }
                  final result = snapshot.data;
                  if (result is Status) {
                    return Center(
                        child: Text(result.message ?? 'load failed',
                            style: TextStyle(
                                color: theme.colorScheme.error)));
                  }
                  final detail = result as oaApi.OaServiceV1GetTaskResponse?;
                  if (detail == null) {
                    return Center(
                        child: Text(loc.oaTaskDetailLoading,
                            style: TextStyle(
                                color: theme.colorScheme.onSurface.withAlpha(120))));
                  }
                  return _DetailContent(detail: detail, theme: theme, loc: loc);
                },
              ),
            ),
            const SizedBox(height: 16),
            TextField(
              controller: _commentCtrl,
              maxLines: 3,
              decoration: InputDecoration(
                  labelText: loc.oaTaskDetailComment,
                  border: const OutlineInputBorder()),
            ),
            const SizedBox(height: 16),
            Row(
              children: [
                Expanded(
                  child: FilledButton(
                    onPressed: () =>
                        _doAudit(oaApi.OaServiceV1AuditAction.approve),
                    child: Text(loc.oaTaskDetailApprove),
                  ),
                ),
                const SizedBox(width: 8),
                Expanded(
                  child: FilledButton.tonal(
                    onPressed: () =>
                        _doAudit(oaApi.OaServiceV1AuditAction.reject),
                    child: Text(loc.oaTaskDetailReject),
                  ),
                ),
                const SizedBox(width: 8),
                Expanded(
                  child: OutlinedButton(
                    onPressed: _showForwardDialog,
                    child: Text(loc.oaTaskDetailForward),
                  ),
                ),
              ],
            ),
            const SizedBox(height: 8),
            Row(
              children: [
                Expanded(
                  child: OutlinedButton(
                    onPressed: _showAddApproverDialog,
                    child: Text(loc.oaTaskDetailAddSign),
                  ),
                ),
                const SizedBox(width: 8),
                Expanded(
                  child: OutlinedButton(
                    onPressed: _showReturnDialog,
                    child: Text(loc.oaTaskDetailReturn),
                  ),
                ),
              ],
            ),
          ],
        ),
      ),
    );
  }
}

/// 详情内容渲染：任务信息（节点/状态）、申请表单数据（只读 JSON 文本）、审批历史。
///
/// 表单数据与历史轨迹均为只读展示，引擎不解释表单字段语义。
class _DetailContent extends StatelessWidget {
  final oaApi.OaServiceV1GetTaskResponse detail;
  final ThemeData theme;
  final S loc;

  const _DetailContent(
      {required this.detail, required this.theme, required this.loc});

  String _taskStatusLabel(oaApi.OaServiceV1WorkflowTask$TaskStatus? s) {
    switch (s) {
      case oaApi.OaServiceV1WorkflowTask$TaskStatus.approved:
        return loc.oaTaskStatusApproved;
      case oaApi.OaServiceV1WorkflowTask$TaskStatus.cancelled:
        return loc.oaTaskStatusCancelled;
      case oaApi.OaServiceV1WorkflowTask$TaskStatus.pending:
        return loc.oaTaskStatusPending;
      case oaApi.OaServiceV1WorkflowTask$TaskStatus.rejected:
        return loc.oaTaskStatusRejected;
      default:
        return '-';
    }
  }

  @override
  Widget build(BuildContext context) {
    final logs = detail.logs ?? <oaApi.OaServiceV1WorkflowLog>[];
    final task = detail.task;
    return ListView(
      children: [
        Text(loc.oaTaskDetailSummaryTitle,
            style: theme.textTheme.titleSmall),
        const SizedBox(height: 8),
        Text('节点: ${task?.nodeId ?? '-'}    任务状态: ${_taskStatusLabel(task?.taskStatus)}',
            style: theme.textTheme.bodyMedium),
        const SizedBox(height: 16),
        Text(loc.oaTaskDetailFormDataTitle,
            style: theme.textTheme.titleSmall),
        const SizedBox(height: 8),
        _FormDataView(raw: detail.formData ?? '-', theme: theme),
        const SizedBox(height: 16),
        Text(loc.oaTaskDetailHistoryTitle,
            style: theme.textTheme.titleSmall),
        const SizedBox(height: 8),
        if (logs.isEmpty)
          Text(loc.oaTaskDetailHistoryEmpty,
              style: TextStyle(
                  color: theme.colorScheme.onSurface.withAlpha(120)))
        else
          ...logs.map((e) => _HistoryRow(entry: e, theme: theme, loc: loc)),
      ],
    );
  }
}

class _HistoryRow extends StatelessWidget {
  final oaApi.OaServiceV1WorkflowLog entry;
  final ThemeData theme;
  final S loc;

  const _HistoryRow(
      {required this.entry, required this.theme, required this.loc});

  String _logActionLabel(oaApi.OaServiceV1WorkflowLog$LogAction? action) {
    switch (action) {
      case oaApi.OaServiceV1WorkflowLog$LogAction.submit:
        return loc.oaLogActionSubmit;
      case oaApi.OaServiceV1WorkflowLog$LogAction.approve:
        return loc.oaLogActionApprove;
      case oaApi.OaServiceV1WorkflowLog$LogAction.reject:
        return loc.oaLogActionReject;
      case oaApi.OaServiceV1WorkflowLog$LogAction.forward:
        return loc.oaLogActionForward;
      case oaApi.OaServiceV1WorkflowLog$LogAction.withdraw:
        return loc.oaLogActionWithdraw;
      default:
        return '-';
    }
  }

  @override
  Widget build(BuildContext context) {
    final ts = DateTimeUtils.formatDateTime(entry.createdAt);
    return Card(
      child: ListTile(
        dense: true,
        title: Text(_logActionLabel(entry.logAction),
            style: theme.textTheme.bodyMedium),
        subtitle: Text(
            '${ts}\n${entry.comment ?? '-'}',
            style: theme.textTheme.bodySmall),
      ),
    );
  }
}


/// 申请表单数据展示：可解析为 JSON 对象时按 key-value 渲染，否则原文。
class _FormDataView extends StatelessWidget {
  final String raw;
  final ThemeData theme;

  const _FormDataView({required this.raw, required this.theme});

  @override
  Widget build(BuildContext context) {
    Map<String, dynamic> data;
    try {
      final parsed = jsonDecode(raw);
      if (parsed is Map<String, dynamic>) {
        data = parsed;
      } else {
        data = const {};
      }
    } catch (_) {
      data = const {};
    }
    if (data.isEmpty) {
      return Container(
        padding: const EdgeInsets.all(8),
        decoration: BoxDecoration(
          color: theme.colorScheme.surfaceContainerHighest,
          borderRadius: BorderRadius.circular(4),
        ),
        child: SelectableText(raw.isEmpty ? '-' : raw,
            style: theme.textTheme.bodySmall),
      );
    }
    return Container(
      padding: const EdgeInsets.all(8),
      decoration: BoxDecoration(
        color: theme.colorScheme.surfaceContainerHighest,
        borderRadius: BorderRadius.circular(4),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          for (final entry in data.entries)
            Padding(
              padding: const EdgeInsets.symmetric(vertical: 2),
              child: Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text('${entry.key}: ',
                      style: theme.textTheme.bodySmall
                          ?.copyWith(fontWeight: FontWeight.w600)),
                  Expanded(
                    child: SelectableText('${entry.value}',
                        style: theme.textTheme.bodySmall),
                  ),
                ],
              ),
            ),
        ],
      ),
    );
  }
}
