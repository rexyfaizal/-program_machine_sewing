<script setup>
import { computed, onBeforeUnmount, onMounted, ref } from "vue";
import {
  getMachineSettings,
  getProductivity,
  getSpvLineAssignments,
} from "../../api/machineApi";
import {
  MAX_RECAP_DATES,
  buildSpvRecap,
  exportSpvRecapExcel,
  formatRecapDate,
} from "../../utils/spvRecap";

const props = defineProps({
  factory: { type: String, required: true },
  date: { type: String, required: true },
  lineLayout: { type: Object, default: () => ({}) },
});
const emit = defineEmits(["close"]);

function today() {
  const d = new Date();
  return new Date(d.getTime() - d.getTimezoneOffset() * 60000)
    .toISOString()
    .slice(0, 10);
}

const dates = ref([props.date || today()].sort());
const newDate = ref("");
const includeGm3 = ref(props.factory === "GM1");
const shift = ref("CURRENT");

const settings = ref([]);
const assignments = ref([]);
const cache = ref({});
const loading = ref(false);
const progress = ref("");
const error = ref("");
const inputError = ref("");
const baseLoaded = ref(false);

let generation = 0;
let controller = null;

const cacheKey = (date) => `${shift.value}|${date}`;

const days = computed(() =>
  Object.fromEntries(dates.value.map((d) => [d, cache.value[cacheKey(d)]]))
);

const ready = computed(
  () =>
    baseLoaded.value &&
    !loading.value &&
    !error.value &&
    dates.value.every((d) => Boolean(days.value[d]))
);

const recap = computed(() =>
  buildSpvRecap({
    factory: props.factory,
    includeGm3: includeGm3.value,
    settings: settings.value,
    assignments: assignments.value,
    lineLayout: props.lineLayout,
    dates: dates.value,
    days: days.value,
  })
);

async function load(force = false) {
  const current = ++generation;
  controller?.abort();
  controller = new AbortController();
  const signal = controller.signal;

  loading.value = true;
  error.value = "";
  progress.value = "";

  try {
    if (force || !baseLoaded.value) {
      baseLoaded.value = false;
      progress.value = "Mengambil data line dan SPV...";
      const [settingData, spvData] = await Promise.all([
        getMachineSettings(),
        getSpvLineAssignments(props.factory),
      ]);
      if (current !== generation) return;
      settings.value = Array.isArray(settingData) ? settingData : [];
      assignments.value = Array.isArray(spvData?.assignments)
        ? spvData.assignments
        : [];
      baseLoaded.value = true;
    }
    if (force) cache.value = {};

    const selectedShift = shift.value;
    const pending = dates.value.filter((d) => !cache.value[`${selectedShift}|${d}`]);
    for (let i = 0; i < pending.length; i++) {
      const d = pending[i];
      progress.value = `Mengambil data ${formatRecapDate(d)} (${i + 1}/${pending.length})...`;
      const data = await getProductivity(d, { shift: selectedShift, signal });
      if (current !== generation) return;
      cache.value = { ...cache.value, [`${selectedShift}|${d}`]: data };
    }
  } catch (err) {
    if (current !== generation || signal.aborted) return;
    error.value = `Gagal mengambil rekap SPV: ${err?.message || err}`;
  } finally {
    if (current === generation) {
      loading.value = false;
      progress.value = "";
    }
  }
}

function addDate() {
  inputError.value = "";
  const d = newDate.value;
  if (!d) {
    inputError.value = "Pilih tanggal yang akan ditambahkan.";
    return;
  }
  if (dates.value.includes(d)) {
    inputError.value = "Tanggal tersebut sudah ada di rekap.";
    return;
  }
  if (dates.value.length >= MAX_RECAP_DATES) {
    inputError.value = `Maksimal ${MAX_RECAP_DATES} tanggal.`;
    return;
  }
  dates.value = [...dates.value, d].sort();
  newDate.value = "";
  load();
}

function removeDate(d) {
  if (dates.value.length <= 1) return;
  inputError.value = "";
  dates.value = dates.value.filter((x) => x !== d);
  load();
}

function download() {
  if (!ready.value) return;
  try {
    exportSpvRecapExcel({
      factory: props.factory,
      rows: recap.value.rows,
      total: recap.value.total,
      dates: dates.value,
    });
  } catch (err) {
    inputError.value = `Gagal export Excel: ${err?.message || err}`;
  }
}

function onKey(event) {
  if (event.key === "Escape") emit("close");
}

onMounted(() => {
  document.addEventListener("keydown", onKey);
  load();
});

onBeforeUnmount(() => {
  generation += 1;
  controller?.abort();
  document.removeEventListener("keydown", onKey);
});
</script>

