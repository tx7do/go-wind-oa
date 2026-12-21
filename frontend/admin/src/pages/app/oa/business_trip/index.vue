<template>
  <div class="app-container h-full flex flex-1 flex-col">
    <div class="status-bar">
      <ElButton type="primary" @click="goApply">
        {{ $t("pages.oa.apply.title") }}
      </ElButton>
    </div>
    <ProPage ref="pageRef" :config="pageConfig">
      <template #tripStatus="scope: any">
        <ElTag :type="workflowInstanceStatusToTag(scope.row.tripStatus)">
          {{ workflowInstanceStatusToName(scope.row.tripStatus) }}
        </ElTag>
      </template>
    </ProPage>
  </div>
</template>

<script lang="ts" setup>
import { ref, computed } from "vue";
import { useRouter } from "vue-router";
import { ElButton, ElTag } from "element-plus";

import ProPage from "@/components/Pro/ProPage/index.vue";
import type { ProPageConfig } from "@/components/Pro/ProPage/types";
import type { oaservicev1_ListBusinessTripApplicationsRequest } from "@/api/generated/admin/service/v1";
import {
  fetchListBusinessTripApplications,
  workflowInstanceStatusOptions,
  workflowInstanceStatusToName,
  workflowInstanceStatusToTag,
} from "@/api/composables";
import { formatDate } from "@/utils/date";
import { $t } from "@/core/i18n";

const pageRef = ref();

// 跳「发起申请」并预选本类流程
const router = useRouter();
function goApply() {
  router.push({ path: "/approval/apply", query: { code: "BUSINESS_TRIP" } });
}

const pageConfig = computed<ProPageConfig>(() => ({
  search: {
    grid: true,
    fields: [
      {
        type: "select",
        label: $t("pages.oa.businessTrip.searchStatus"),
        field: "status",
        attrs: { placeholder: $t("common.placeholder.select"), clearable: true },
        options: workflowInstanceStatusOptions.value,
      },
    ],
  },
  table: {
    listAction: async (query: any) => {
      const req: oaservicev1_ListBusinessTripApplicationsRequest = {
        userId: query.userId ?? 0,
        status: query.status,
        page: query.page,
        pageSize: query.pageSize,
      };
      const result = await fetchListBusinessTripApplications(req);
      return { items: (result as any)?.items ?? [], total: (result as any)?.total ?? 0 };
    },
    toolbar: [],
    toolbarRight: [],
    defaultToolbar: ["refresh", "filter"],
    pagination: true,
    tableAttrs: { border: true, stripe: true },
    columns: [
      { prop: "id", label: "ID", width: 80 },
      { prop: "applicantName", label: $t("pages.oa.businessTrip.colApplicant"), width: 120 },
      {
        prop: "title",
        label: $t("pages.oa.businessTrip.colTitle"),
        minWidth: 160,
        showOverflowTooltip: true,
      },
      {
        prop: "destination",
        label: $t("pages.oa.businessTrip.colDestination"),
        width: 160,
        showOverflowTooltip: true,
      },
      {
        label: $t("pages.oa.businessTrip.colDateRange"),
        minWidth: 200,
        formatter: (row: any) => `${formatDate(row.startDate)} ~ ${formatDate(row.endDate)}`,
      },
      {
        prop: "tripStatus",
        label: $t("pages.oa.businessTrip.colStatus"),
        width: 100,
        slotName: "tripStatus",
      },
      { prop: "instanceId", label: $t("pages.oa.businessTrip.colInstanceId"), width: 100 },
    ],
  },
}));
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
