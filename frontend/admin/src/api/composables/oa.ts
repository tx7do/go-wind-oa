/**
 * OA 工作流定义管理 composable。
 *
 * 对齐 cms internal-message.ts 模式：useQuery/fetchQuery 包列表查询，
 * useMutation 包创建。类型来自 @/api/generated/admin/service/v1（由
 * buf.admin.typescript.gen.yaml 生成）。
 *
 * 注意：列表查询的 queryKey 为 ["listWorkflowDefinitions", query]，创建成功后
 * 由 ProPage 的 refetch 触发列表刷新（与 cms admin 各 feature 一致，不在
 * mutation 内显式 invalidate）。
 */
import {
  useMutation,
  type UseMutationOptions,
  useQuery,
  type UseQueryOptions,
} from "@tanstack/vue-query";
import type {
  oaservicev1_ListWorkflowDefinitionResponse,
  oaservicev1_CreateWorkflowDefinitionRequest,
  oaservicev1_UpdateWorkflowDefinitionRequest,
  oaservicev1_WorkflowDefinition,
  oaservicev1_WorkflowDefinition_DefinitionStatus,
  oaservicev1_ListLeaveTypesResponse,
  oaservicev1_CreateLeaveTypeRequest,
  oaservicev1_LeaveType,
  oaservicev1_GrantLeaveBalanceRequest,
  oaservicev1_ListLeaveBalancesRequest,
  oaservicev1_ListLeaveBalancesResponse,
  oaservicev1_ListLeaveApplicationsRequest,
  oaservicev1_ListLeaveApplicationsResponse,
  oaservicev1_ListExpenseApplicationsRequest,
  oaservicev1_ListExpenseApplicationsResponse,
  oaservicev1_ListAttendanceRecordsRequest,
  oaservicev1_ListAttendanceRecordsResponse,
  oaservicev1_AttendanceSetting,
  oaservicev1_RunDailySettlementRequest,
  oaservicev1_RunDailySettlementResponse,
  oaservicev1_Geofence,
  oaservicev1_ListGeofencesResponse,
  oaservicev1_WifiFingerprint,
  oaservicev1_ListWifiFingerprintsResponse,
} from "@/api/generated/admin/service/v1";
import type { PaginationQuery } from "@/core/transport/rest";
import { apiClient } from "@/api/client";
import { queryClient } from "@/plugins/vue-query";

// ==============================
// 流程定义列表
// ==============================
export function useListWorkflowDefinitions(
  query: PaginationQuery,
  options?: Omit<UseQueryOptions<oaservicev1_ListWorkflowDefinitionResponse, Error>, "queryKey">
) {
  return useQuery({
    queryKey: ["listWorkflowDefinitions", query],
    queryFn: () => apiClient.workflowService.ListWorkflowDefinition(query.toRawParams()),
    ...options,
  });
}

export async function fetchListWorkflowDefinitions(params: PaginationQuery) {
  return queryClient.fetchQuery({
    queryKey: ["listWorkflowDefinitions", params],
    queryFn: () => apiClient.workflowService.ListWorkflowDefinition(params.toRawParams()),
    staleTime: 0,
    retry: 0,
  });
}

// ==============================
// 流程定义详情
// ==============================
export async function fetchWorkflowDefinition(id: string) {
  return queryClient.fetchQuery({
    queryKey: ["workflowDefinition", id],
    queryFn: () =>
      apiClient.workflowService.GetWorkflowDefinition({
        id,
      }),
    staleTime: 0,
    retry: 0,
  });
}

// ==============================
// 创建流程定义
// ==============================
export function useCreateWorkflowDefinition(
  options?: UseMutationOptions<
    oaservicev1_WorkflowDefinition,
    Error,
    oaservicev1_CreateWorkflowDefinitionRequest
  >
) {
  return useMutation({
    mutationFn: (req) => apiClient.workflowService.CreateWorkflowDefinition(req),
    ...options,
  });
}

