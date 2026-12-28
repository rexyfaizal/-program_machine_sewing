<script setup>
import { computed, onBeforeUnmount, ref } from "vue";
import { useCollapsiblePanel } from "../../composables/useCollapsiblePanel";
import {
  getMasterIeStandarTemplate,
  importMasterIeStandar,
} from "../../api/machineApi";
import {
  downloadMasterIeStandarTemplate,
  parseMasterIeStandarFile,
} from "../../utils/masterIeStandarExcel";

const props = defineProps({
  isAdmin: { type: Boolean, default: false },
  filters: { type: Object, default: () => ({}) },
  keyword: { type: String, default: "" },
});

const FILTER_LABELS = {
  wo: "WO",
  style: "Style",
  buyer: "Buyer",
  mesin: "Mesin",
  proses: "Proses",
};

const filterSummary = computed(() => {
  const parts = [];
  const kw = String(props.keyword || "").trim();
  if (kw) parts.push(`Cari: ${kw}`);
  for (const [key, label] of Object.entries(FILTER_LABELS)) {
    const v = String(props.filters?.[key] ?? "").trim();
    if (v) parts.push(`${label}: ${v}`);
  }
  const status = String(props.filters?.status ?? "all");
  if (status === "empty") parts.push("Status: Belum lengkap");
  if (status === "filled") parts.push("Status: Lengkap");
  return parts;
});

const hasFilter = computed(() => filterSummary.value.length > 0);

const emit = defineEmits(["imported"]);

const { open, toggle } = useCollapsiblePanel("masterIeStandar", false);

const emptyStats = () => ({
  totalExcelRows: 0,
  readyRows: 0,
  skippedEmpty: 0,
  skippedDuplicate: 0,
  skippedInvalid: 0,
});

const downloading = ref(false);
const importing = ref(false);
const inputKey = ref(0);
const fileName = ref("");
const previewRows = ref([]);
const errorRows = ref([]);
const stats = ref(emptyStats());
const errorMessage = ref("");
const successMessage = ref("");
const result = ref(null);

let successTimer = null;

const hasFileStats = computed(() => Number(stats.value.totalExcelRows || 0) > 0);
const shownPreview = computed(() => previewRows.value.slice(0, 8));

function resetImport() {
  inputKey.value += 1;
  fileName.value = "";
  previewRows.value = [];
  errorRows.value = [];
  stats.value = emptyStats();
  errorMessage.value = "";
  successMessage.value = "";
  result.value = null;
}

async function handleDownloadTemplate(useFilter = true) {
  if (downloading.value) return;
  downloading.value = true;
  errorMessage.value = "";
  successMessage.value = "";

  const filtered = useFilter === true && hasFilter.value;

  try {
    const data = await getMasterIeStandarTemplate(
      filtered ? { q: props.keyword, filters: props.filters } : {}
    );
    const info = downloadMasterIeStandarTemplate(data?.rows || [], { filtered });
    successMessage.value = filtered
      ? `Template berhasil diunduh (${info.rowCount} nama proses, sesuai filter).`
      : `Template berhasil diunduh (${info.rowCount} nama proses, semua).`;
  } catch (err) {
    errorMessage.value = err?.message || "Gagal mengunduh template.";
  } finally {
    downloading.value = false;
  }
}

async function handleFileChange(event) {
  const file = event?.target?.files?.[0];
  errorMessage.value = "";
  successMessage.value = "";
  result.value = null;

  if (!file) {
    resetImport();
    return;
  }

  fileName.value = file.name;

  try {
    const parsed = await parseMasterIeStandarFile(file);
    previewRows.value = parsed.rows || [];
    errorRows.value = parsed.errorRows || [];
    stats.value = parsed.stats || emptyStats();

    if (!previewRows.value.length) {
      errorMessage.value =
        "Tidak ada baris valid. Isi kolom STANDAR (DETIK) dan/atau TARGETAN minimal satu baris.";
    }
  } catch (err) {
    previewRows.value = [];
    errorRows.value = [];
    errorMessage.value = err?.message || "Gagal membaca file Excel.";
  }
}

async function handleImport() {
  if (!props.isAdmin || importing.value) return;
  if (!previewRows.value.length) {
    errorMessage.value = "Belum ada baris siap import.";
    return;
  }

  importing.value = true;
  errorMessage.value = "";
  successMessage.value = "";
  result.value = null;

  try {
    const res = await importMasterIeStandar(previewRows.value);
    result.value = res || null;
    successMessage.value =
      res?.message ||
      `Import selesai. ${Number(res?.upserted || 0)} nama proses tersimpan.`;

    if (successTimer) clearTimeout(successTimer);
    successTimer = setTimeout(() => {
      successMessage.value = "";
    }, 8000);

    emit("imported");
  } catch (err) {
    errorMessage.value = err?.message || "Gagal import STANDAR / TARGETAN.";
  } finally {
    importing.value = false;
  }
}

