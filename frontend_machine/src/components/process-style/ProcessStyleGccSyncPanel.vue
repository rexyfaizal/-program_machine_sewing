<script setup>
import { computed, ref } from "vue";

const props = defineProps({
  syncStatus: {
    type: Object,
    default: null,
  },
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

function pad2(n) {
  return String(n).padStart(2, "0");
}

// "2026-12-07 10:00:01" -> "07 Des 2026 10:00"
function formatWib(text) {
  const m = String(text || "").match(/^(\d{4})-(\d{2})-(\d{2}) (\d{2}):(\d{2})/);
  if (!m) return "-";
  const months = ["Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agu", "Sep", "Okt", "Nov", "Des"];
  return `${m[3]} ${months[Number(m[2]) - 1]} ${m[1]} ${m[4]}:${m[5]} WIB`;
}

const status = computed(() => props.syncStatus || null);

const lastRunText = computed(() => {
  const run = status.value?.lastRun;
  if (!run) return "Belum ada sync sejak backend dinyalakan";
  return `${run.trigger === "otomatis" ? "Otomatis" : "Manual"} · ${formatWib(run.finishedAt)} · ${run.durationSec} dtk`;
});

const scheduleText = computed(() => {
  const s = status.value;
  if (!s) return "-";
  if (!s.autoEnabled) return "Nonaktif";
  return `Tiap 1 jam, ${pad2(s.autoStartHour)}:00 - ${pad2(s.autoEndHour)}:00 WIB`;
});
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

    <div v-if="status" class="sync-status">
      <div class="sync-status-item main">
        <span>Update terakhir data Master IE</span>
        <strong>{{ formatWib(status.lastDataSyncedAt) }}</strong>
        <small>{{ status.totalWo || 0 }} WO · {{ status.totalRows || 0 }} baris</small>
      </div>

      <div class="sync-status-item">
        <span>Sync terakhir</span>
        <strong :class="status.lastRun ? (status.lastRun.ok ? 'ok' : 'bad') : ''">
          {{ status.lastRun ? (status.lastRun.ok ? "Berhasil" : "Gagal") : "-" }}
        </strong>
        <small>{{ lastRunText }}</small>
      </div>

      <div class="sync-status-item">
        <span>Sync otomatis berikutnya</span>
        <strong>
          {{ status.autoEnabled && status.nextAutoSync ? formatWib(status.nextAutoSync) : "-" }}
        </strong>
        <small>{{ scheduleText }}</small>
      </div>

      <div v-if="status.running" class="sync-status-item running">
        <span>Sedang berjalan</span>
        <strong>{{ status.runningTrigger === "otomatis" ? "Otomatis" : "Manual" }}</strong>
        <small>Mulai {{ formatWib(status.runningSince) }}</small>
      </div>
    </div>

    <div
      v-if="status && status.lastRun && !status.lastRun.ok"
      class="alert error"
    >
      Sync terakhir gagal: {{ status.lastRun.message }}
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

.sync-status {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(220px, 1fr));
  gap: 10px;
  margin-top: 14px;
}

.sync-status-item {
  display: grid;
  gap: 2px;
  padding: 10px 12px;
  border-radius: 12px;
  background: #f8fafc;
  border: 1px solid #e2e8f0;
}

.sync-status-item.main {
  background: #eff6ff;
  border-color: #bfdbfe;
}

.sync-status-item.running {
  background: #fffbeb;
  border-color: #fde68a;
}

.sync-status-item span {
  font-size: 10px;
  font-weight: 900;
  letter-spacing: 0.08em;
  text-transform: uppercase;
  color: #64748b;
}

.sync-status-item strong {
  font-size: 15px;
  font-weight: 900;
  color: #0f172a;
}

.sync-status-item strong.ok {
  color: #15803d;
}

.sync-status-item strong.bad {
  color: #b91c1c;
}

.sync-status-item small {
  font-size: 12px;
  font-weight: 700;
  color: #64748b;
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