// ==============================
// 启用/禁用流程定义
// ==============================
export function useUpdateWorkflowDefinitionStatus(
  options?: UseMutationOptions<
    oaservicev1_WorkflowDefinition,
    Error,
    { id: string; status: oaservicev1_WorkflowDefinition_DefinitionStatus }
  >
) {
  return useMutation({
    mutationFn: ({ id, status }) => {
      const req: oaservicev1_UpdateWorkflowDefinitionRequest = {
        id,
        data: {
          definitionStatus: status,
        },
        updateMask: "definitionStatus",
      };
      return apiClient.workflowService.UpdateWorkflowDefinition(req);
    },
    ...options,
  });
}

// ==============================
// 枚举工具：definition_status
// ==============================
import { computed } from "vue";
import { $t } from "@/core/i18n";

export const definitionStatusList = computed(() => [
  { value: "DRAFT" as const, label: $t("enum.definitionStatus.DRAFT") },
  { value: "ENABLED" as const, label: $t("enum.definitionStatus.ENABLED") },
  { value: "DISABLED" as const, label: $t("enum.definitionStatus.DISABLED") },
]);

export function definitionStatusLabel(
  s: oaservicev1_WorkflowDefinition_DefinitionStatus | undefined
): string {
  switch (s) {
    case "DRAFT":
      return $t("enum.definitionStatus.DRAFT");
    case "ENABLED":
      return $t("enum.definitionStatus.ENABLED");
    case "DISABLED":
      return $t("enum.definitionStatus.DISABLED");
    default:
      return $t("common.unknown");
  }
}

export function definitionStatusColor(
  s: oaservicev1_WorkflowDefinition_DefinitionStatus | undefined
): string {
  switch (s) {
    case "ENABLED":
      return "#67c23a"; // 绿
    case "DISABLED":
      return "#909399"; // 灰
    default:
      return "#e6a23c"; // 黄（DRAFT）
  }
}

// ==============================
// 请假类型 / 额度 / 申请单
// ==============================

export function useListLeaveTypes(
  query: PaginationQuery,
  options?: Omit<UseQueryOptions<oaservicev1_ListLeaveTypesResponse, Error>, "queryKey">
) {
  return useQuery({
    queryKey: ["listLeaveTypes", query],
    queryFn: () => apiClient.leaveService.ListLeaveTypes(query.toRawParams()),
    ...options,
  });
}

export async function fetchListLeaveTypes(params: PaginationQuery) {
  return queryClient.fetchQuery({
    queryKey: ["listLeaveTypes", params],
    queryFn: () => apiClient.leaveService.ListLeaveTypes(params.toRawParams()),
    staleTime: 0,
    retry: 0,
  });
}

export function useCreateLeaveType(
  options?: UseMutationOptions<oaservicev1_LeaveType, Error, oaservicev1_CreateLeaveTypeRequest>
) {
  return useMutation({
    mutationFn: (req) => apiClient.leaveService.CreateLeaveType(req),
    ...options,
  });
}

export function useUpdateLeaveType(
  options?: UseMutationOptions<
    oaservicev1_LeaveType,
    Error,
    oaservicev1_UpdateLeaveTypeRequest
  >
) {
  return useMutation({
    mutationFn: (req) => apiClient.leaveService.UpdateLeaveType(req),
    ...options,
  });
}

export function useGrantLeaveBalance(
  options?: UseMutationOptions<Record<never, never>, Error, oaservicev1_GrantLeaveBalanceRequest>
) {
  return useMutation({
    mutationFn: (req) => apiClient.leaveService.GrantLeaveBalance(req),
    ...options,
  });
}

export function useListLeaveBalances(
  req: oaservicev1_ListLeaveBalancesRequest,
  options?: Omit<UseQueryOptions<oaservicev1_ListLeaveBalancesResponse, Error>, "queryKey">
) {
  return useQuery({
    queryKey: ["listLeaveBalances", req],
    queryFn: () => apiClient.leaveService.ListLeaveBalances(req),
    ...options,
  });
}

export async function fetchListLeaveBalances(req: oaservicev1_ListLeaveBalancesRequest) {
  return queryClient.fetchQuery({
    queryKey: ["listLeaveBalances", req],
    queryFn: () => apiClient.leaveService.ListLeaveBalances(req),
    staleTime: 0,
    retry: 0,
  });
}

