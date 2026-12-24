<script setup>
import { computed, ref } from "vue";
import { downloadMachineIdTemplate } from "../../utils/machineIdImportExcel";
import { useCollapsiblePanel } from "../../composables/useCollapsiblePanel";

const { open, toggle } = useCollapsiblePanel("machineIdImport", false);

const props = defineProps({
  isAdmin: {
    type: Boolean,
    default: false,
  },
  templateRows: {
    type: Array,
    default: () => [],
  },
  importing: {
    type: Boolean,
    default: false,
  },
  importInputKey: {
    type: Number,
    default: 0,
  },
  importFileName: {
    type: String,
    default: "",
  },
  importPreviewRows: {
    type: Array,
    default: () => [],
  },
  importStats: {
    type: Object,
    default: () => ({
      totalExcelRows: 0,
      readyRows: 0,
      skippedEmpty: 0,
      skippedDuplicate: 0,
      skippedInvalid: 0,
    }),
  },
  importErrorMessage: {
    type: String,
    default: "",
  },
  importSuccessMessage: {
    type: String,
    default: "",
  },
  importResult: {
    type: Object,
    default: null,
  },
});

const emit = defineEmits(["reset-import", "file-change", "submit-import"]);

const templateMessage = ref("");
const templateMessageType = ref("error");

const hasFileStats = computed(
  () => Number(props.importStats?.totalExcelRows || 0) > 0
);

const previewRows = computed(() =>
  (Array.isArray(props.importPreviewRows) ? props.importPreviewRows : []).slice(
    0,
    8
  )
);

function handleDownloadTemplate() {
  templateMessage.value = "";
  templateMessageType.value = "error";

  try {
    const result = downloadMachineIdTemplate(props.templateRows);
    templateMessageType.value = "success";
    templateMessage.value = `Template berhasil (${result.rowCount} baris).`;
  } catch (err) {
    templateMessage.value = err?.message || "Gagal mengunduh template Machine ID.";
  }
}
</script>

<template>
  <section class="import-card machine-id-import-card" :class="{ collapsed: !open }">
    <div
      class="panel-head"
      role="button"
      tabindex="0"
      :aria-expanded="open"
      @click="toggle"
      @keydown.enter.prevent="toggle"
      @keydown.space.prevent="toggle"
    >
      <span class="chevron" :class="{ open }" aria-hidden="true"></span>

      <div class="panel-head-text">
        <h2>Import Machine ID</h2>
        <p>
          Kolom Excel: <strong>UUID</strong> + <strong>Machine ID</strong>.
          Update cepat ke <strong>machine_setting_manual</strong> tanpa isi Location.
        </p>
      </div>

      <span v-if="props.importPreviewRows.length && !open" class="head-badge">
        {{ props.importPreviewRows.length }} baris siap
      </span>
    </div>

    <div v-show="open" class="import-body">
      <div class="import-toolbar-row">
        <label class="file-box compact">
          <span>File Excel</span>
          <div class="file-row">
            <input
              :key="props.importInputKey"
              type="file"
              accept=".xls,.xlsx"
              :disabled="!props.isAdmin || props.importing"
              @change="emit('file-change', $event)"
            />
            <small>{{ props.importFileName || "Belum ada file" }}</small>
          </div>
        </label>

        <div class="import-actions">
          <button type="button" class="btn-soft" @click="handleDownloadTemplate">
            Template
          </button>
          <button
            type="button"
            class="btn-soft"
            :disabled="props.importing"
            @click="emit('reset-import')"
          >
            Reset
          </button>
          <button
            type="button"
            class="btn-primary"
            :disabled="
              !props.isAdmin ||
              props.importing ||
              !Number(props.importStats?.readyRows || 0)
            "
            @click="emit('submit-import')"
          >
            {{ props.importing ? "Mengimpor..." : "Import Machine ID" }}
          </button>
        </div>
      </div>

      <div v-if="templateMessage" class="alert" :class="templateMessageType">
        {{ templateMessage }}
      </div>

      <div v-if="props.importErrorMessage" class="alert error">
        {{ props.importErrorMessage }}
      </div>

      <div v-if="props.importSuccessMessage" class="alert success">
        {{ props.importSuccessMessage }}
      </div>

      <div v-if="hasFileStats" class="import-stats">
        <span>Baris Excel: {{ props.importStats.totalExcelRows || 0 }}</span>
        <span>Siap import: {{ props.importStats.readyRows || 0 }}</span>
        <span>Kosong: {{ props.importStats.skippedEmpty || 0 }}</span>
        <span>Duplikat: {{ props.importStats.skippedDuplicate || 0 }}</span>
        <span>Invalid: {{ props.importStats.skippedInvalid || 0 }}</span>
      </div>

      <div v-if="props.importResult" class="import-stats">
        <span>Berhasil: {{ props.importResult.upserted || 0 }}</span>
        <span>Dilewati: {{ props.importResult.skipped || 0 }}</span>
        <span>Total kirim: {{ props.importResult.total || 0 }}</span>
      </div>

      <div v-if="previewRows.length" class="table-wrap import-preview">
        <table>
          <thead>
            <tr>
              <th>Excel Row</th>
              <th>UUID</th>
              <th>Machine ID</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="row in previewRows" :key="`${row.uuid}-${row.excelRowNumber}`">
              <td>{{ row.excelRowNumber }}</td>
              <td>{{ row.uuid }}</td>
              <td>
                <strong>{{ row.machineId }}</strong>
              </td>
            </tr>
          </tbody>
        </table>
        <small v-if="props.importPreviewRows.length > previewRows.length">
          Menampilkan {{ previewRows.length }} dari
          {{ props.importPreviewRows.length }} baris siap import.
        </small>
      </div>

      <div
        v-if="Array.isArray(props.importResult?.errors) && props.importResult.errors.length"
        class="alert error"
      >
        <div>
          Contoh error:
          {{
            props.importResult.errors
              .slice(0, 3)
              .map((item) => `baris ${item.excelRow || "-"}: ${item.message}`)
              .join(" | ")
          }}
        </div>
      </div>
    </div>
  </section>
</template>

<style scoped>
.panel-head {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px 16px;
  cursor: pointer;
  user-select: none;
  background: linear-gradient(135deg, #ffffff, #f8fbff);
  border-bottom: 1px solid #dbeafe;
}

.machine-id-import-card.collapsed .panel-head {
  border-bottom: 0;
}

.panel-head:hover {
  background: linear-gradient(135deg, #f8fbff, #eff6ff);
}

.panel-head:focus-visible {
  outline: 2px solid #2563eb;
  outline-offset: -2px;
}

.chevron {
  flex: 0 0 auto;
  width: 8px;
  height: 8px;
  border-right: 2px solid #475569;
  border-bottom: 2px solid #475569;
  transform: rotate(-45deg);
  transition: transform 0.18s ease;
}

.chevron.open {
  transform: rotate(45deg);
}

.panel-head-text {
  flex: 1 1 auto;
  min-width: 0;
}

.panel-head-text h2 {
  margin: 0;
  font-size: 16px;
  color: #0f172a;
  letter-spacing: -0.02em;
}

.panel-head-text p {
  margin: 3px 0 0;
  font-size: 12px;
  font-weight: 700;
  line-height: 1.4;
  color: #64748b;
}

.head-badge {
  flex: 0 0 auto;
  padding: 5px 10px;
  border-radius: 999px;
  background: #eff6ff;
  border: 1px solid #bfdbfe;
  color: #1e40af;
  font-size: 12px;
  font-weight: 900;
}
</style>
