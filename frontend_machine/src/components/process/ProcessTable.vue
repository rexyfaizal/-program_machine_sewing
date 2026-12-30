<script setup>
import { computed, ref } from "vue";
import { exportProcessDetailExcel, summarizeProcessUtilisasi } from "../../utils/processDetailExportExcel";
import { formatDurationHHMMSS } from "../../utils/format";
import Rumus1DetailModal from "./Rumus1DetailModal.vue";

const props = defineProps({
  events: {
    type: Array,
    required: true,
    default: () => [],
  },
  pagedEvents: {
    type: Array,
    required: true,
    default: () => [],
  },
  page: {
    type: Number,
    required: true,
    default: 1,
  },
  totalPages: {
    type: Number,
    required: true,
    default: 1,
  },
  pageSize: {
    type: Number,
    default: 20,
  },
  visiblePages: {
    type: Array,
    default: () => [],
  },
  machineName: {
    type: String,
    default: "",
  },
  uuid: {
    type: String,
    default: "",
  },
  location: {
    type: String,
    default: "",
  },
  selectedDate: {
    type: String,
    default: "",
  },
  detailMachine: {
    type: Object,
    default: null,
  },
});

const emit = defineEmits(["prev", "next", "go", "notice"]);

const exporting = ref(false);
const rumus1Open = ref(false);

const startNo = computed(() => {
  return (props.page - 1) * props.pageSize;
});

const pageButtons = computed(() => {
  if (props.visiblePages.length) return props.visiblePages;

  const pages = [];
  const total = Math.max(1, Number(props.totalPages || 1));

  for (let i = 1; i <= Math.min(total, 5); i++) {
    pages.push(i);
  }

  return pages;
});

/** Total dari semua event (bukan hanya halaman aktif). */
const totalGapSec = computed(() => {
  return (props.events || []).reduce((sum, event) => {
    if (event?.gapSec == null) return sum;
    return sum + Math.max(0, Number(event.gapSec) || 0);
  }, 0);
});

const totalLossSec = computed(() => {
  return (props.events || []).reduce((sum, event) => {
    if (event?.lossTimeSec == null) return sum;
    return sum + Math.max(0, Number(event.lossTimeSec) || 0);
  }, 0);
});

function eventOutput(event) {
  const n = Number(event?.output);
  if (Number.isFinite(n)) return n;
  return Number(event?.procCounts || 0);
}

function formatOutput(value) {
  const n = Number(value);
  if (!Number.isFinite(n)) return "0";
  return String(Number(n.toFixed(2)));
}

function eventStandar(event) {
  const n = Number(event?.standar);
  if (!Number.isFinite(n) || n <= 0) return null;
  return n;
}

function formatStandar(event) {
  const n = eventStandar(event);
  if (n == null) return "-";
  return String(Number(n.toFixed(2)));
}

const totalOutput = computed(() =>
  (props.events || []).reduce((sum, event) => sum + eventOutput(event), 0)
);

const utilSummary = computed(() => summarizeProcessUtilisasi(props.events || []));

const totalProcTime = computed(() => formatDurationHHMMSS(utilSummary.value.totalProcSec));
const earnedText = computed(() =>
  utilSummary.value.hasStandar ? utilSummary.value.earnedSec.toFixed(2) : "-"
);
const stdProcText = computed(() =>
  utilSummary.value.hasStandar ? String(utilSummary.value.stdProcSec) : "-"
);

const standarText = computed(() => {
  const summary = utilSummary.value;
  if (!summary.hasStandar) return "-";
  if (summary.standarValues.length === 1) {
    return `${Number(summary.standarValues[0].toFixed(2))} dtk`;
  }
  return summary.standarValues.map((n) => Number(n.toFixed(2))).join(" / ");
});

const utilisasiText = computed(() => {
  const summary = utilSummary.value;
  if (summary.hasStandar) return `${summary.utilisasiPct.toFixed(2)}%`;

  const machine = props.detailMachine || {};
  if (machine.utilisasiAvailable === false) return "-";
  const pct = Number(machine.productivityPct);
  if (Number.isFinite(pct) && String(machine.utilisasiSource || "") === "runtime") {
    return `${Math.min(pct, 100).toFixed(2)}%`;
  }
  return "-";
});