export function useListLeaveApplications(
  req: oaservicev1_ListLeaveApplicationsRequest,
  options?: Omit<UseQueryOptions<oaservicev1_ListLeaveApplicationsResponse, Error>, "queryKey">
) {
  return useQuery({
    queryKey: ["listLeaveApplications", req],
    queryFn: () => apiClient.leaveService.ListLeaveApplications(req),
    ...options,
  });
}

export async function fetchListLeaveApplications(req: oaservicev1_ListLeaveApplicationsRequest) {
  return queryClient.fetchQuery({
    queryKey: ["listLeaveApplications", req],
    queryFn: () => apiClient.leaveService.ListLeaveApplications(req),
    staleTime: 0,
    retry: 0,
  });
}

// ==============================
// 报销申请单
// ==============================

export function useListExpenseApplications(
  req: oaservicev1_ListExpenseApplicationsRequest,
  options?: Omit<UseQueryOptions<oaservicev1_ListExpenseApplicationsResponse, Error>, "queryKey">
) {
  return useQuery({
    queryKey: ["listExpenseApplications", req],
    queryFn: () => apiClient.expenseService.ListExpenseApplications(req),
    ...options,
  });
}

export async function fetchListExpenseApplications(
  req: oaservicev1_ListExpenseApplicationsRequest
) {
  return queryClient.fetchQuery({
    queryKey: ["listExpenseApplications", req],
    queryFn: () => apiClient.expenseService.ListExpenseApplications(req),
    staleTime: 0,
    retry: 0,
  });
}

// ==============================
// 出差申请单
// ==============================

import type {
  oaservicev1_ListBusinessTripApplicationsRequest,
  oaservicev1_ListBusinessTripApplicationsResponse,
} from "@/api/generated/admin/service/v1";

export function useListBusinessTripApplications(
  req: oaservicev1_ListBusinessTripApplicationsRequest,
  options?: Omit<
    UseQueryOptions<oaservicev1_ListBusinessTripApplicationsResponse, Error>,
    "queryKey"
  >
) {
  return useQuery({
    queryKey: ["listBusinessTripApplications", req],
    queryFn: () => apiClient.businessTripService.ListBusinessTripApplications(req),
    ...options,
  });
}

export async function fetchListBusinessTripApplications(
  req: oaservicev1_ListBusinessTripApplicationsRequest
) {
  return queryClient.fetchQuery({
    queryKey: ["listBusinessTripApplications", req],
    queryFn: () => apiClient.businessTripService.ListBusinessTripApplications(req),
    staleTime: 0,
    retry: 0,
  });
}

// ==============================
// 加班 / 用印 / 外出申请单
// ==============================

import type {
  oaservicev1_ListOvertimeApplicationsRequest,
  oaservicev1_ListOvertimeApplicationsResponse,
  oaservicev1_ListSealApplicationsRequest,
  oaservicev1_ListSealApplicationsResponse,
  oaservicev1_ListOutingApplicationsRequest,
  oaservicev1_ListOutingApplicationsResponse,
} from "@/api/generated/admin/service/v1";

export function useListOvertimeApplications(
  req: oaservicev1_ListOvertimeApplicationsRequest,
  options?: Omit<UseQueryOptions<oaservicev1_ListOvertimeApplicationsResponse, Error>, "queryKey">
) {
  return useQuery({
    queryKey: ["listOvertimeApplications", req],
    queryFn: () => apiClient.overtimeService.ListOvertimeApplications(req),
    ...options,
  });
}

export async function fetchListOvertimeApplications(
  req: oaservicev1_ListOvertimeApplicationsRequest
) {
  return queryClient.fetchQuery({
    queryKey: ["listOvertimeApplications", req],
    queryFn: () => apiClient.overtimeService.ListOvertimeApplications(req),
    staleTime: 0,
    retry: 0,
  });
}

export function useListSealApplications(
  req: oaservicev1_ListSealApplicationsRequest,
  options?: Omit<UseQueryOptions<oaservicev1_ListSealApplicationsResponse, Error>, "queryKey">
) {
  return useQuery({
    queryKey: ["listSealApplications", req],
    queryFn: () => apiClient.sealApplicationService.ListSealApplications(req),
    ...options,
  });
}

export async function fetchListSealApplications(req: oaservicev1_ListSealApplicationsRequest) {
  return queryClient.fetchQuery({
    queryKey: ["listSealApplications", req],
    queryFn: () => apiClient.sealApplicationService.ListSealApplications(req),
    staleTime: 0,
    retry: 0,
  });
}