<template>
  <Teleport to="body">
    <div class="recap-overlay" @click.self="emit('close')">
      <section class="recap-modal" role="dialog" aria-modal="true" aria-label="Rekap SPV">
        <header class="recap-head">
          <div>
            <h2>Rekap SPV — {{ factory }}</h2>
            <p>Jumlah mesin per line berdasarkan Utilisasi Mesin harian</p>
          </div>
          <button type="button" class="recap-close" aria-label="Tutup" @click="emit('close')">×</button>
        </header>

        <div class="recap-toolbar">
          <div class="date-list">
            <span v-for="d in dates" :key="d" class="date-chip">
              {{ formatRecapDate(d) }}
              <button
                v-if="dates.length > 1"
                type="button"
                :aria-label="`Hapus tanggal ${formatRecapDate(d)}`"
                @click="removeDate(d)"
              >×</button>
            </span>
          </div>

          <div class="add-date">
            <input
              v-model="newDate"
              type="date"
              :max="today()"
              :disabled="dates.length >= MAX_RECAP_DATES"
              aria-label="Tanggal pembanding"
              @keydown.enter.prevent="addDate"
            />
            <button
              type="button"
              class="recap-btn"
              :disabled="dates.length >= MAX_RECAP_DATES"
              @click="addDate"
            >
              + Tambah Tanggal
            </button>
          </div>

          <label class="recap-field">
            Shift
            <select v-model="shift" @change="load()">
              <option value="CURRENT">Current Shift</option>
              <option value="ALL">All Shifts</option>
              <option value="SHIFT_1">Shift 1</option>
              <option value="SHIFT_2">Shift 2</option>
              <option value="SHIFT_3">Shift 3</option>
            </select>
          </label>

          <label v-if="factory === 'GM1'" class="recap-check">
            <input v-model="includeGm3" type="checkbox" />
            Gabungkan GM3
          </label>

          <div class="recap-actions">
            <button type="button" class="recap-btn" :disabled="loading" @click="load(true)">
              Refresh
            </button>
            <button type="button" class="recap-btn export" :disabled="!ready" @click="download">
              Export Excel
            </button>
          </div>
        </div>

        <div v-if="inputError" class="recap-message warning">{{ inputError }}</div>
        <div v-if="loading" class="recap-message">{{ progress || "Memuat data..." }}</div>
        <div v-else-if="error" class="recap-message error">
          {{ error }}
          <button type="button" class="recap-btn" @click="load()">Coba lagi</button>
        </div>

        <div v-else-if="ready" class="recap-table-wrap">
          <table class="recap-table">
            <thead>
              <tr>
                <th rowspan="2">Line</th>
                <th rowspan="2">SPV</th>
                <th rowspan="2">Jumlah Template</th>
                <th v-for="d in dates" :key="d" colspan="3" class="date-head">
                  {{ formatRecapDate(d) }}
                </th>
              </tr>
              <tr>
                <template v-for="d in dates" :key="d">
                  <th class="date-head" title="Utilisasi ≥ 80%">Good</th>
                  <th class="date-head" title="Utilisasi 50% sampai di bawah 80%">Under 80%</th>
                  <th class="date-head" title="Utilisasi di bawah 50%">Under 50%</th>
                </template>
              </tr>
            </thead>
            <tbody>
              <tr v-for="row in recap.rows" :key="row.key">
                <td>{{ row.line }}</td>
                <td class="spv-name">{{ row.spv }}</td>
                <td>{{ row.template }}</td>
                <template v-for="d in dates" :key="d">
                  <td>{{ row.days[d].good }}</td>
                  <td>{{ row.days[d].under80 }}</td>
                  <td>{{ row.days[d].under50 }}</td>
                </template>
              </tr>
              <tr v-if="!recap.rows.length">
                <td :colspan="3 + dates.length * 3">Belum ada mesin terpasang di factory ini.</td>
              </tr>
            </tbody>
            <tfoot>
              <tr>
                <td></td>
                <td class="spv-name">Total</td>
                <td>{{ recap.total.template }}</td>
                <template v-for="d in dates" :key="d">
                  <td>{{ recap.total.days[d].good }}</td>
                  <td>{{ recap.total.days[d].under80 }}</td>
                  <td>{{ recap.total.days[d].under50 }}</td>
                </template>
              </tr>
            </tfoot>
          </table>
        </div>

        <footer class="recap-foot">
          <span>
            <b>Good</b>: ≥ 80% · <b>Under 80%</b>: 50%–&lt;80% ·
            <b>Under 50%</b>: &lt; 50%, termasuk mesin tanpa data proses atau tanpa nilai utilisasi.
            Line dan SPV mengikuti penempatan terbaru di Location Template.
          </span>
          <button type="button" class="recap-btn" @click="emit('close')">Tutup</button>
        </footer>
      </section>
    </div>
  </Teleport>
