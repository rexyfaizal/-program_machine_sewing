<script setup>
import { onBeforeUnmount, ref } from "vue";
import ProcessStylePagination from "./ProcessStylePagination.vue";
import { formatCtNumber } from "../../utils/operatorCt";
import { saveMasterIeStandar } from "../../api/machineApi";

const props = defineProps({
  loading: {
    type: Boolean,
    default: false,
  },
  isAdmin: {
    type: Boolean,
    default: false,
  },
  rows: {
    type: Array,
    default: () => [],
  },
  keyword: {
    type: String,
    default: "",
  },
  source: {
    type: String,
    default: "gcc-live",
  },
  sourceMessage: {
    type: String,
    default: "",
  },
  totalRows: {
    type: Number,
    default: 0,
  },
  startIndex: {
    type: Number,
    default: 0,
  },
  endIndex: {
    type: Number,
    default: 0,
  },
  currentPage: {
    type: Number,
    default: 1,
  },
  totalPages: {
    type: Number,
    default: 1,
  },
  visiblePages: {
    type: Array,
    default: () => [],
  },
});

const emit = defineEmits([
  "update:keyword",
  "search",
  "schedule-search",
  "prev",
  "next",
  "go",
  "standar-saved",
]);

function formatNum(value) {
  const n = Number(value);
  if (!Number.isFinite(n)) return "-";
  return formatCtNumber(n);
}

function formatDecimal(value) {
  if (value === null || value === undefined || value === "") return "-";
  const n = Number(value);
  if (!Number.isFinite(n)) return "-";
  return String(Number(n.toFixed(4)));
}

function formatSmv(value) {
  const n = Number(value);
  if (!Number.isFinite(n)) return "-";
  return String(Number(n.toFixed(6)));
}

/* ---------- Helper angka (boleh koma desimal, kosong = null) ---------- */

// return { ok, value } ; value null kalau kosong
function parseDraft(text) {
  let s = String(text ?? "").trim().replace(/\s+/g, "");
  if (!s) return { ok: true, value: null };
  if (s.includes(",") && s.includes(".")) {
    s = s.replace(/\./g, "").replace(",", ".");
  } else if (s.includes(",")) {
    s = s.replace(",", ".");
  }
  if (!/^\d+(\.\d+)?$/.test(s)) return { ok: false, value: null };
  return { ok: true, value: Number(s) };
}

function toDraft(value) {
  if (value === null || value === undefined || value === "") return "";
  const n = Number(value);
  return Number.isFinite(n) ? String(Number(n.toFixed(4))) : "";
}

/* ---------- Pesan ---------- */

const flashMessage = ref("");
const flashType = ref("success");
let flashTimer = null;

function showFlash(message, type = "success") {
  flashMessage.value = message;
  flashType.value = type;
  if (flashTimer) clearTimeout(flashTimer);
  flashTimer = setTimeout(() => {
    flashMessage.value = "";
  }, 6000);
}

onBeforeUnmount(() => {
  if (flashTimer) clearTimeout(flashTimer);
});

/* ---------- Edit inline ---------- */

const editingKey = ref("");
const draftStandar = ref("");
const draftTargetan = ref("");
const savingEdit = ref(false);

function rowKey(row, index) {
  return `${row.woNo}-${row.headerId}-${row.style}-${row.namaProses}-${index}`;
}

function startEdit(row, index) {
  if (!props.isAdmin) return;
  editingKey.value = rowKey(row, index);
  draftStandar.value = toDraft(row.standar);
  draftTargetan.value = toDraft(row.targetan);
}

function cancelEdit() {
  editingKey.value = "";
  draftStandar.value = "";
  draftTargetan.value = "";
}

async function submitEdit(row) {
  if (savingEdit.value) return;

  const standar = parseDraft(draftStandar.value);
  const targetan = parseDraft(draftTargetan.value);
  if (!standar.ok || !targetan.ok) {
    showFlash("STANDAR / TARGETAN harus angka (boleh desimal, tidak negatif).", "error");
    return;
  }

  savingEdit.value = true;
  try {
    const res = await saveMasterIeStandar({
      namaProses: row.namaProses,
      standar: standar.value,
      targetan: targetan.value,
    });
    showFlash(res?.message || "Tersimpan.");
    cancelEdit();
    emit("standar-saved");
  } catch (err) {
    showFlash(err?.message || "Gagal menyimpan.", "error");
  } finally {
    savingEdit.value = false;
  }
}

</script>