export function useListOutingApplications(
  req: oaservicev1_ListOutingApplicationsRequest,
  options?: Omit<UseQueryOptions<oaservicev1_ListOutingApplicationsResponse, Error>, "queryKey">
) {
  return useQuery({
    queryKey: ["listOutingApplications", req],
    queryFn: () => apiClient.outingService.ListOutingApplications(req),
    ...options,
  });
}

export async function fetchListOutingApplications(req: oaservicev1_ListOutingApplicationsRequest) {
  return queryClient.fetchQuery({
    queryKey: ["listOutingApplications", req],
    queryFn: () => apiClient.outingService.ListOutingApplications(req),
    staleTime: 0,
    retry: 0,
  });
}

// ==============================
// 考勤记录 / 设置 / 结算
// ==============================

export function useListAttendanceRecords(
  req: oaservicev1_ListAttendanceRecordsRequest,
  options?: Omit<UseQueryOptions<oaservicev1_ListAttendanceRecordsResponse, Error>, "queryKey">
) {
  return useQuery({
    queryKey: ["listAttendanceRecords", req],
    queryFn: () => apiClient.attendanceService.ListAttendanceRecords(req),
    ...options,
  });
}

export async function fetchListAttendanceRecords(req: oaservicev1_ListAttendanceRecordsRequest) {
  return queryClient.fetchQuery({
    queryKey: ["listAttendanceRecords", req],
    queryFn: () => apiClient.attendanceService.ListAttendanceRecords(req),
    staleTime: 0,
    retry: 0,
  });
}

export function useGetAttendanceSetting(
  options?: Omit<UseQueryOptions<oaservicev1_AttendanceSetting, Error>, "queryKey">
) {
  return useQuery({
    queryKey: ["getAttendanceSetting"],
    queryFn: () => apiClient.attendanceService.GetAttendanceSetting({}),
    ...options,
  });
}

export function useUpdateAttendanceSetting(
  options?: UseMutationOptions<Record<never, never>, Error, oaservicev1_AttendanceSetting>
) {
  return useMutation({
    mutationFn: (req) => apiClient.attendanceService.UpdateAttendanceSetting(req),
    ...options,
  });
}

export function useRunDailySettlement(
  options?: UseMutationOptions<
    oaservicev1_RunDailySettlementResponse,
    Error,
    oaservicev1_RunDailySettlementRequest
  >
) {
  return useMutation({
    mutationFn: (req) => apiClient.attendanceService.RunDailySettlement(req),
    ...options,
  });
}

// ==============================
// 审批中心：我的任务 / 详情 / 审批动作
// ==============================

import type {
  oaservicev1_GetMyTasksResponse,
  oaservicev1_GetTaskResponse,
  oaservicev1_AuditTaskRequest,
  oaservicev1_ListType,
  oaservicev1_WorkflowDelegation,
  oaservicev1_SetWorkflowDelegationRequest,
  oaservicev1_ListWorkflowDelegationResponse,
  oaservicev1_GetApplyFormResponse,
  oaservicev1_SubmitApplyRequest,
  oaservicev1_SubmitApplyResponse,
  oaservicev1_SubmitLeaveApplicationRequest,
  oaservicev1_SubmitLeaveApplicationResponse,
  oaservicev1_ListReturnableNodesResponse,
  oaservicev1_ReturnTaskRequest,
  oaservicev1_ExportWorkflowDefinitionResponse,
  oaservicev1_UpdateLeaveTypeRequest,
  oaservicev1_SubmitExpenseApplicationRequest,
  oaservicev1_SubmitExpenseApplicationResponse,
  oaservicev1_SubmitBusinessTripApplicationRequest,
  oaservicev1_SubmitBusinessTripApplicationResponse,
  oaservicev1_SubmitOvertimeApplicationRequest,
  oaservicev1_SubmitOvertimeApplicationResponse,
  oaservicev1_SubmitOutingApplicationRequest,
  oaservicev1_SubmitOutingApplicationResponse,
  oaservicev1_SubmitSealApplicationRequest,
  oaservicev1_SubmitSealApplicationResponse,
} from "@/api/generated/admin/service/v1";

