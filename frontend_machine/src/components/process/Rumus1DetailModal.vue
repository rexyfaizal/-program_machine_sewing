<script setup>
import { computed } from "vue";
import {
  buildRumus1DetailRows,
  summarizeProcessUtilisasi,
} from "../../utils/processDetailExportExcel";

const props = defineProps({
  show: {
    type: Boolean,
    default: false,
  },
  events: {
    type: Array,
    default: () => [],
  },
});

const emit = defineEmits(["close"]);

const rows = computed(() => buildRumus1DetailRows(props.events || []));
const summary = computed(() => summarizeProcessUtilisasi(props.events || []));

const includedCount = computed(
  () => rows.value.filter((row) => row.included).length
);

function formatNumber(value, digits = 2) {
  const n = Number(value);
  if (!Number.isFinite(n)) return "-";
  return n.toFixed(digits);
}

function formatStandar(value) {
  const n = Number(value);
  if (!Number.isFinite(n) || n <= 0) return "-";
  return String(Number(n.toFixed(2)));
}
</script>

<template>
  <div v-if="show" class="modal-backdrop" @click.self="emit('close')">
    <section class="modal" role="dialog" aria-modal="true" aria-labelledby="rumus1-title">
      <header class="modal-head">
        <div>
          <h3 id="rumus1-title">Detail Perhitungan Utilisasi</h3>
          <p>Utilisasi = (Standar Sewing × Output) ÷ Total Process Time</p>
        </div>
        <button type="button" class="close-btn" @click="emit('close')">Tutup</button>
      </header>

      <div class="modal-body">
        <div class="rumus-totals">
          <div>
            <span>Siklus dihitung</span>
            <strong>{{ includedCount }}</strong>
          </div>
          <div>
            <span>Output dihitung</span>
            <strong>{{ summary.hasStandar ? formatNumber(summary.stdOutput) : "-" }}</strong>
          </div>
          <div>
            <span>Waktu Siklus × Output</span>
            <strong>{{ summary.hasStandar ? formatNumber(summary.earnedSec) : "-" }}</strong>
          </div>
          <div>
            <span>Total Process Time</span>
            <strong>{{ summary.hasStandar ? `${summary.stdProcSec} dtk` : "-" }}</strong>
          </div>
          <div>
            <span>Utilisasi Mesin</span>
            <strong>{{ summary.hasStandar ? `${formatNumber(summary.utilisasiPct)}%` : "-" }}</strong>
          </div>
        </div>

        <p class="rumus-line">
          <template v-if="summary.hasStandar">
            {{ formatNumber(summary.earnedSec) }} ÷ {{ summary.stdProcSec }} × 100
            = {{ formatNumber(summary.rawPct) }}%.
            Utilisasi Mesin = {{ formatNumber(summary.utilisasiPct) }}%
            <template v-if="summary.rawPct > 100"> (maksimal 100%)</template>.
          </template>
          <template v-else>
            Perhitungan belum bisa dilakukan karena belum ada siklus ber-Standar.
          </template>
        </p>

        <div class="table-wrap">
          <table>
            <thead>
              <tr>
                <th>No</th>
                <th>Start</th>
                <th>Program</th>
                <th>Output</th>
                <th>Standar (detik)</th>
                <th>Waktu Siklus × Output</th>
                <th>Proc Efektif (detik)</th>
                <th>Keterangan</th>
              </tr>
            </thead>
            <tbody>
              <tr
                v-for="row in rows"
                :key="`${row.no}-${row.startTime}`"
                :class="{ excluded: !row.included }"
              >
                <td class="right">{{ row.no }}</td>
                <td class="mono">{{ row.startTime }}</td>
                <td>{{ row.fileName }}</td>
                <td class="right">{{ formatNumber(row.output) }}</td>
                <td class="right">{{ formatStandar(row.standar) }}</td>
                <td class="right">
                  {{ row.earnedSec == null ? "-" : formatNumber(row.earnedSec) }}
                </td>
                <td class="right">{{ row.included ? row.effectiveSec : "-" }}</td>
                <td>{{ row.note }}</td>
              </tr>
              <tr v-if="!rows.length">
                <td colspan="8" class="empty">Tidak ada proses.</td>
              </tr>
            </tbody>
            <tfoot v-if="rows.length">
              <tr>
                <td colspan="5" class="right"><strong>TOTAL</strong></td>
                <td class="right">
                  <strong>{{ summary.hasStandar ? formatNumber(summary.earnedSec) : "-" }}</strong>
                </td>
                <td class="right">
                  <strong>{{ summary.hasStandar ? summary.stdProcSec : "-" }}</strong>
                </td>
                <td></td>
              </tr>
            </tfoot>
          </table>
        </div>
      </div>
    </section>
  </div>
