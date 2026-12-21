<template>
  <div class="app-container">
    <ElCard shadow="never">
      <template #header>
        <div class="card-header">
          <span>{{ $t("pages.oa.apply.title") }}</span>
          <ElSelect
            v-model="selectedKey"
            filterable
            :placeholder="$t('pages.oa.apply.placeholderSelectDefinition')"
            :loading="definitionsLoading"
            style="min-width: 320px"
          >
            <ElOption
              v-for="d in enabledDefinitions"
              :key="`${d.code}#${d.version}`"
              :label="definitionLabel(d)"
              :value="`${d.code}#${d.version}`"
            />
          </ElSelect>
        </div>
      </template>

      <!-- 请假：业务表单（业务单据 + 额度扣减链路） -->
      <ElForm
        v-if="branch === 'LEAVE'"
        :model="leaveForm"
        label-width="120px"
        style="max-width: 640px"
      >
        <ElFormItem :label="$t('pages.oa.apply.leaveType')" required>
          <ElSelect
            v-model="leaveForm.leaveTypeId"
            :placeholder="$t('pages.oa.apply.placeholderSelectLeaveType')"
            :loading="leaveTypesLoading"
            style="width: 100%"
          >
            <ElOption
              v-for="t in leaveTypes"
              :key="t.id"
              :label="t.name ?? `#${t.id}`"
              :value="t.id as string"
            />
          </ElSelect>
        </ElFormItem>
        <ElFormItem :label="$t('pages.oa.apply.dateRange')" required>
          <ElDatePicker
            v-model="leaveForm.startDate"
            type="date"
            value-format="YYYY-MM-DD"
            :placeholder="$t('pages.oa.apply.startDate')"
            style="width: 46%"
          />
          <span class="range-sep">~</span>
          <ElDatePicker
            v-model="leaveForm.endDate"
            type="date"
            value-format="YYYY-MM-DD"
            :placeholder="$t('pages.oa.apply.endDate')"
            style="width: 46%"
          />
        </ElFormItem>
        <ElFormItem :label="$t('pages.oa.apply.halfDay')">
          <ElSelect v-model="leaveForm.startHalf" style="width: 46%">
            <ElOption :label="$t('enum.leave.halfOfDay.AM')" value="AM" />
            <ElOption :label="$t('enum.leave.halfOfDay.PM')" value="PM" />
          </ElSelect>
          <span class="range-sep">~</span>
          <ElSelect v-model="leaveForm.endHalf" style="width: 46%">
            <ElOption :label="$t('enum.leave.halfOfDay.AM')" value="AM" />
            <ElOption :label="$t('enum.leave.halfOfDay.PM')" value="PM" />
          </ElSelect>
        </ElFormItem>
        <ElFormItem :label="$t('pages.oa.apply.reason')" required>
          <ElInput v-model="leaveForm.reason" type="textarea" :rows="4" />
        </ElFormItem>
        <ElFormItem>
          <ElButton type="primary" :loading="submitting" @click="submitLeave">
            {{ $t("pages.oa.apply.submit") }}
          </ElButton>
        </ElFormItem>
      </ElForm>

      <!-- 报销：多行明细 -->
      <ElForm v-else-if="branch === 'EXPENSE'" :model="expenseForm" label-width="120px" style="max-width: 720px">
        <ElFormItem :label="$t('pages.oa.apply.fieldTitle')" required>
          <ElInput v-model="expenseForm.title" :placeholder="$t('pages.oa.apply.phTitle')" />
        </ElFormItem>
        <ElFormItem
          v-for="(item, idx) in expenseForm.items"
          :key="idx"
          :label="$t('pages.oa.apply.expenseItem') + (idx + 1)"
          required
        >
          <div class="expense-row">
            <ElInput
              v-model="item.category"
              :placeholder="$t('pages.oa.apply.fieldCategory')"
              style="width: 160px"
            />
            <ElInputNumber
              v-model="item.amount"
              :min="0.01"
              :precision="2"
              :placeholder="$t('pages.oa.apply.fieldAmount')"
              style="width: 150px"
            />
            <ElDatePicker
              v-model="item.expenseDate"
              type="date"
              value-format="YYYY-MM-DD"
              :placeholder="$t('pages.oa.apply.fieldExpenseDate')"
              style="width: 150px"
            />
            <ElInput v-model="item.description" :placeholder="$t('pages.oa.apply.fieldItemDesc')" style="flex: 1" />
            <ElButton
              size="small"
              :type="item.invoiceFileId ? 'success' : 'default'"
              plain
              :loading="uploadingIdx === idx"
              @click="pickInvoice(idx)"
            >
              {{ item.invoiceFileId ? $t("pages.oa.apply.invoiceAttached") : $t("pages.oa.apply.attachInvoice") }}
            </ElButton>
            <ElButton
              v-if="expenseForm.items.length > 1"
              size="small"
              type="danger"
              plain
              @click="expenseForm.items.splice(idx, 1)"
            >
              {{ $t("pages.oa.apply.removeItem") }}
            </ElButton>
          </div>
        </ElFormItem>
        <ElFormItem>
          <ElButton size="small" plain @click="expenseForm.items.push(newExpenseItem())">
            {{ $t("pages.oa.apply.addItem") }}
          </ElButton>
        </ElFormItem>
        <ElFormItem>
          <ElButton type="primary" :loading="submitting" @click="submitExpense">
            {{ $t("pages.oa.apply.submit") }}
          </ElButton>
        </ElFormItem>
      </ElForm>

      <!-- 出差 -->
      <ElForm v-else-if="branch === 'BUSINESS_TRIP'" :model="tripForm" label-width="120px" style="max-width: 640px">
        <ElFormItem :label="$t('pages.oa.apply.fieldTitle')" required>
          <ElInput v-model="tripForm.title" :placeholder="$t('pages.oa.apply.phTitle')" />
        </ElFormItem>
        <ElFormItem :label="$t('pages.oa.apply.fieldDestination')" required>
          <ElInput v-model="tripForm.destination" />
        </ElFormItem>
        <ElFormItem :label="$t('pages.oa.apply.dateRange')" required>
          <ElDatePicker
            v-model="tripForm.startDate"
            type="date"
            value-format="YYYY-MM-DD"
            :placeholder="$t('pages.oa.apply.startDate')"
            style="width: 46%"
          />
          <span class="range-sep">~</span>
          <ElDatePicker
            v-model="tripForm.endDate"
            type="date"
            value-format="YYYY-MM-DD"
            :placeholder="$t('pages.oa.apply.endDate')"
            style="width: 46%"
          />
        </ElFormItem>
        <ElFormItem :label="$t('pages.oa.apply.fieldItinerary')" required>
          <ElInput v-model="tripForm.itinerary" type="textarea" :rows="4" />
        </ElFormItem>
        <ElFormItem>
          <ElButton type="primary" :loading="submitting" @click="submitTrip">
            {{ $t("pages.oa.apply.submit") }}
          </ElButton>
        </ElFormItem>
      </ElForm>

      <!-- 加班 -->
      <ElForm v-else-if="branch === 'OVERTIME'" :model="overtimeForm" label-width="120px" style="max-width: 640px">
        <ElFormItem :label="$t('pages.oa.apply.timeRange')" required>
          <ElDatePicker
            v-model="overtimeForm.startTime"
            type="datetime"
            value-format="YYYY-MM-DDTHH:mm:ss"
            :placeholder="$t('pages.oa.apply.fieldStartTime')"
            style="width: 46%"
          />
          <span class="range-sep">~</span>
          <ElDatePicker
            v-model="overtimeForm.endTime"
            type="datetime"
            value-format="YYYY-MM-DDTHH:mm:ss"
            :placeholder="$t('pages.oa.apply.fieldEndTime')"
            style="width: 46%"
          />
        </ElFormItem>
        <ElFormItem :label="$t('pages.oa.apply.fieldCompensation')" required>
          <ElSelect v-model="overtimeForm.compensationType" style="width: 100%">
            <ElOption :label="$t('enum.overtime.compensationType.COMP_LEAVE')" value="COMP_LEAVE" />
            <ElOption :label="$t('enum.overtime.compensationType.OVERTIME_PAY')" value="OVERTIME_PAY" />
          </ElSelect>
        </ElFormItem>
        <ElFormItem :label="$t('pages.oa.apply.reason')" required>
          <ElInput v-model="overtimeForm.reason" type="textarea" :rows="4" />
        </ElFormItem>
        <ElFormItem>
          <ElButton type="primary" :loading="submitting" @click="submitOvertime">
            {{ $t("pages.oa.apply.submit") }}
          </ElButton>
        </ElFormItem>
      </ElForm>

      <!-- 外出 -->
      <ElForm v-else-if="branch === 'OUTING'" :model="outingForm" label-width="120px" style="max-width: 640px">
        <ElFormItem :label="$t('pages.oa.apply.fieldDestination')" required>
          <ElInput v-model="outingForm.destination" />
        </ElFormItem>
        <ElFormItem :label="$t('pages.oa.apply.timeRange')" required>
          <ElDatePicker
            v-model="outingForm.startTime"
            type="datetime"
            value-format="YYYY-MM-DDTHH:mm:ss"
            :placeholder="$t('pages.oa.apply.fieldStartTime')"
            style="width: 46%"
          />
          <span class="range-sep">~</span>
          <ElDatePicker
            v-model="outingForm.endTime"
            type="datetime"
            value-format="YYYY-MM-DDTHH:mm:ss"
            :placeholder="$t('pages.oa.apply.fieldEndTime')"
            style="width: 46%"
          />
        </ElFormItem>
        <ElFormItem :label="$t('pages.oa.apply.reason')" required>
          <ElInput v-model="outingForm.reason" type="textarea" :rows="4" />
        </ElFormItem>
        <ElFormItem>
          <ElButton type="primary" :loading="submitting" @click="submitOuting">
            {{ $t("pages.oa.apply.submit") }}
          </ElButton>
        </ElFormItem>
      </ElForm>

      <!-- 用印 -->
      <ElForm v-else-if="branch === 'SEAL_APPLICATION'" :model="sealForm" label-width="120px" style="max-width: 640px">
        <ElFormItem :label="$t('pages.oa.apply.fieldPurpose')" required>
          <ElInput v-model="sealForm.purpose" type="textarea" :rows="3" />
        </ElFormItem>
        <ElFormItem :label="$t('pages.oa.apply.fieldSealType')" required>
          <ElSelect v-model="sealForm.sealType" style="width: 100%">
            <ElOption :label="$t('enum.sealApplication.sealType.OFFICIAL_SEAL')" value="OFFICIAL_SEAL" />
            <ElOption :label="$t('enum.sealApplication.sealType.CONTRACT_SEAL')" value="CONTRACT_SEAL" />
            <ElOption :label="$t('enum.sealApplication.sealType.FINANCE_SEAL')" value="FINANCE_SEAL" />
            <ElOption :label="$t('enum.sealApplication.sealType.LEGAL_SEAL')" value="LEGAL_SEAL" />
          </ElSelect>
        </ElFormItem>
        <ElFormItem :label="$t('pages.oa.apply.fieldFileCount')" required>
          <ElInputNumber v-model="sealForm.fileCount" :min="1" style="width: 100%" />
        </ElFormItem>
        <ElFormItem :label="$t('pages.oa.apply.fieldRecipient')" required>
          <ElInput v-model="sealForm.recipient" />
        </ElFormItem>
        <ElFormItem>
          <ElButton type="primary" :loading="submitting" @click="submitSeal">
            {{ $t("pages.oa.apply.submit") }}
          </ElButton>
        </ElFormItem>
      </ElForm>

      <!-- 通用：按流程定义的 form_schema 动态渲染 -->
      <ElForm
        v-else-if="formFields.length"
        :model="genericForm"
        label-width="120px"
        style="max-width: 640px"
      >
        <ElFormItem
          v-for="f in formFields"
          :key="f.key"
          :label="f.label || f.key"
          :required="!!f.required"
        >
          <ElInput
            v-if="(f.type || 'text') === 'text'"
            v-model="genericForm[f.key]"
          />
          <ElInput v-else-if="f.type === 'textarea'" v-model="genericForm[f.key]" type="textarea" :rows="4" />
          <ElInputNumber v-else-if="f.type === 'number'" v-model="genericForm[f.key]" style="width: 100%" />
          <ElDatePicker
            v-else-if="f.type === 'date'"
            v-model="genericForm[f.key]"
            type="date"
            value-format="YYYY-MM-DD"
            style="width: 100%"
          />
          <ElSelect v-else-if="f.type === 'select'" v-model="genericForm[f.key]" style="width: 100%">
            <ElOption
              v-for="opt in selectOptions(f.options)"
              :key="String(opt)"
              :label="String(opt)"
              :value="opt"
            />
          </ElSelect>
          <ElInput v-else v-model="genericForm[f.key]" />
        </ElFormItem>
        <ElFormItem>
          <ElButton type="primary" :loading="submitting" @click="submitGeneric">
            {{ $t("pages.oa.apply.submit") }}
          </ElButton>
        </ElFormItem>
      </ElForm>

      <ElEmpty v-else :description="$t('pages.oa.apply.emptyHint')" />

      <!-- 报销发票凭证选择器（按明细行回填 invoiceFileId） -->
      <input
        ref="invoiceInputRef"
        type="file"
        accept="image/*,.pdf"
        style="display: none"
        @change="handleInvoiceChosen"
      />
    </ElCard>
  </div>