export async function fetchMyTasks(
  listType: oaservicev1_ListType,
  page?: number,
  pageSize?: number
) {
  return queryClient.fetchQuery({
    queryKey: ["myTasks", listType, page, pageSize],
    queryFn: () =>
      apiClient.workflowService.GetMyTasks({
        listType,
        page: page ?? undefined,
        pageSize: pageSize ?? undefined,
      }),
    staleTime: 0,
    retry: 0,
  }) as Promise<oaservicev1_GetMyTasksResponse>;
}

export async function fetchTaskDetail(taskId: string) {
  return queryClient.fetchQuery({
    queryKey: ["taskDetail", taskId],
    queryFn: () => apiClient.workflowService.GetTask({ id: taskId }),
    staleTime: 0,
    retry: 0,
  }) as Promise<oaservicev1_GetTaskResponse>;
}

export function useAuditTask(
  options?: UseMutationOptions<Record<never, never>, Error, oaservicev1_AuditTaskRequest>
) {
  return useMutation({
    mutationFn: (req) => apiClient.workflowService.AuditTask(req),
    ...options,
  });
}

// ==============================
// 审批委托管理
// ==============================

export async function fetchListWorkflowDelegations(params: PaginationQuery) {
  return queryClient.fetchQuery({
    queryKey: ["listWorkflowDelegations", params],
    queryFn: () => apiClient.workflowService.ListWorkflowDelegation(params.toRawParams()),
    staleTime: 0,
    retry: 0,
  }) as Promise<oaservicev1_ListWorkflowDelegationResponse>;
}

export function useSetWorkflowDelegation(
  options?: UseMutationOptions<
    oaservicev1_WorkflowDelegation,
    Error,
    oaservicev1_SetWorkflowDelegationRequest
  >
) {
  return useMutation({
    mutationFn: (req) => apiClient.workflowService.SetWorkflowDelegation(req),
    ...options,
  });
}

export function useDeleteWorkflowDelegation(
  options?: UseMutationOptions<Record<never, never>, Error, { id: string }>
) {
  return useMutation({
    mutationFn: (req) => apiClient.workflowService.DeleteWorkflowDelegation(req),
    ...options,
  });
}

/** 审批历史动作 → 展示文案（enum.workflowInstance.auditAction）。 */
export function auditActionLabel(action?: string): string {
  switch (action) {
    case "SUBMIT":
      return $t("enum.workflowInstance.auditAction.SUBMIT");
    case "APPROVE":
      return $t("enum.workflowInstance.auditAction.APPROVE");
    case "REJECT":
      return $t("enum.workflowInstance.auditAction.REJECT");
    case "FORWARD":
      return $t("enum.workflowInstance.auditAction.FORWARD");
    case "WITHDRAW":
      return $t("enum.workflowInstance.auditAction.WITHDRAW");
    default:
      return "-";
  }
}

/** 流程实例状态 → 展示文案（enum.workflowInstance.instanceStatus）。 */
export function workflowInstanceStatusToName(s?: string): string {
  switch (s) {
    case "APPROVED":
      return $t("enum.workflowInstance.instanceStatus.APPROVED");
    case "REJECTED":
      return $t("enum.workflowInstance.instanceStatus.REJECTED");
    case "WITHDRAWN":
      return $t("enum.workflowInstance.instanceStatus.WITHDRAWN");
    default:
      return $t("enum.workflowInstance.instanceStatus.PENDING");
  }
}

/** 流程实例状态 → ElTag 类型。 */
export function workflowInstanceStatusToTag(s?: string): "success" | "danger" | "info" | "warning" {
  switch (s) {
    case "APPROVED":
      return "success";
    case "REJECTED":
      return "danger";
    case "WITHDRAWN":
      return "info";
    default:
      return "warning";
  }
}

/** 流程实例状态下拉选项（六个申请列表页的搜索框共用）。 */
export const workflowInstanceStatusOptions = computed(() => [
  { value: "PENDING", label: $t("enum.workflowInstance.instanceStatus.PENDING") },
  { value: "APPROVED", label: $t("enum.workflowInstance.instanceStatus.APPROVED") },
  { value: "REJECTED", label: $t("enum.workflowInstance.instanceStatus.REJECTED") },
  { value: "WITHDRAWN", label: $t("enum.workflowInstance.instanceStatus.WITHDRAWN") },
]);