</template>

<style scoped>
.recap-overlay {
  position: fixed;
  inset: 0;
  z-index: 10000;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 20px;
  background: rgba(15, 23, 42, 0.55);
}
.recap-modal {
  width: min(1400px, 100%);
  max-height: calc(100vh - 40px);
  display: flex;
  flex-direction: column;
  background: #fff;
  border-radius: 18px;
  box-shadow: 0 24px 60px rgba(15, 23, 42, 0.3);
  overflow: hidden;
  color: #0f172a;
}
.recap-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 12px;
  padding: 16px 20px;
  border-bottom: 1px solid #dbeafe;
}
.recap-head h2 {
  margin: 0;
  font-size: 20px;
  font-weight: 900;
}
.recap-head p {
  margin: 4px 0 0;
  color: #64748b;
  font-size: 13px;
}
.recap-close {
  width: 36px;
  height: 36px;
  border: 1px solid #e2e8f0;
  border-radius: 10px;
  background: #fff;
  font-size: 22px;
  cursor: pointer;
}
.recap-toolbar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px 14px;
  padding: 14px 20px;
}
.date-list,
.add-date,
.recap-actions,
.recap-field,
.recap-check {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px;
}
.date-chip {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 6px 10px;
  border-radius: 999px;
  background: #dcfce7;
  border: 1px solid #86efac;
  font-size: 12px;
  font-weight: 800;
}
.date-chip button {
  border: 0;
  background: transparent;
  cursor: pointer;
  font-size: 15px;
  line-height: 1;
  padding: 0;
}
.recap-toolbar input[type="date"],
.recap-toolbar select {
  height: 36px;
  padding: 0 8px;
  border: 1px solid #cbd5e1;
  border-radius: 9px;
  background: #fff;
  color: #0f172a;
  font-size: 13px;
}
.recap-field,
.recap-check {
  font-size: 13px;
  font-weight: 700;
}
.recap-actions {
  margin-left: auto;
}
.recap-btn {
  min-height: 36px;
  padding: 0 12px;
  border: 1px solid #cbd5e1;
  border-radius: 9px;
  background: #fff;
  color: #0f172a;
  font-size: 13px;
  font-weight: 800;
  cursor: pointer;
}
.recap-btn.export {
  background: #16a34a;
  border-color: #16a34a;
  color: #fff;
}
.recap-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}
.recap-message {
  margin: 0 20px 14px;
  padding: 12px 14px;
  border-radius: 10px;
  background: #f8fafc;
  font-size: 13px;
  font-weight: 700;
}
.recap-message.error {
  background: #fef2f2;
  color: #b91c1c;
}
.recap-message.warning {
  background: #fffbeb;
  color: #92400e;
}
.recap-table-wrap {
  margin: 0 20px;
  overflow: auto;
  min-height: 0;
}
.recap-table {
  width: 100%;
  min-width: 0;
  border-collapse: separate;
  border-spacing: 0;
  font-size: 13px;
  text-align: center;
  border-top: 1px solid #334155;
  border-left: 1px solid #334155;
}
.recap-table th,
.recap-table td {
  border-right: 1px solid #334155;
  border-bottom: 1px solid #334155;
  padding: 8px 10px;
  white-space: nowrap;
}
.recap-table th {
  background: #f8cbad;
  color: #0f172a;
  text-align: center;
  vertical-align: middle;
  text-transform: none;
  letter-spacing: normal;
  font-size: 13px;
  font-weight: 800;
}
.recap-table th.date-head {
  background: #00ff00;
}
.recap-table td {
  vertical-align: middle;
}
.recap-table td.spv-name {
  text-align: left;
  min-width: 130px;
}
.recap-table tfoot td {
  background: #ffff00;
  font-weight: 900;
}
.recap-foot {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 12px;
  padding: 14px 20px;
  color: #64748b;
  font-size: 12px;
}
@media (max-width: 640px) {
  .recap-overlay {
    padding: 8px;
  }
  .recap-modal {
    max-height: calc(100vh - 16px);
  }
  .recap-head,
  .recap-toolbar,
  .recap-foot {
    padding: 12px;
  }
  .recap-table-wrap {
    margin: 0 12px;
  }
  .recap-actions {
    margin-left: 0;
  }
  .recap-foot {
    flex-direction: column;
    align-items: stretch;
  }
}
</style>
