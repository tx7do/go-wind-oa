<template>
  <ProModal
    v-model:visible="visible"
    :title="$t('pages.oa.delegation.drawer.title')"
    :config="{ component: 'drawer', drawer: { size: DRAWER_WIDTH, closeOnClickModal: false } }"
  >
    <div class="hint">
      {{ $t("pages.oa.delegation.drawer.hint") }}
    </div>
    <ElForm label-width="100px">
      <ElFormItem :label="$t('pages.oa.delegation.drawer.fieldDelegator')">
        <ElSelect
          v-model="form.delegatorUserId"
          filterable
          :placeholder="$t('pages.oa.delegation.drawer.placeholderDelegator')"
          style="width: 320px"
        >
          <ElOption
            v-for="u in users"
            :key="u.id"
            :label="userDisplayName(u)"
            :value="u.id as string"
          />
        </ElSelect>
      </ElFormItem>
      <ElFormItem :label="$t('pages.oa.delegation.drawer.fieldDelegate')">
        <ElSelect
          v-model="form.delegateUserId"
          filterable
          :placeholder="$t('pages.oa.delegation.drawer.placeholderDelegate')"
          style="width: 320px"
        >
          <ElOption
            v-for="u in users"
            :key="u.id"
            :label="userDisplayName(u)"
            :value="u.id as string"
          />
        </ElSelect>
      </ElFormItem>
    </ElForm>
    <template #footer>
      <div class="drawer-footer">
        <ElButton @click="handleClose">{{ $t("common.button.cancel") }}</ElButton>
        <ElButton type="primary" :loading="creating" @click="submit">
          {{ $t("common.button.save") }}
        </ElButton>
      </div>
    </template>
  </ProModal>
</template>

<script lang="ts" setup>
import { ElButton, ElForm, ElFormItem, ElMessage, ElSelect, ElOption } from "element-plus";
import { computed, reactive, ref } from "vue";
import ProModal from "@/components/Pro/ProModal/index.vue";
import { useSetWorkflowDelegation, userDisplayName } from "@/api/composables";
import { DRAWER_WIDTH } from "@/constants";
import type { identityservicev1_User } from "@/api/generated/admin/service/v1";
import { $t } from "@/core/i18n";
import { useOaDrawer } from "../use-oa-drawer";

const emit = defineEmits(["success"]);

// 复用列表页已拉取的全量用户（姓名映射本就需要），避免进页时重复请求
const props = defineProps<{
  users?: identityservicev1_User[];
}>();

const { visible, open, close } = useOaDrawer(() => {
  form.delegatorUserId = "";
  form.delegateUserId = "";
});
const creating = ref(false);
const form = reactive({ delegatorUserId: "", delegateUserId: "" });
const users = computed(() => props.users ?? []);

const createMutation = useSetWorkflowDelegation({
  onSuccess: () => {
    ElMessage.success($t("common.notification.saveSuccess"));
    close();
    emit("success");
  },
  onError: (err: Error) => ElMessage.error(err.message || $t("common.notification.saveFailed")),
});

const handleClose = close;

function submit() {
  if (!form.delegatorUserId || !form.delegateUserId) {
    ElMessage.warning($t("pages.oa.delegation.drawer.selectRequired"));
    return;
  }
  if (form.delegatorUserId === form.delegateUserId) {
    ElMessage.warning($t("pages.oa.delegation.drawer.sameRequired"));
    return;
  }
  creating.value = true;
  createMutation.mutate(
    {
      data: {
        delegatorUserId: form.delegatorUserId,
        delegateUserId: form.delegateUserId,
      },
    },
    { onSettled: () => (creating.value = false) }
  );
}

defineExpose({ open });
</script>

<style lang="scss" scoped>
.hint {
  font-size: 12px;
  color: var(--el-text-color-secondary);
  margin-bottom: 16px;
}
</style>