const damagedCount = computed(
  () => (props.events || []).filter((event) => event?.damaged).length
);

const damagedCutTime = computed(() => {
  const cut = (props.events || []).reduce((sum, event) => {
    if (!event?.damaged) return sum;
    return sum + Math.max(0, Number(event.procSec || 0) - Number(event.effectiveSec || 0));
  }, 0);
  return formatDurationHHMMSS(cut);
});

const totalGapTime = computed(() => formatDurationHHMMSS(totalGapSec.value));
const totalLossTime = computed(() => formatDurationHHMMSS(totalLossSec.value));

function handleExportExcel() {
  if (exporting.value) return;

  exporting.value = true;

  try {
    const result = exportProcessDetailExcel({
      events: props.events,
      machineName: props.machineName,
      uuid: props.uuid,
      location: props.location,
      date: props.selectedDate,
    });

    emit(
      "notice",
      `Export Excel berhasil (${result.rowCount} baris).`,
      "ok"
    );
  } catch (err) {
    emit("notice", err?.message || "Gagal export Excel.", "error");
  } finally {
    exporting.value = false;
  }
}
</script>

<template>
  <section class="process-panel">
    <div class="process-panel-head">
      <div>
        <h3>Detail Output</h3>
        <p class="panel-sub">
          {{ events.length }} proses
          <span v-if="damagedCount" class="damaged-note">
            · {{ damagedCount }} siklus rusak (dipotong {{ damagedCutTime }})
          </span>
        </p>
      </div>

      <div class="process-totals" v-if="events.length">
        <div class="process-total-item">
          <span>Total Process Time</span>
          <strong>{{ totalProcTime }}</strong>
          <small>{{ utilSummary.totalProcSec }}s</small>
        </div>
        <div class="process-total-item">
          <span>Total Jeda Waktu Antar Output</span>
          <strong>{{ totalGapTime }}</strong>
        </div>
        <div class="process-total-item">
          <span>Total Waktu Losstime</span>
          <strong>{{ totalLossTime }}</strong>
        </div>
      </div>

      <button
        type="button"
        class="export-excel-btn"
        :disabled="exporting || !events.length"
        @click="handleExportExcel"
      >
        {{ exporting ? "Exporting..." : "Export Excel" }}
      </button>
    </div>

    <div v-if="events.length" class="util-summary">
      <div class="util-item">
        <span>Standart Time Sewing</span>
        <strong>{{ standarText }}</strong>
      </div>
      <div class="util-item">
        <span>Output dihitung</span>
        <strong>{{ utilSummary.hasStandar ? formatOutput(utilSummary.stdOutput) : "-" }}</strong>
      </div>
      <button
        type="button"
        class="util-item util-item-click"
        @click="rumus1Open = true"
      >
        <span>Waktu Siklus × Output</span>
        <strong>{{ earnedText }}</strong>
        <small>Klik untuk detail perhitungan</small>
      </button>
      <div class="util-item">
        <span>Total Process Time</span>
        <strong>{{ stdProcText }} dtk</strong>
      </div>
      <div class="util-item util-item-main">
        <span>Utilisasi Mesin</span>
        <strong>{{ utilisasiText }}</strong>
        <small v-if="utilSummary.rawPct > 100">
          hasil hitung {{ utilSummary.rawPct.toFixed(2) }}% (maks. 100%)
        </small>
      </div>
      <p class="util-formula">
        Utilisasi = (Standar Sewing × Output) ÷ Total Process Time × 100, maksimal 100%.
        Siklus rusak dan siklus tanpa Standar tidak ikut perhitungan.
        <template v-if="utilSummary.missingStandar">
          {{ utilSummary.missingStandar }} siklus tanpa Standar ditampilkan "-".
        </template>
      </p>
    </div>

    <div class="table-wrap">
      <table>
        <thead>
          <tr>
            <th>No</th>
            <th>Program</th>
            <th>Start</th>
            <th>End</th>
            <th>Jeda Waktu Antar Output</th>
            <th>Detail Losstime</th>
            <th>Waktu Losstime</th>
            <th>Proc Time</th>
            <th>Standar (detik)</th>
            <th>Proc Efektif</th>
            <th>Output</th>
            <th>Stitch</th>
            <th>Node Distance</th>
            <th>SPM</th>
            <th>Status</th>
            <th>Reason</th>
          </tr>
        </thead>

        <tbody>
          <tr
            v-for="(e, index) in pagedEvents"
            :key="`${e.no}-${e.startTime}-${index}`"
            :class="{ 'row-damaged': e.damaged }"
          >
            <td class="right">
              {{ startNo + index + 1 }}
            </td>

            <td>
              <strong>{{ e.fileName || "-" }}</strong>
            </td>

            <td class="mono">
              {{ e.startTime || "-" }}
            </td>

            <td class="mono">
              {{ e.endTime || "-" }}
            </td>

            <td class="right">
              <template v-if="e.gapSec == null">
                <strong>-</strong>
              </template>
              <template v-else>
                <strong>{{ e.gapTime || "00:00:00" }}</strong>
                <small>{{ e.gapSec }}s</small>
              </template>
            </td>

            <td class="loss-detail">
              <template v-if="!e.detailLossTime || e.detailLossTime === '-'">
                -
              </template>
              <template v-else>
                <div
                  v-for="(line, lineIdx) in String(e.detailLossTime).split('\n')"
                  :key="`${e.startTime}-loss-${lineIdx}`"
                  class="loss-line"
                >
                  {{ line }}
                </div>
              </template>
            </td>

            <td class="right">
              <template v-if="e.lossTimeSec == null">
                <strong>-</strong>
              </template>
              <template v-else>
                <strong>{{ e.lossTime || "00:00:00" }}</strong>
                <small>{{ e.lossTimeSec }}s</small>
              </template>
            </td>

            <td class="right">
              <strong>{{ e.procTime || "00:00" }}</strong>
              <small>{{ e.procSec || 0 }}s</small>
            </td>

            <td class="right">
              {{ formatStandar(e) }}
            </td>

            <td class="right">
              <strong>{{ e.effectiveTime || e.procTime || "00:00" }}</strong>
              <small>{{ e.effectiveSec ?? e.procSec ?? 0 }}s</small>
              <small v-if="e.damaged" class="eff-note">tidak ikut perhitungan</small>
            </td>

            <td class="right">
              <strong>{{ formatOutput(eventOutput(e)) }}</strong>
              <small v-if="Number(e.outputPerCycle) > 1">
                ×{{ formatOutput(e.outputPerCycle) }}
              </small>
            </td>

            <td class="right">
              {{ e.endStitch || 0 }}/{{ e.fileStitches || 0 }}
            </td>

            <td class="right">
              {{ e.nodeDistance || 0 }}
            </td>

            <td class="right">
              {{ e.spm || 0 }}
            </td>

            <td>
              <span
                class="process-status"
                :class="e.status === 'OK' ? 'ok' : 'bad'"
              >
                {{ e.status || "ABNORMAL" }}
              </span>
            </td>

            <td :class="{ 'reason-damaged': e.damaged }">
              {{ e.abnormalReason || "-" }}
            </td>
          </tr>

          <tr v-if="!pagedEvents.length">
            <td colspan="16" class="empty">
              Tidak ada proses pada mesin/tanggal ini.
            </td>
          </tr>
        </tbody>

        <tfoot v-if="events.length">
          <tr class="process-total-row">
            <td colspan="4" class="right">
              <strong>TOTAL ({{ events.length }} proses, semua halaman)</strong>
            </td>
            <td class="right">
              <strong>{{ totalGapTime }}</strong>
            </td>
            <td></td>
            <td class="right">
              <strong>{{ totalLossTime }}</strong>
            </td>
            <td></td>
            <td></td>
            <td class="right">
              <strong>{{ totalProcTime }}</strong>
              <small>{{ utilSummary.totalProcSec }}s</small>
            </td>
            <td class="right">
              <strong>{{ formatOutput(totalOutput) }}</strong>
            </td>
            <td colspan="5"></td>
          </tr>
        </tfoot>
      </table>
    </div>

    <div class="process-pagination">
      <span>
        Page {{ page }} / {{ totalPages }}
      </span>

      <div class="process-page-controls">
        <button @click="emit('prev')" :disabled="page <= 1">
          Prev
        </button>

        <button
          v-for="pageNo in pageButtons"
          :key="pageNo"
          class="page-number"
          :class="{ active: page === pageNo }"
          @click="emit('go', pageNo)"
        >
          {{ pageNo }}
        </button>

        <button @click="emit('next')" :disabled="page >= totalPages">
          Next
        </button>
      </div>
    </div>

    <Rumus1DetailModal
      :show="rumus1Open"
      :events="events"
      @close="rumus1Open = false"
    />
  </section>
