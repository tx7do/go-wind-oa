<template>
  <ProModal
    v-model:visible="visible"
    :title="editingId ? $t('pages.oa.leave.typeDrawer.editTitle') : $t('pages.oa.leave.typeDrawer.createTitle')"
    :config="{ component: 'drawer', drawer: { size: DRAWER_WIDTH, closeOnClickModal: false } }"
  >
    <ElForm label-width="80px">
      <ElFormItem :label="$t('pages.oa.leave.typeDrawer.fieldCode')">
        <ElInput v-model="form.code" placeholder="ANNUAL / SICK / PERSONAL" />
      </ElFormItem>
      <ElFormItem :label="$t('pages.oa.leave.typeDrawer.fieldName')">
        <ElInput
          v-model="form.name"
          :placeholder="$t('pages.oa.leave.typeDrawer.namePlaceholder')"
        />
      </ElFormItem>
      <ElFormItem :label="$t('pages.oa.leave.typeDrawer.fieldCarryover')">
        <ElInputNumber
          v-model="form.carryoverDays"
          :min="0"
          :precision="1"
          :step="0.5"
          style="width: 100%"
        />
        <div class="carryover-hint">{{ $t('pages.oa.leave.typeDrawer.carryoverHint') }}</div>
      </ElFormItem>
    </ElForm>
    <template #footer>
      <div class="drawer-footer">
        <ElButton @click="handleClose">{{ $t("common.button.cancel") }}</ElButton>
        <ElButton type="primary" :loading="creating" @click="submit">
          {{ editingId ? $t("common.button.save") : $t("pages.oa.leave.typeDrawer.create") }}
        </ElButton>
      </div>
    </template>
  </ProModal>
</template>

<script lang="ts" setup>
import { ElButton, ElForm, ElFormItem, ElInput, ElMessage } from "element-plus";
import { reactive, ref } from "vue";
import ProModal from "@/components/Pro/ProModal/index.vue";
import { useCreateLeaveType, useUpdateLeaveType } from "@/api/composables";
import type { oaservicev1_LeaveType } from "@/api/generated/admin/service/v1";
import { DRAWER_WIDTH } from "@/constants";
import { useOaDrawer } from "../use-oa-drawer";
import { $t } from "@/core/i18n";

const emit = defineEmits(["success"]);

const { visible, open, close } = useOaDrawer();
const creating = ref(false);
const editingId = ref<string>("");
const form = reactive({ code: "", name: "", carryoverDays: 0 });

const onSaved = () => {
  ElMessage.success($t("common.message.success"));
  close();
  emit("success");
};
const onFailed = (err: Error) =>
  ElMessage.error(err.message || $t("common.notification.createFailed"));

const createMutation = useCreateLeaveType({ onSuccess: onSaved, onError: onFailed });
const updateMutation = useUpdateLeaveType({ onSuccess: onSaved, onError: onFailed });

const handleClose = close;

function submit() {
  if (!form.code || !form.name) {
    ElMessage.warning($t("pages.oa.leave.typeDrawer.codeNameRequired"));
    return;
  }
  creating.value = true;
  if (editingId.value) {
    updateMutation.mutate(
      {
        id: editingId.value,
        data: { name: form.name, carryoverDays: form.carryoverDays },
      },
      { onSettled: () => (creating.value = false) }
    );
    return;
  }
  createMutation.mutate(
    { data: { code: form.code, name: form.name, carryoverDays: form.carryoverDays } },
    { onSettled: () => (creating.value = false) }
  );
}

function openForEdit(row: oaservicev1_LeaveType) {
  editingId.value = row.id ?? "";
  form.code = row.code ?? "";
  form.name = row.name ?? "";
  form.carryoverDays = row.carryoverDays ?? 0;
  visible.value = true;
}

defineExpose({
  open: () => {
    editingId.value = "";
    form.code = "";
    form.name = "";
    form.carryoverDays = 0;
    visible.value = true;
  },
  openForEdit,
});
</script>

<style lang="scss" scoped>
.carryover-hint {
  margin-top: 4px;
  font-size: 12px;
  color: var(--el-text-color-secondary);
}
</style>