function fmt(value) {
  return value === null || value === undefined ? "-" : String(value);
}

onBeforeUnmount(() => {
  if (successTimer) clearTimeout(successTimer);
});
</script>

<template>
  <section class="import-card standar-import-card" :class="{ collapsed: !open }">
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
        <h2>Import STANDAR &amp; TARGETAN</h2>
        <p>
          Download template per <strong>nama proses</strong>, isi
          <strong>STANDAR (detik)</strong> dan <strong>TARGETAN</strong>, lalu upload.
          Berlaku untuk semua WO / style.
        </p>
      </div>

      <span v-if="previewRows.length && !open" class="head-badge">
        {{ previewRows.length }} baris siap
      </span>
    </div>

    <div v-show="open" class="import-body">
      <div class="import-toolbar-row">
        <label class="file-box compact">
          <span>File Excel</span>
          <div class="file-row">
            <input
              :key="inputKey"
              type="file"
              accept=".xls,.xlsx"
              :disabled="!props.isAdmin || importing"
              @change="handleFileChange"
            />
            <small>{{ fileName || "Belum ada file" }}</small>
          </div>
        </label>

        <div class="import-actions">
          <button
            type="button"
            class="btn-soft"
            :disabled="downloading"
            :title="hasFilter ? 'Template hanya berisi proses sesuai filter aktif' : 'Template semua proses'"
            @click="handleDownloadTemplate(true)"
          >
            {{
              downloading
                ? "Menyiapkan..."
                : hasFilter
                  ? "Download Template (sesuai filter)"
                  : "Download Template"
            }}
          </button>
          <button
            v-if="hasFilter"
            type="button"
            class="btn-soft"
            :disabled="downloading"
            title="Abaikan filter, unduh semua nama proses"
            @click="handleDownloadTemplate(false)"
          >
            Download semua
          </button>
          <button type="button" class="btn-soft" :disabled="importing" @click="resetImport">
            Reset
          </button>
          <button
            type="button"
            class="btn-primary"
            :disabled="!props.isAdmin || importing || !Number(stats.readyRows || 0)"
            @click="handleImport"
          >
            {{ importing ? "Mengimpor..." : "Import" }}
          </button>
        </div>
      </div>

      <div v-if="hasFilter" class="import-stats">
        <span>Filter template: {{ filterSummary.join(" | ") }}</span>
      </div>
      <div class="import-stats">
        <span>Kolom WO &amp; STYLE hanya informasi (diabaikan saat import).</span>
      </div>

      <div v-if="errorMessage" class="alert error">{{ errorMessage }}</div>
      <div v-if="successMessage" class="alert success">{{ successMessage }}</div>

      <div v-if="hasFileStats" class="import-stats">
        <span>Baris Excel: {{ stats.totalExcelRows || 0 }}</span>
        <span>Siap import: {{ stats.readyRows || 0 }}</span>
        <span>Belum diisi: {{ stats.skippedEmpty || 0 }}</span>
        <span>Duplikat: {{ stats.skippedDuplicate || 0 }}</span>
        <span>Invalid: {{ stats.skippedInvalid || 0 }}</span>
      </div>

      <div v-if="result" class="import-stats">
        <span>Berhasil: {{ result.upserted || 0 }}</span>
        <span>Dilewati: {{ result.skipped || 0 }}</span>
        <span>Total kirim: {{ result.total || 0 }}</span>
      </div>

      <div v-if="shownPreview.length" class="table-wrap import-preview">
        <table>
          <thead>
            <tr>
              <th>Excel Row</th>
              <th>Nama Proses</th>
              <th>Standart Time Sewing</th>
              <th title="Output per Cycle">O/C</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="row in shownPreview" :key="`${row.namaProses}-${row.excelRowNumber}`">
              <td>{{ row.excelRowNumber }}</td>
              <td>{{ row.namaProses }}</td>
              <td>
                <strong>{{ fmt(row.standar) }}</strong>
              </td>
              <td>
                <strong>{{ fmt(row.targetan) }}</strong>
              </td>
            </tr>
          </tbody>
        </table>
        <small v-if="previewRows.length > shownPreview.length">
          Menampilkan {{ shownPreview.length }} dari {{ previewRows.length }} baris siap import.
        </small>
      </div>

      <div v-if="errorRows.length" class="alert error">
        Contoh baris invalid:
        {{
          errorRows
            .slice(0, 3)
            .map((item) => `baris ${item.excelRowNumber}: ${item.message}`)
            .join(" | ")
        }}
      </div>

      <div
        v-if="Array.isArray(result?.errors) && result.errors.length"
        class="alert error"
      >
        Contoh error server:
        {{
          result.errors
            .slice(0, 3)
            .map((item) => `baris ${item.excelRow || "-"}: ${item.message}`)
            .join(" | ")
        }}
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

.standar-import-card.collapsed .panel-head {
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