</template>

<style scoped>
.modal-backdrop {
  position: fixed;
  inset: 0;
  background: rgba(15, 23, 42, 0.48);
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 18px;
  z-index: 1200;
}

.modal {
  background: #fff;
  width: min(1120px, 100%);
  max-height: min(86vh, 860px);
  border-radius: 22px;
  border: 1px solid #dbe4ef;
  box-shadow: 0 25px 70px rgba(15, 23, 42, 0.26);
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.modal-head {
  padding: 16px 18px;
  border-bottom: 1px solid #dbe4ef;
  display: flex;
  justify-content: space-between;
  gap: 12px;
  align-items: flex-start;
}

.modal-head h3 {
  margin: 0;
  font-size: 18px;
}

.modal-head p {
  margin: 4px 0 0;
  color: #64748b;
  font-size: 13px;
  font-weight: 700;
}

.close-btn {
  background: #fff;
  color: #0f172a;
  border: 1px solid #dbe4ef;
  border-radius: 12px;
  padding: 10px 12px;
  font-weight: 900;
  cursor: pointer;
}

.modal-body {
  padding: 16px 18px 18px;
  display: flex;
  flex-direction: column;
  gap: 12px;
  min-height: 0;
}

.rumus-totals {
  display: grid;
  grid-template-columns: repeat(5, minmax(110px, 1fr));
  gap: 8px;
}

.rumus-totals div {
  padding: 8px 10px;
  border-radius: 12px;
  background: #f8fafc;
  border: 1px solid #e2e8f0;
}

.rumus-totals span {
  display: block;
  color: #475569;
  font-size: 11px;
  font-weight: 800;
  text-transform: uppercase;
}

.rumus-totals strong {
  color: #0f172a;
  font-size: 18px;
  font-variant-numeric: tabular-nums;
}

.rumus-line {
  margin: 0;
  color: #334155;
  font-size: 13px;
  font-weight: 700;
  line-height: 1.45;
}

.table-wrap {
  overflow: auto;
  min-height: 0;
  border: 1px solid #e2e8f0;
  border-radius: 12px;
}

table {
  width: 100%;
  min-width: 0;
  border-collapse: collapse;
  table-layout: fixed;
}

th:nth-child(1),
td:nth-child(1) { width: 44px; }
th:nth-child(2),
td:nth-child(2) { width: 142px; }
th:nth-child(4),
td:nth-child(4) { width: 72px; }
th:nth-child(5),
td:nth-child(5) { width: 78px; }
th:nth-child(6),
td:nth-child(6) { width: 110px; }
th:nth-child(7),
td:nth-child(7) { width: 92px; }
th:nth-child(8),
td:nth-child(8) { width: 150px; }

th,
td {
  padding: 8px 8px;
  border-bottom: 1px solid #e2e8f0;
  text-align: left;
  font-size: 12px;
  white-space: normal;
  overflow-wrap: anywhere;
}

th {
  position: sticky;
  top: 0;
  background: #1d4ed8;
  color: #fff;
  font-size: 11px;
  text-align: left;
}

.right {
  text-align: right;
  font-variant-numeric: tabular-nums;
}

.mono {
  font-variant-numeric: tabular-nums;
}

.excluded td {
  background: #fffbeb;
  color: #92400e;
}

tfoot td {
  background: #f8fafc;
  border-top: 2px solid #cbd5e1;
  font-weight: 800;
}

.empty {
  text-align: center;
  color: #64748b;
}

@media (max-width: 800px) {
  .rumus-totals {
    grid-template-columns: repeat(2, minmax(120px, 1fr));
  }
}
</style>