</template>

<style scoped>
.panel-sub {
  margin: 4px 0 0;
  color: #64748b;
  font-size: 13px;
  font-weight: 800;
}

.export-excel-btn {
  border: 0;
  background: #16a34a;
  color: #fff;
  border-radius: 12px;
  padding: 10px 14px;
  font-weight: 800;
  cursor: pointer;
  white-space: nowrap;
}

.export-excel-btn:hover:not(:disabled) {
  background: #15803d;
}

.export-excel-btn:disabled {
  opacity: 0.55;
  cursor: not-allowed;
}

.loss-detail {
  min-width: 160px;
  white-space: normal;
  font-size: 12px;
  line-height: 1.45;
  font-weight: 700;
  color: #334155;
}

.loss-line + .loss-line {
  margin-top: 4px;
}

.process-totals {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  margin-left: auto;
  margin-right: 12px;
}

.process-total-item {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 170px;
  padding: 8px 12px;
  border-radius: 12px;
  background: #eff6ff;
  border: 1px solid #bfdbfe;
}

.process-total-item span {
  color: #1e40af;
  font-size: 11px;
  font-weight: 800;
  text-transform: uppercase;
  letter-spacing: 0.03em;
}

.process-total-item strong {
  color: #0f172a;
  font-size: 16px;
  font-variant-numeric: tabular-nums;
}