/** 考勤日结果 → 展示文案（enum.attendance.dayResult）。 */
export function attendanceDayResultToName(r?: string): string {
  switch (r) {
    case "NORMAL":
      return $t("enum.attendance.dayResult.NORMAL");
    case "LATE":
      return $t("enum.attendance.dayResult.LATE");
    case "EARLY_LEAVE":
      return $t("enum.attendance.dayResult.EARLY_LEAVE");
    case "ABSENT":
      return $t("enum.attendance.dayResult.ABSENT");
    case "ON_LEAVE":
      return $t("enum.attendance.dayResult.ON_LEAVE");
    default:
      return $t("enum.attendance.dayResult.PENDING");
  }
}

/** 考勤日结果 → ElTag 类型。 */
export function attendanceDayResultToTag(r?: string): "success" | "warning" | "danger" | "info" {
  switch (r) {
    case "NORMAL":
    case "ON_LEAVE":
      return "success";
    case "LATE":
    case "EARLY_LEAVE":
      return "warning";
    case "ABSENT":
      return "danger";
    default:
      return "info";
  }
}

/** 印章类型 → 展示文案（enum.sealApplication.sealType）。 */
export function sealTypeToName(s?: string): string {
  switch (s) {
    case "OFFICIAL_SEAL":
      return $t("enum.sealApplication.sealType.OFFICIAL_SEAL");
    case "CONTRACT_SEAL":
      return $t("enum.sealApplication.sealType.CONTRACT_SEAL");
    case "FINANCE_SEAL":
      return $t("enum.sealApplication.sealType.FINANCE_SEAL");
    case "LEGAL_SEAL":
      return $t("enum.sealApplication.sealType.LEGAL_SEAL");
    default:
      return "-";
  }
}

// ==============================
// 节假日/调休日设置
// ==============================

import type {
  oaservicev1_Holiday,
  oaservicev1_ListHolidaysResponse,
} from "@/api/generated/admin/service/v1";

export function useListHolidays(
  req: { year: number },
  options?: Omit<UseQueryOptions<oaservicev1_ListHolidaysResponse, Error>, "queryKey">
) {
  return useQuery({
    queryKey: ["listHolidays", req.year],
    queryFn: () => apiClient.attendanceService.ListHolidays(req),
    ...options,
  });
}

export async function fetchListHolidays(req: { year: number }) {
  return queryClient.fetchQuery({
    queryKey: ["listHolidays", req.year],
    queryFn: () => apiClient.attendanceService.ListHolidays(req),
    staleTime: 0,
    retry: 0,
  });
}

export function useUpsertHoliday(
  options?: UseMutationOptions<Record<never, never>, Error, oaservicev1_Holiday>
) {
  return useMutation({
    mutationFn: (req) => apiClient.attendanceService.UpsertHoliday(req),
    ...options,
  });
}

export function useDeleteHoliday(
  options?: UseMutationOptions<Record<never, never>, Error, { id: string }>
) {
  return useMutation({
    mutationFn: (req) => apiClient.attendanceService.DeleteHoliday(req),
    ...options,
  });
}

/** 节假日类型 → 展示文案/标签色（enum.attendance.holidayType）。 */
export function holidayTypeLabel(t?: string): string {
  return t === "WORKDAY"
    ? $t("enum.attendance.holidayType.WORKDAY")
    : $t("enum.attendance.holidayType.HOLIDAY");
}

export function holidayTypeTag(t?: string): "danger" | "success" {
  return t === "WORKDAY" ? "danger" : "success";
}

// ==============================
// 流程编辑器数据源：用户 / 职位列表
// ==============================

import type {
  identityservicev1_ListUserResponse,
  identityservicev1_User,
  identityservicev1_ListPositionResponse,
  identityservicev1_Position,
} from "@/api/generated/admin/service/v1";

/** 用户列表（审批人选择器）。取前 200 条，展示 姓名(#ID)。 */
export async function fetchUsers() {
  return queryClient.fetchQuery({
    queryKey: ["workflowEditorUsers"],
    queryFn: () =>
      apiClient.userService.List({
        page: 1,
        pageSize: 200,
        noPaging: false,
        sorting: undefined,
      }),
    staleTime: 0,
    retry: 0,
  }) as Promise<identityservicev1_ListUserResponse>;
}