<template>
  <section class="table-card">
    <div class="table-toolbar">
      <div class="table-title-area">
        <div>
          <h2>
            {{ props.keyword ? "Hasil Pencarian Master IE" : "List Master IE (Lokal GCC)" }}
          </h2>
          <p>
            Sumber: tabel lokal <strong>gcc_smv_process</strong>.
            Menampilkan {{ props.totalRows ? props.startIndex + 1 : 0 }}
            - {{ props.endIndex }} dari {{ props.totalRows }} data.
          </p>
          <p v-if="props.sourceMessage" class="source-note">
            {{ props.sourceMessage }}
          </p>
        </div>

        <span class="table-count-badge">
          {{ props.totalRows }} data
        </span>
      </div>

      <div class="search-box">
        <input
          :value="props.keyword"
          type="text"
          placeholder="Cari style / proses / proses id / buyer / mesin..."
          @input="
            emit('update:keyword', $event.target.value);
            emit('schedule-search');
          "
          @keyup.enter="emit('search')"
        />

        <button type="button" class="btn-primary small" @click="emit('search')">
          Cari
        </button>
      </div>
    </div>

    <div v-if="flashMessage" class="alert flash-alert" :class="flashType">
      {{ flashMessage }}
    </div>

    <div v-if="props.loading" class="loading-box">
      Mengambil data lokal...
    </div>

    <div v-else class="table-wrap">
      <table class="gcc-table">
        <thead>
          <tr>
            <th>No</th>
            <th>WO</th>
            <th>Tanggal</th>
            <th>Buyer</th>
            <th>Style</th>
            <th>Item</th>
            <th>Nama Proses</th>
            <th>Proses ID</th>
            <th>Cycle Time</th>
            <th>SMV Minute</th>
            <th>Output/H</th>
            <th>Standart Time Sewing</th>
            <th title="Output per Cycle">O/C</th>
            <th>Mesin</th>
            <th v-if="props.isAdmin">Aksi</th>
          </tr>
        </thead>

        <tbody>
          <tr v-if="!props.rows.length">
            <td :colspan="props.isAdmin ? 15 : 14" class="empty">
              {{
                props.keyword
                  ? "Tidak ketemu. Coba kata kunci lain atau Sinkron ulang."
                  : "Cache kosong. Klik Sinkron GCC WO → Tabel Lokal dulu."
              }}
            </td>
          </tr>

          <tr
            v-for="(row, index) in props.rows"
            :key="rowKey(row, index)"
            :class="{ editing: editingKey === rowKey(row, index) }"
          >
            <td>{{ index + 1 }}</td>
            <td>
              <strong>{{ row.woNo || "-" }}</strong>
            </td>
            <td>{{ row.tanggal || "-" }}</td>
            <td>{{ row.buyer || "-" }}</td>
            <td>
              <strong>{{ row.style || "-" }}</strong>
            </td>
            <td>{{ row.item || "-" }}</td>
            <td>{{ row.namaProses || "-" }}</td>
            <td>{{ row.prosesId || "-" }}</td>
            <td class="ct-cell">{{ formatNum(row.cycleTime) }}</td>
            <td class="ct-cell">{{ formatSmv(row.smvMinute) }}</td>
            <td class="ct-cell">{{ formatNum(row.outputPerH) }}</td>

            <template v-if="editingKey === rowKey(row, index)">
              <td class="ct-cell">
                <input
                  v-model="draftStandar"
                  class="cell-input"
                  type="text"
                  inputmode="decimal"
                  placeholder="std time"
                  @keyup.enter="submitEdit(row)"
                  @keyup.esc="cancelEdit"
                />
              </td>
              <td class="ct-cell">
                <input
                  v-model="draftTargetan"
                  class="cell-input"
                  type="text"
                  inputmode="decimal"
                  placeholder="output"
                  @keyup.enter="submitEdit(row)"
                  @keyup.esc="cancelEdit"
                />
              </td>
            </template>
            <template v-else>
              <td class="ct-cell">{{ formatDecimal(row.standar) }}</td>
              <td class="ct-cell">{{ formatDecimal(row.targetan) }}</td>
            </template>

            <td>{{ row.mesin || "-" }}</td>

            <td v-if="props.isAdmin" class="action-cell">
              <template v-if="editingKey === rowKey(row, index)">
                <button
                  type="button"
                  class="btn-primary small"
                  :disabled="savingEdit"
                  @click="submitEdit(row)"
                >
                  {{ savingEdit ? "..." : "Simpan" }}
                </button>
                <button
                  type="button"
                  class="btn-soft small"
                  :disabled="savingEdit"
                  @click="cancelEdit"
                >
                  Batal
                </button>
              </template>
              <button
                v-else
                type="button"
                class="btn-soft small"
                @click="startEdit(row, index)"
              >
                Edit
              </button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <ProcessStylePagination
      v-if="!props.loading && props.totalRows"
      :total-rows="props.totalRows"
      :start-index="props.startIndex"
      :end-index="props.endIndex"
      :current-page="props.currentPage"
      :total-pages="props.totalPages"
      :visible-pages="props.visiblePages"
      @prev="emit('prev')"
      @next="emit('next')"
      @go="emit('go', $event)"
    />
  </section>
</template>

<style scoped>
.flash-alert {
  margin: 12px 16px 0;
}

.cell-input {
  width: 90px;
  height: 32px;
  padding: 0 8px;
  border: 1px solid #60a5fa;
  border-radius: 8px;
  background: #ffffff;
  font-weight: 800;
  text-align: right;
}

.cell-input:focus {
  outline: 2px solid #2563eb;
  outline-offset: -1px;
}

tr.editing td {
  background: #eff6ff;
}

.action-cell {
  white-space: nowrap;
}

.action-cell .btn-soft,
.action-cell .btn-primary {
  margin-right: 6px;
}
</style>