.process-total-item small {
  color: #64748b;
  font-size: 11px;
  font-weight: 700;
}

.util-summary {
  display: grid;
  grid-template-columns: repeat(5, minmax(140px, 1fr));
  gap: 10px;
  margin: 0 0 16px;
}

.util-item {
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding: 10px 12px;
  border-radius: 12px;
  background: #f8fafc;
  border: 1px solid #e2e8f0;
}

.util-item span {
  color: #475569;
  font-size: 11px;
  font-weight: 800;
  text-transform: uppercase;
  letter-spacing: 0.03em;
}

.util-item strong {
  color: #0f172a;
  font-size: 18px;
  font-variant-numeric: tabular-nums;
}

.util-item small {
  color: #b45309;
  font-size: 11px;
  font-weight: 800;
}

.util-item-click {
  width: 100%;
  text-align: left;
  cursor: pointer;
  font: inherit;
}

.util-item-click:hover {
  border-color: #93c5fd;
  background: #eff6ff;
}

.util-item-click small {
  color: #1d4ed8;
}

.util-item-main {
  background: #ecfdf5;
  border-color: #a7f3d0;
}

.util-item-main span {
  color: #047857;
}

.util-formula {
  grid-column: 1 / -1;
  margin: 0;
  color: #64748b;
  font-size: 12px;
  font-weight: 700;
  line-height: 1.45;
}

.damaged-note {
  color: #b45309;
  font-weight: 800;
}

.row-damaged td {
  background: #fffbeb;
}

.eff-note {
  display: block;
  color: #b45309;
  font-weight: 800;
}

.reason-damaged {
  min-width: 260px;
  max-width: 420px;
  white-space: normal;
  color: #92400e;
  font-size: 12px;
  line-height: 1.45;
  font-weight: 700;
}

.process-total-row td {
  background: #f8fafc;
  border-top: 2px solid #cbd5e1;
  font-variant-numeric: tabular-nums;
}

@media (max-width: 900px) {
  .util-summary {
    grid-template-columns: repeat(2, minmax(140px, 1fr));
  }
}
</style>
