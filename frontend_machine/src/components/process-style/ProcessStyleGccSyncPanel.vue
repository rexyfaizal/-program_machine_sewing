<script setup>
import { ref } from "vue";

const props = defineProps({
  isAdmin: {
    type: Boolean,
    default: false,
  },
  syncing: {
    type: Boolean,
    default: false,
  },
  syncErrorMessage: {
    type: String,
    default: "",
  },
  syncSuccessMessage: {
    type: String,
    default: "",
  },
  syncResult: {
    type: Object,
    default: null,
  },
});

const emit = defineEmits(["sync"]);

const woInput = ref("");

function parseWoInput(text) {
  return String(text || "")
    .split(/[\s,;]+/)
    .map((item) => item.trim())
    .filter(Boolean);
}

function onSync() {
  emit("sync", { woNos: parseWoInput(woInput.value) });
}
</script>

<template>
  <section class="import-card gcc-sync-card">
    <div class="import-head">
      <div class="import-head-text">
        <h2>Sinkron GCC WO → Tabel Lokal</h2>
        <p>
          Otomatis: ambil daftar WO dari
          <strong>get-wo-breakdown</strong>, lalu tarik detail
          <strong>smv-detail-proses-wo</strong>. Input WO di bawah opsional untuk
          sync parsial saja.
        </p>
      </div>
    </div>

    <label class="wo-field">
      <span>WO manual (opsional)</span>
      <textarea
        v-model="woInput"
        rows="3"
        placeholder="Kosongkan = sync otomatis dari get-wo-breakdown"
        :disabled="!props.isAdmin || props.syncing"
      />
      <small>Pisahkan dengan koma / spasi / baris baru. Isi hanya jika ingin sync WO tertentu.</small>
    </label>

    <div class="gcc-sync-actions">
      <button
        type="button"
        class="btn-primary"
        :disabled="!props.isAdmin || props.syncing"
        @click="onSync"
      >
        {{ props.syncing ? "Menyinkronkan..." : "Sinkron dari GCC WO" }}
      </button>
      <small>
        Kosong = otomatis (breakdown → SMV). Terisi = sync parsial WO itu saja.
      </small>
    </div>

    <div v-if="props.syncErrorMessage" class="alert error">
      {{ props.syncErrorMessage }}
    </div>

    <div v-if="props.syncSuccessMessage" class="alert success">
      {{ props.syncSuccessMessage }}
    </div>

    <div v-if="props.syncResult" class="gcc-sync-stats">
      <span>Header GCC: {{ props.syncResult.headersFetched || 0 }}/{{ props.syncResult.totalHeaders || 0 }}</span>
      <span>Halaman: {{ props.syncResult.pagesFetched || 0 }}</span>
      <span>Baru: {{ props.syncResult.stylesInserted || 0 }}</span>
      <span>Update: {{ props.syncResult.stylesUpdated || 0 }}</span>
      <span>Dihapus: {{ props.syncResult.stylesDeleted || 0 }}</span>
    </div>
  </section>
</template>

<style scoped>
.gcc-sync-card {
  grid-column: 1 / -1;
}

.wo-field {
  display: grid;
  gap: 6px;
  margin-top: 14px;
}

.wo-field span {
  font-size: 13px;
  font-weight: 800;
  color: #0f172a;
}

.wo-field textarea {
  width: 100%;
  resize: vertical;
  min-height: 72px;
  padding: 10px 12px;
  border: 1px solid #cbd5e1;
  border-radius: 10px;
  font: inherit;
  font-weight: 600;
  color: #0f172a;
  background: #fff;
}

.wo-field textarea:disabled {
  opacity: 0.65;
  background: #f8fafc;
}

.wo-field small {
  color: #64748b;
  font-weight: 700;
  font-size: 12px;
}

.gcc-sync-actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 12px;
  margin-top: 14px;
}

.gcc-sync-actions small {
  color: #64748b;
  font-weight: 700;
  font-size: 12px;
}

.gcc-sync-stats {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-top: 14px;
}

.gcc-sync-stats span {
  padding: 7px 10px;
  border-radius: 999px;
  background: #eff6ff;
  border: 1px solid #bfdbfe;
  color: #1e40af;
  font-size: 12px;
  font-weight: 900;
}
</style>