</template>

<script lang="ts" setup>
import { computed, onMounted, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import {
  ElButton,
  ElCard,
  ElDatePicker,
  ElEmpty,
  ElForm,
  ElFormItem,
  ElInput,
  ElInputNumber,
  ElMessage,
  ElOption,
  ElSelect,
} from "element-plus";

import {
  fetchApplyForm,
  fetchListLeaveTypes,
  fetchListWorkflowDefinitions,
  useSubmitApply,
  useUploadFile,
  useSubmitBusinessTripApplication,
  useSubmitExpenseApplication,
  useSubmitLeaveApplication,
  useSubmitOvertimeApplication,
  useSubmitOutingApplication,
  useSubmitSealApplication,
} from "@/api/composables";
import type {
  oaservicev1_ExpenseItem,
  oaservicev1_LeaveType,
  oaservicev1_WorkflowDefinition,
} from "@/api/generated/admin/service/v1";
import { PaginationQuery } from "@/core/transport/rest";
import { $t } from "@/core/i18n";

interface FormField {
  key: string;
  label?: string;
  type?: string;
  required?: boolean;
  options?: unknown;
}

// 有业务表单的定义码：命中则走业务链路（建业务单据 + 挂流程），否则 form_schema 动态表单
type BusinessBranch =
  | "LEAVE"
  | "EXPENSE"
  | "BUSINESS_TRIP"
  | "OVERTIME"
  | "OUTING"
  | "SEAL_APPLICATION";

const route = useRoute();
const router = useRouter();

const definitions = ref<oaservicev1_WorkflowDefinition[]>([]);
const definitionsLoading = ref(false);
const selectedKey = ref("");

const leaveTypes = ref<oaservicev1_LeaveType[]>([]);
const leaveTypesLoading = ref(false);

const leaveForm = ref({
  leaveTypeId: "",
  startDate: "",
  endDate: "",
  startHalf: "AM",
  endHalf: "PM",
  reason: "",
});

function newExpenseItem(): oaservicev1_ExpenseItem {
  return { category: "", amount: undefined, expenseDate: undefined, description: "" };
}
const expenseForm = ref<{ title: string; items: oaservicev1_ExpenseItem[] }>({
  title: "",
  items: [newExpenseItem()],
});
const tripForm = ref({ title: "", destination: "", startDate: "", endDate: "", itinerary: "" });
const overtimeForm = ref<{ reason: string; startTime: string; endTime: string; compensationType: string }>({
  reason: "",
  startTime: "",
  endTime: "",
  compensationType: "COMP_LEAVE",
});
const outingForm = ref({ reason: "", destination: "", startTime: "", endTime: "" });
const sealForm = ref<{ purpose: string; sealType: string; fileCount: number; recipient: string }>({
  purpose: "",
  sealType: "OFFICIAL_SEAL",
  fileCount: 1,
  recipient: "",
});
const genericForm = ref<Record<string, any>>({});
const formFields = ref<FormField[]>([]);
const submitting = ref(false);

const enabledDefinitions = computed(() =>
  definitions.value.filter((d) => d.definitionStatus === "ENABLED")
);

const selectedDef = computed(() =>
  enabledDefinitions.value.find((d) => `${d.code}#${d.version}` === selectedKey.value)
);

const branch = computed<BusinessBranch | null>(() => {
  const code = selectedDef.value?.code;
  if (
    code === "LEAVE" ||
    code === "EXPENSE" ||
    code === "BUSINESS_TRIP" ||
    code === "OVERTIME" ||
    code === "OUTING" ||
    code === "SEAL_APPLICATION"
  ) {
    return code;
  }
  return null;
});

// 六类提交共用成功/失败处理
const onMutateError = (err: Error) => {
  submitting.value = false;
  ElMessage.error(err.message || $t("common.message.operationFailed"));
};
const submitApplyMutation = useSubmitApply({ onSuccess: () => onSubmitSuccess(), onError: onMutateError });
const submitLeaveMutation = useSubmitLeaveApplication({ onSuccess: () => onSubmitSuccess(), onError: onMutateError });
const submitExpenseMutation = useSubmitExpenseApplication({ onSuccess: () => onSubmitSuccess(), onError: onMutateError });
const submitTripMutation = useSubmitBusinessTripApplication({ onSuccess: () => onSubmitSuccess(), onError: onMutateError });
const submitOvertimeMutation = useSubmitOvertimeApplication({ onSuccess: () => onSubmitSuccess(), onError: onMutateError });
const submitOutingMutation = useSubmitOutingApplication({ onSuccess: () => onSubmitSuccess(), onError: onMutateError });
const submitSealMutation = useSubmitSealApplication({ onSuccess: () => onSubmitSuccess(), onError: onMutateError });

// ---------- 报销发票凭证上传（per 明细行） ----------
const invoiceInputRef = ref<HTMLInputElement>();
const uploadingIdx = ref<number>(-1);
let invoiceTargetIdx = -1;
const uploadInvoiceMutation = useUploadFile();

function pickInvoice(idx: number) {
  invoiceTargetIdx = idx;
  invoiceInputRef.value?.click();
}

async function handleInvoiceChosen(e: Event) {
  const input = e.target as HTMLInputElement;
  const file = input.files?.[0];
  input.value = "";
  if (!file || invoiceTargetIdx < 0) return;
  uploadingIdx.value = invoiceTargetIdx;
  try {
    const resp = await uploadInvoiceMutation.mutateAsync({
      bucketName: "images",
      fileDirectory: "invoices",
      file,
      method: "post",
    });
    if (resp?.fileId) {
      expenseForm.value.items[invoiceTargetIdx].invoiceFileId = resp.fileId;
      ElMessage.success($t("pages.oa.apply.invoiceAttached"));
    } else {
      ElMessage.error($t("common.message.operationFailed"));
    }
  } catch (err) {
    ElMessage.error((err as Error)?.message || $t("common.message.operationFailed"));
  } finally {
    uploadingIdx.value = -1;
    invoiceTargetIdx = -1;
  }
}

function definitionLabel(d: oaservicev1_WorkflowDefinition): string {
  return `${d.code ?? "-"} v${d.version ?? "-"}`;
}

function selectOptions(raw: unknown): string[] {
  if (Array.isArray(raw)) return raw.map((v) => String(v));
  if (typeof raw === "string") {
    try {
      const parsed = JSON.parse(raw);
      if (Array.isArray(parsed)) return parsed.map((v) => String(v));
    } catch {
      /* 逗号分隔兜底 */
    }
    return raw.split(",").map((s) => s.trim()).filter(Boolean);
  }
  return [];
}

function dayTs(v: string): string {
  return `${v}T00:00:00Z`;
}

function datetimeTs(v: string): string {
  // value-format 已含 T 分隔的本地时间，补 UTC 标记满足 protojson RFC3339
  return v.endsWith("Z") ? v : `${v}Z`;
}

function onSubmitSuccess() {
  submitting.value = false;
  ElMessage.success($t("pages.oa.apply.submitSuccess"));
  router.push({ path: "/approval/center", query: { listType: "SUBMITTED" } });
}

function requireMissing(missing: string | null): boolean {
  if (missing) {
    ElMessage.warning($t("pages.oa.apply.requiredMissing", { field: missing }));
    return true;
  }
  return false;
}

onMounted(async () => {
  definitionsLoading.value = true;
  try {
    const resp = await fetchListWorkflowDefinitions(
      new PaginationQuery({ page: 1, pageSize: 200 } as any)
    );
    definitions.value = (resp as any)?.items ?? [];
  } catch {
    definitions.value = [];
  } finally {
    definitionsLoading.value = false;
  }
  // 支持从业务列表页带 ?code= 跳入，预选流程
  const preselect = route.query.code as string | undefined;
  if (preselect) {
    const match = enabledDefinitions.value.find((d) => d.code === preselect);
    if (match) selectedKey.value = `${match.code}#${match.version}`;
  }

  leaveTypesLoading.value = true;
  try {
    const resp = await fetchListLeaveTypes(new PaginationQuery({ page: 1, pageSize: 200 } as any));
    leaveTypes.value = (resp as any)?.items ?? [];
  } catch {
    leaveTypes.value = [];
  } finally {
    leaveTypesLoading.value = false;
  }
});

watch(selectedKey, async () => {
  genericForm.value = {};
  formFields.value = [];
  leaveForm.value = { leaveTypeId: "", startDate: "", endDate: "", startHalf: "AM", endHalf: "PM", reason: "" };
  expenseForm.value = { title: "", items: [newExpenseItem()] };
  tripForm.value = { title: "", destination: "", startDate: "", endDate: "", itinerary: "" };
  overtimeForm.value = { reason: "", startTime: "", endTime: "", compensationType: "COMP_LEAVE" };
  outingForm.value = { reason: "", destination: "", startTime: "", endTime: "" };
  sealForm.value = { purpose: "", sealType: "OFFICIAL_SEAL", fileCount: 1, recipient: "" };
  const def = selectedDef.value;
  if (!def || branch.value) return; // 业务表单分支不取 form_schema
  try {
    const resp = await fetchApplyForm(def.code ?? "", def.version ?? 0);
    const schema = resp.formSchema ?? "";
    if (schema) {
      const parsed = JSON.parse(schema);
      formFields.value = Array.isArray(parsed) ? (parsed as FormField[]) : [];
    }
  } catch {
    formFields.value = [];
  }
});

// ---------- 各分支校验 + 提交 ----------

function validateGeneric(): string | null {
  for (const f of formFields.value) {
    if (
      f.required &&
      (genericForm.value[f.key] === undefined || genericForm.value[f.key] === null || genericForm.value[f.key] === "")
    ) {
      return f.label || f.key;
    }
  }
  return null;
}

async function submitGeneric() {
  const def = selectedDef.value;
  if (!def) return;
  if (requireMissing(validateGeneric())) return;
  submitting.value = true;
  submitApplyMutation.mutate({
    code: def.code ?? "",
    version: def.version ?? 0,
    formData: JSON.stringify(genericForm.value),
  });
}

function validateLeave(): string | null {
  if (!leaveForm.value.leaveTypeId) return $t("pages.oa.apply.leaveType");
  if (!leaveForm.value.startDate || !leaveForm.value.endDate) return $t("pages.oa.apply.dateRange");
  if (!leaveForm.value.reason.trim()) return $t("pages.oa.apply.reason");
  return null;
}

async function submitLeave() {
  if (requireMissing(validateLeave())) return;
  submitting.value = true;
  submitLeaveMutation.mutate({
    leaveTypeId: leaveForm.value.leaveTypeId,
    startDate: dayTs(leaveForm.value.startDate),
    endDate: dayTs(leaveForm.value.endDate),
    startHalf: leaveForm.value.startHalf as "AM" | "PM",
    endHalf: leaveForm.value.endHalf as "AM" | "PM",
    reason: leaveForm.value.reason.trim(),
  });
}

function validateExpense(): string | null {
  if (!expenseForm.value.title.trim()) return $t("pages.oa.apply.fieldTitle");
  for (let i = 0; i < expenseForm.value.items.length; i++) {
    const it = expenseForm.value.items[i];
    if (!it.category?.trim()) return `${$t("pages.oa.apply.fieldCategory")} #${i + 1}`;
    if (!it.amount || it.amount <= 0) return `${$t("pages.oa.apply.fieldAmount")} #${i + 1}`;
    if (!it.expenseDate) return `${$t("pages.oa.apply.fieldExpenseDate")} #${i + 1}`;
  }
  return null;
}

async function submitExpense() {
  if (requireMissing(validateExpense())) return;
  submitting.value = true;
  submitExpenseMutation.mutate({
    title: expenseForm.value.title.trim(),
    items: expenseForm.value.items.map((it) => ({
      category: it.category?.trim(),
      amount: it.amount,
      expenseDate: it.expenseDate ? dayTs(it.expenseDate) : undefined,
      description: it.description?.trim() || undefined,
    })),
  });
}

function validateTrip(): string | null {
  if (!tripForm.value.title.trim()) return $t("pages.oa.apply.fieldTitle");
  if (!tripForm.value.destination.trim()) return $t("pages.oa.apply.fieldDestination");
  if (!tripForm.value.startDate || !tripForm.value.endDate) return $t("pages.oa.apply.dateRange");
  if (!tripForm.value.itinerary.trim()) return $t("pages.oa.apply.fieldItinerary");
  return null;
}

async function submitTrip() {
  if (requireMissing(validateTrip())) return;
  submitting.value = true;
  submitTripMutation.mutate({
    title: tripForm.value.title.trim(),
    destination: tripForm.value.destination.trim(),
    startDate: dayTs(tripForm.value.startDate),
    endDate: dayTs(tripForm.value.endDate),
    itinerary: tripForm.value.itinerary.trim(),
  });
}

function validateOvertime(): string | null {
  if (!overtimeForm.value.startTime || !overtimeForm.value.endTime) return $t("pages.oa.apply.timeRange");
  if (!overtimeForm.value.reason.trim()) return $t("pages.oa.apply.reason");
  return null;
}

async function submitOvertime() {
  if (requireMissing(validateOvertime())) return;
  submitting.value = true;
  submitOvertimeMutation.mutate({
    reason: overtimeForm.value.reason.trim(),
    startTime: datetimeTs(overtimeForm.value.startTime),
    endTime: datetimeTs(overtimeForm.value.endTime),
    compensationType: overtimeForm.value.compensationType as "COMP_LEAVE" | "OVERTIME_PAY",
  });
}

function validateOuting(): string | null {
  if (!outingForm.value.destination.trim()) return $t("pages.oa.apply.fieldDestination");
  if (!outingForm.value.startTime || !outingForm.value.endTime) return $t("pages.oa.apply.timeRange");
  if (!outingForm.value.reason.trim()) return $t("pages.oa.apply.reason");
  return null;
}

async function submitOuting() {
  if (requireMissing(validateOuting())) return;
  submitting.value = true;
  submitOutingMutation.mutate({
    reason: outingForm.value.reason.trim(),
    destination: outingForm.value.destination.trim(),
    startTime: datetimeTs(outingForm.value.startTime),
    endTime: datetimeTs(outingForm.value.endTime),
  });
}

function validateSeal(): string | null {
  if (!sealForm.value.purpose.trim()) return $t("pages.oa.apply.fieldPurpose");
  if (!sealForm.value.recipient.trim()) return $t("pages.oa.apply.fieldRecipient");
  return null;
}

async function submitSeal() {
  if (requireMissing(validateSeal())) return;
  submitting.value = true;
  submitSealMutation.mutate({
    purpose: sealForm.value.purpose.trim(),
    sealType: sealForm.value.sealType as "OFFICIAL_SEAL" | "CONTRACT_SEAL" | "FINANCE_SEAL" | "LEGAL_SEAL",
    fileCount: sealForm.value.fileCount,
    recipient: sealForm.value.recipient.trim(),
  });
}
</script>

<style lang="scss" scoped>
.app-container {
  padding: 20px;
}
.card-header {
  display: flex;
  align-items: center;
  gap: 16px;
}
.range-sep {
  margin: 0 8px;
}
.expense-row {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
}
</style>
