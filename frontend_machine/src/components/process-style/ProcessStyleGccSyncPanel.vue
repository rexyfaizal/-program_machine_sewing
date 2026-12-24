<script setup>
import { computed, ref } from "vue";
import { useCollapsiblePanel } from "../../composables/useCollapsiblePanel";

const { open, toggle } = useCollapsiblePanel("gccSync", true);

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

function onSyncFromHeader() {
  emit("sync", { woNos: [] });
}

function pad2(n) {
  return String(n).padStart(2, "0");
}

// "2026-12-07 10:00:01" -> "07 Des 14:00" (ringkas untuk header)
function formatShort(text) {
  const m = String(text || "").match(/^(\d{4})-(\d{2})-(\d{2}) (\d{2}):(\d{2})/);
  if (!m) return "-";
  const months = ["Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agu", "Sep", "Okt", "Nov", "Des"];
  return `${m[3]} ${months[Number(m[2]) - 1]} ${m[4]}:${m[5]}`;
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

// Titik status ringkas di header: merah = gagal, biru = berjalan, hijau = normal, abu = belum ada.
const headerDotClass = computed(() => {
  const s = status.value;
  if (!s) return "idle";
  if (s.running) return "running";
  if (s.lastRun && !s.lastRun.ok) return "bad";
  if (s.lastDataSyncedAt) return "ok";
  return "idle";
});

const scheduleText = computed(() => {
  const s = status.value;
  if (!s) return "-";
  if (!s.autoEnabled) return "Nonaktif";
  return `Tiap 1 jam, ${pad2(s.autoStartHour)}:00 - ${pad2(s.autoEndHour)}:00 WIB`;
});
</script>

<template>
  <section class="import-card gcc-sync-card" :class="{ collapsed: !open }">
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

      <span class="head-dot" :class="headerDotClass"></span>

      <div class="panel-head-text">
        <h2>Sinkron GCC WO → Tabel Lokal</h2>
        <p v-if="open">
          Otomatis: <strong>get-wo-breakdown</strong> →
          <strong>smv-detail-proses-wo</strong>. WO manual opsional untuk sync parsial.
        </p>
        <p v-else-if="status" class="head-summary">
          Update terakhir <strong>{{ formatShort(status.lastDataSyncedAt) }}</strong>
          <template v-if="status.autoEnabled && status.nextAutoSync">
            · Berikutnya <strong>{{ formatShort(status.nextAutoSync) }}</strong>
          </template>
          <template v-if="status.lastRun && !status.lastRun.ok">
            · <em class="bad">Sync terakhir gagal</em>
          </template>
          <template v-if="status.running"> · <em>Sedang berjalan…</em></template>
        </p>
      </div>

      <button
        v-if="!open"
        type="button"
        class="btn-primary head-sync-btn"
        :disabled="!props.isAdmin || props.syncing"
        @click.stop="onSyncFromHeader"
      >
        {{ props.syncing ? "Menyinkronkan..." : "Sinkron" }}
      </button>
    </div>

    <div v-show="open" class="import-body gcc-sync-body">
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
    </div>
  </section>
</template>

<style scoped>
.gcc-sync-card {
  grid-column: 1 / -1;
}

/* ===== Header yang bisa dilipat ===== */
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

.gcc-sync-card.collapsed .panel-head {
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

.head-dot {
  flex: 0 0 auto;
  width: 12px;
  height: 12px;
  border-radius: 999px;
  background: #94a3b8;
  box-shadow: 0 0 0 4px rgba(148, 163, 184, 0.18);
}

.head-dot.ok {
  background: #22c55e;
  box-shadow: 0 0 0 4px rgba(34, 197, 94, 0.16);
}

.head-dot.bad {
  background: #ef4444;
  box-shadow: 0 0 0 4px rgba(239, 68, 68, 0.16);
}

.head-dot.running {
  background: #2563eb;
  box-shadow: 0 0 0 4px rgba(37, 99, 235, 0.16);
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

.panel-head-text p em {
  font-style: normal;
  font-weight: 900;
}

.panel-head-text p em.bad {
  color: #b91c1c;
}

.head-sync-btn {
  flex: 0 0 auto;
  min-height: 34px !important;
  padding: 0 14px !important;
  font-size: 12px !important;
}

.gcc-sync-body {
  padding: 14px 16px 16px;
}

.sync-status {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(220px, 1fr));
  gap: 10px;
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
