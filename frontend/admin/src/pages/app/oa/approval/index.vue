<template>
  <div class="app-container h-full flex flex-1 flex-col">
    <div class="status-bar">
      <ElRadioGroup v-model="currentListType" @change="onListTypeChange">
        <ElRadioButton value="PENDING">{{ $t("pages.oa.approval.tabPending") }}</ElRadioButton>
        <ElRadioButton value="DONE">{{ $t("pages.oa.approval.tabDone") }}</ElRadioButton>
        <ElRadioButton value="SUBMITTED">{{ $t("pages.oa.approval.tabSubmitted") }}</ElRadioButton>
      </ElRadioGroup>
    </div>
    <ProPage ref="pageRef" :config="pageConfig">
      <template #status="scope: any">
        <ElTag v-if="currentListType === 'PENDING'" type="warning" size="small">
          {{ $t("pages.oa.approval.pendingTag") }}
        </ElTag>
        <template v-else-if="currentListType === 'SUBMITTED'">
          <ElTag :type="submittedTagType(scope.row.instanceStatus)" size="small">
            {{ instanceStatusLabel(scope.row.instanceStatus) }}
          </ElTag>
        </template>
        <template v-else-if="scope.row.auditAction">
          {{ auditActionLabel(scope.row.auditAction) }}
        </template>
        <template v-else>{{ scope.row.statusLabel }}</template>
      </template>
      <template #operation="scope: any">
        <template v-if="currentListType === 'PENDING' && scope.row.taskId">
          <ElButton size="small" type="primary" link @click="openDetail(scope.row.taskId)">
            {{ $t("pages.oa.approval.approve") }}
          </ElButton>
          <ElButton size="small" type="warning" link @click="doRemind(scope.row.taskId)">
            {{ $t("pages.oa.approval.remind") }}
          </ElButton>
        </template>
        <ElButton
          v-else-if="currentListType === 'SUBMITTED' && scope.row.instanceStatus === 'PENDING'"
          size="small"
          type="danger"
          plain
          @click="doWithdraw(scope.row.instanceId)"
        >
          {{ $t("pages.oa.approval.withdraw") }}
        </ElButton>
      </template>
    </ProPage>

    <ApprovalDetailDrawer ref="drawerRef" @success="onDrawerSuccess" />
  </div>
</template>

<script lang="ts" setup>
import { ref, computed } from "vue";
import { useRoute } from "vue-router";
import { ElButton, ElMessage, ElMessageBox, ElRadioButton, ElRadioGroup, ElTag } from "element-plus";

import ProPage from "@/components/Pro/ProPage/index.vue";
import type { ProPageConfig } from "@/components/Pro/ProPage/types";
import ApprovalDetailDrawer from "./detail-drawer.vue";
import {
  auditActionLabel,
  fetchMyTasks,
  instanceStatusLabel,
  useRemindTask,
  useWithdrawApply,
} from "@/api/composables";
import type { oaservicev1_ListType } from "@/api/generated/admin/service/v1";
import { formatDateTime } from "@/utils/date";
import { $t } from "@/core/i18n";

const route = useRoute();
const pageRef = ref();
const drawerRef = ref();

// 支持从「发起申请」提交成功后带 ?listType=SUBMITTED 跳入，直接落在我的申请页签
const INITIAL_LIST_TYPES: oaservicev1_ListType[] = ["PENDING", "DONE", "SUBMITTED"];
const initialListType = INITIAL_LIST_TYPES.includes(route.query.listType as oaservicev1_ListType)
  ? (route.query.listType as oaservicev1_ListType)
  : "PENDING";
const currentListType = ref<oaservicev1_ListType>(initialListType);

const remindMutation = useRemindTask({
  onSuccess: () => ElMessage.success($t("common.message.success")),
  onError: (err: Error) => ElMessage.error(err.message || $t("common.message.operationFailed")),
});

const withdrawMutation = useWithdrawApply({
  onSuccess: () => {
    ElMessage.success($t("common.message.success"));
    pageRef.value?.refresh();
  },
  onError: (err: Error) => ElMessage.error(err.message || $t("common.message.operationFailed")),
});

// 进行中→warning，终态→success/info
function submittedTagType(status?: string): "warning" | "success" | "info" {
  if (status === "PENDING") return "warning";
  if (status === "APPROVED") return "success";
  return "info";
}

async function doRemind(taskId: string) {
  try {
    await ElMessageBox.confirm($t("pages.oa.approval.remindConfirm"), $t("pages.oa.approval.remind"), {
      type: "warning",
    });
  } catch {
    return;
  }
  remindMutation.mutate({ taskId });
}

async function doWithdraw(instanceId: string) {
  try {
    await ElMessageBox.confirm($t("pages.oa.approval.withdrawConfirm"), $t("pages.oa.approval.withdraw"), {
      type: "warning",
    });
  } catch {
    return;
  }
  withdrawMutation.mutate({ instanceId });
}

const pageConfig = computed<ProPageConfig>(() => ({
  table: {
    listAction: async (query: any) => {
      const result = await fetchMyTasks(currentListType.value, query.page, query.pageSize);
      return { items: (result as any)?.items ?? [], total: (result as any)?.total ?? 0 };
    },
    toolbar: [],
    toolbarRight: [],
    defaultToolbar: ["refresh", "filter"],
    pagination: true,
    tableAttrs: { border: true, stripe: true },
    columns: [
      { prop: "instanceId", label: $t("pages.oa.approval.colInstanceId"), width: 100 },
      {
        prop: "statusLabel",
        label: $t("pages.oa.approval.colStatus"),
        width: 140,
        slotName: "status",
      },
      {
        prop: "createdAt",
        label: $t("pages.oa.approval.colTime"),
        width: 200,
        formatter: (row: any) => formatDateTime(row.createdAt),
      },
      {
        prop: "operation",
        label: $t("pages.oa.approval.colOperation"),
        width: 160,
        slotName: "operation",
      },
    ],
  },
}));

function onListTypeChange() {
  pageRef.value?.refresh();
}

function openDetail(taskId: string) {
  drawerRef.value?.open(taskId);
}

function onDrawerSuccess() {
  pageRef.value?.refresh();
}
</script>

<style lang="scss" scoped>
.app-container {
  padding: 20px;
  width: 100%;
  min-width: 0;
  flex-shrink: 0;
}
.status-bar {
  padding: 12px 16px;
}
</style>