export function userDisplayName(u?: identityservicev1_User): string {
  if (!u) return "";
  return u.realname || u.nickname || u.username || `#${u.id}`;
}

/** 职位列表（职位审批人选择器）。取前 200 条。 */
export async function fetchPositions() {
  return queryClient.fetchQuery({
    queryKey: ["workflowEditorPositions"],
    queryFn: () =>
      apiClient.positionService.List({
        page: 1,
        pageSize: 200,
        noPaging: false,
        sorting: undefined,
      }),
    staleTime: 0,
    retry: 0,
  }) as Promise<identityservicev1_ListPositionResponse>;
}

export function positionDisplayName(p?: identityservicev1_Position): string {
  if (!p) return "";
  return p.name || `#${p.id}`;
}

// ==============================
// 考勤地理围栏
// ==============================

export function useListGeofences(
  options?: Omit<UseQueryOptions<oaservicev1_ListGeofencesResponse, Error>, "queryKey">
) {
  return useQuery({
    queryKey: ["listGeofences"],
    queryFn: () => apiClient.attendanceService.ListGeofences({}),
    ...options,
  });
}

export async function fetchListGeofences() {
  return queryClient.fetchQuery({
    queryKey: ["listGeofences"],
    queryFn: () => apiClient.attendanceService.ListGeofences({}),
    staleTime: 0,
    retry: 0,
  });
}

export function useUpsertGeofence(
  options?: UseMutationOptions<Record<never, never>, Error, oaservicev1_Geofence>
) {
  return useMutation({
    mutationFn: (req) => apiClient.attendanceService.UpsertGeofence(req),
    ...options,
  });
}

export function useDeleteGeofence(
  options?: UseMutationOptions<Record<never, never>, Error, { id: string }>
) {
  return useMutation({
    mutationFn: (req) => apiClient.attendanceService.DeleteGeofence(req),
    ...options,
  });
}

// ==============================
// 考勤 Wi-Fi 指纹白名单
// ==============================

export function useListWifiFingerprints(
  options?: Omit<UseQueryOptions<oaservicev1_ListWifiFingerprintsResponse, Error>, "queryKey">
) {
  return useQuery({
    queryKey: ["listWifiFingerprints"],
    queryFn: () => apiClient.attendanceService.ListWifiFingerprints({}),
    ...options,
  });
}

export async function fetchListWifiFingerprints() {
  return queryClient.fetchQuery({
    queryKey: ["listWifiFingerprints"],
    queryFn: () => apiClient.attendanceService.ListWifiFingerprints({}),
    staleTime: 0,
    retry: 0,
  });
}

export function useUpsertWifiFingerprint(
  options?: UseMutationOptions<Record<never, never>, Error, oaservicev1_WifiFingerprint>
) {
  return useMutation({
    mutationFn: (req) => apiClient.attendanceService.UpsertWifiFingerprint(req),
    ...options,
  });
}

export function useDeleteWifiFingerprint(
  options?: UseMutationOptions<Record<never, never>, Error, { id: string }>
) {
  return useMutation({
    mutationFn: (req) => apiClient.attendanceService.DeleteWifiFingerprint(req),
    ...options,
  });
}

// ==============================
// 发起申请 / 撤回 / 催办 / 退回 / 定义导入导出
// ==============================

export async function fetchApplyForm(code: string, version: number) {
  return queryClient.fetchQuery({
    queryKey: ["applyForm", code, version],
    queryFn: () => apiClient.workflowService.GetApplyForm({ code, version }),
    staleTime: 0,
    retry: 0,
  }) as Promise<oaservicev1_GetApplyFormResponse>;
}

export function useSubmitApply(
  options?: UseMutationOptions<oaservicev1_SubmitApplyResponse, Error, oaservicev1_SubmitApplyRequest>
) {
  return useMutation({
    mutationFn: (req) => apiClient.workflowService.SubmitApply(req),
    ...options,
  });
}

export function useSubmitLeaveApplication(
  options?: UseMutationOptions<
    oaservicev1_SubmitLeaveApplicationResponse,
    Error,
    oaservicev1_SubmitLeaveApplicationRequest
  >
) {
  return useMutation({
    mutationFn: (req) => apiClient.leaveService.SubmitLeaveApplication(req),
    ...options,
  });
}

export function useSubmitExpenseApplication(
  options?: UseMutationOptions<
    oaservicev1_SubmitExpenseApplicationResponse,
    Error,
    oaservicev1_SubmitExpenseApplicationRequest
  >
) {
  return useMutation({
    mutationFn: (req) => apiClient.expenseService.SubmitExpenseApplication(req),
    ...options,
  });
}

export function useSubmitBusinessTripApplication(
  options?: UseMutationOptions<
    oaservicev1_SubmitBusinessTripApplicationResponse,
    Error,
    oaservicev1_SubmitBusinessTripApplicationRequest
  >
) {
  return useMutation({
    mutationFn: (req) => apiClient.businessTripService.SubmitBusinessTripApplication(req),
    ...options,
  });
}

export function useSubmitOvertimeApplication(
  options?: UseMutationOptions<
    oaservicev1_SubmitOvertimeApplicationResponse,
    Error,
    oaservicev1_SubmitOvertimeApplicationRequest
  >
) {
  return useMutation({
    mutationFn: (req) => apiClient.overtimeService.SubmitOvertimeApplication(req),
    ...options,
  });
}

export function useSubmitOutingApplication(
  options?: UseMutationOptions<
    oaservicev1_SubmitOutingApplicationResponse,
    Error,
    oaservicev1_SubmitOutingApplicationRequest
  >
) {
  return useMutation({
    mutationFn: (req) => apiClient.outingService.SubmitOutingApplication(req),
    ...options,
  });
}

export function useSubmitSealApplication(
  options?: UseMutationOptions<
    oaservicev1_SubmitSealApplicationResponse,
    Error,
    oaservicev1_SubmitSealApplicationRequest
  >
) {
  return useMutation({
    mutationFn: (req) => apiClient.sealApplicationService.SubmitSealApplication(req),
    ...options,
  });
}

export function useWithdrawApply(
  options?: UseMutationOptions<Record<never, never>, Error, { instanceId: string }>
) {
  return useMutation({
    mutationFn: (req) => apiClient.workflowService.WithdrawApply({ instanceId: req.instanceId }),
    ...options,
  });
}

export function useRemindTask(
  options?: UseMutationOptions<Record<never, never>, Error, { taskId: string }>
) {
  return useMutation({
    mutationFn: (req) => apiClient.workflowService.RemindTask({ taskId: req.taskId }),
    ...options,
  });
}

export async function fetchReturnableNodes(taskId: string) {
  return queryClient.fetchQuery({
    queryKey: ["returnableNodes", taskId],
    queryFn: () => apiClient.workflowService.ListReturnableNodes({ taskId }),
    staleTime: 0,
    retry: 0,
  }) as Promise<oaservicev1_ListReturnableNodesResponse>;
}

export function useReturnTask(
  options?: UseMutationOptions<Record<never, never>, Error, oaservicev1_ReturnTaskRequest>
) {
  return useMutation({
    mutationFn: (req) => apiClient.workflowService.ReturnTask(req),
    ...options,
  });
}

export async function exportWorkflowDefinition(id: string) {
  return queryClient.fetchQuery({
    queryKey: ["exportWorkflowDefinition", id],
    queryFn: () => apiClient.workflowService.ExportWorkflowDefinition({ id }),
    staleTime: 0,
    retry: 0,
  }) as Promise<oaservicev1_ExportWorkflowDefinitionResponse>;
}

export function useImportWorkflowDefinition(
  options?: UseMutationOptions<oaservicev1_WorkflowDefinition, Error, { content: string }>
) {
  return useMutation({
    mutationFn: (req) => apiClient.workflowService.ImportWorkflowDefinition({ content: req.content }),
    ...options,
  });
}

/** 实例状态 → 展示文案（enum.workflowInstance.instanceStatus）。 */
export function instanceStatusLabel(status?: string): string {
  if (!status) return "-";
  return $t(`enum.workflowInstance.instanceStatus.${status}`);
}
