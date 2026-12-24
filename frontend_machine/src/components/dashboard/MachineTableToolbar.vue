<script setup>
import { computed, ref, watch } from "vue";
import {
  MONTH_LABELS_ID,
  formatDateRangeLabel,
  getMonthRangeByIndex,
  getMonthWeekOptions,
  todayLocal,
} from "../../utils/format";
import { getOrderedRange } from "../../utils/dashboardExportExcel";
import MachineTableColumnPicker from "./MachineTableColumnPicker.vue";

const props = defineProps({
  loading: {
    type: Boolean,
    default: false,
  },
  showActions: {
    type: Boolean,
    default: false,
  },
  selectedDate: {
    type: String,
    default: "",
  },
  startDate: {
    type: String,
    default: "",
  },
  endDate: {
    type: String,
    default: "",
  },
  keyword: {
    type: String,
    default: "",
  },
  locationValue: {
    type: String,
    default: "ALL",
  },
  locationOptions: {
    type: Array,
    default: () => [],
  },
  shiftValue: {
    type: String,
    default: "CURRENT",
  },
  shiftOptions: {
    type: Array,
    default: () => [],
  },
  showShiftFilter: {
    type: Boolean,
    default: false,
  },
  statusValue: {
    type: String,
    default: "ALL",
  },
  statusOptions: {
    type: Array,
    default: () => [
      { value: "ALL", label: "All Status" },
      { value: "GOOD", label: "GOOD" },
      { value: "NORMAL", label: "NORMAL" },
      { value: "BAD", label: "BAD" },
    ],
  },
  columnPickerOpen: {
    type: Boolean,
    default: false,
  },
  columnPickerColumns: {
    type: Array,
    default: () => [],
  },
  columnVisibility: {
    type: Object,
    default: () => ({}),
  },
  columnHiddenCount: {
    type: Number,
    default: 0,
  },
});

const emit = defineEmits([
  "update:selectedDate",
  "update:startDate",
  "update:endDate",
  "update:keyword",
  "update:locationValue",
  "update:shiftValue",
  "update:statusValue",
  "dateChange",
  "download",
  "open-qr",
  "toggle-column-picker",
  "close-column-picker",
  "toggle-column",
  "show-all-columns",
]);

const now = new Date();
const viewMode = ref("day");
const rangeStart = ref(props.startDate || props.selectedDate || todayLocal());
const rangeEnd = ref(
  props.endDate || props.startDate || props.selectedDate || todayLocal()
);
const pickerYear = ref(now.getFullYear());
const pickerMonth = ref(now.getMonth());
const pickerWeek = ref(1);

watch(
  () => [props.startDate, props.endDate],
  ([start, end]) => {
    const startText = String(start || "").trim();
    const endText = String(end || startText).trim();
    if (!startText) return;

    rangeStart.value = startText;
    rangeEnd.value = endText;
  }
);

const searchPlaceholder = computed(() => {
  if (props.showActions) {
    return "Search machines, UUID, status, area, location, operator, operator note...";
  }

  return "Search machines, status, area, location, operator logged in, operator note...";
});

const weekOptions = computed(() =>
  getMonthWeekOptions(pickerYear.value, pickerMonth.value)
);

function applyRange(start, end) {
  emit("update:startDate", start);
  emit("update:endDate", end);
  emit("update:selectedDate", start);
  emit("dateChange");
}

function applyCurrentSelection() {
  if (viewMode.value === "day") {
    const ordered = getOrderedRange(
      rangeStart.value,
      rangeEnd.value,
      todayLocal()
    );
    rangeStart.value = ordered.start;
    rangeEnd.value = ordered.end;
    applyRange(ordered.start, ordered.end);
    return;
  }

  if (viewMode.value === "week") {
    const weeks = weekOptions.value;
    const week =
      weeks.find((item) => item.weekNo === Number(pickerWeek.value)) || weeks[0];
    if (!week) return;
    pickerWeek.value = week.weekNo;
    applyRange(week.start, week.end);
    return;
  }

  const range = getMonthRangeByIndex(pickerYear.value, pickerMonth.value);
  applyRange(range.start, range.end);
}

function syncPickerFromRangeStart() {
  const raw = String(rangeStart.value || "").trim();
  const base = raw ? new Date(`${raw}T00:00:00`) : new Date();
  if (Number.isNaN(base.getTime())) return;
  pickerYear.value = base.getFullYear();
  pickerMonth.value = base.getMonth();
}

function updateViewMode(mode) {
  const next = String(mode || "day");
  if (viewMode.value === next) return;
  viewMode.value = next;
  syncPickerFromRangeStart();
  if (viewMode.value === "week" && !weekOptions.value.some((item) => item.weekNo === pickerWeek.value)) {
    pickerWeek.value = weekOptions.value[0]?.weekNo || 1;
  }
  applyCurrentSelection();
}

function updateMonth(event) {
  pickerMonth.value = Number(event.target.value);
  if (viewMode.value === "week" && !weekOptions.value.some((item) => item.weekNo === pickerWeek.value)) {
    pickerWeek.value = weekOptions.value[0]?.weekNo || 1;
  }
  applyCurrentSelection();
}

function updateWeek(event) {
  pickerWeek.value = Number(event.target.value);
  applyCurrentSelection();
}

function updateRangeStart(event) {
  const value = String(event.target.value || "").trim();
  if (!value) return;
  rangeStart.value = value;
  syncPickerFromRangeStart();
  applyCurrentSelection();
}

function updateRangeEnd(event) {
  const value = String(event.target.value || "").trim();
  if (!value) return;
  rangeEnd.value = value;
  applyCurrentSelection();
}

function updateKeyword(event) {
  emit("update:keyword", event.target.value);
}

function updateLocation(event) {
  emit("update:locationValue", event.target.value);
  emit("dateChange");
}

function updateShift(event) {
  emit("update:shiftValue", event.target.value);
  emit("dateChange");
}

function updateStatus(event) {
  emit("update:statusValue", event.target.value);
}

const rangeLabel = computed(() => {
  const start = String(props.startDate || props.selectedDate || rangeStart.value || "").trim();
  const end = String(props.endDate || start).trim();
  return formatDateRangeLabel(start, end);
});
</script>

<template>
  <div class="table-toolbar simple-toolbar">
    <div v-if="viewMode === 'day'" class="table-filter date-range-filter">
      <span>Tanggal</span>
      <div class="date-range-inputs">
        <input
          type="date"
          class="date-range-input"
          :value="rangeStart"
          aria-label="Dari tanggal"
          @input="updateRangeStart"
        />
        <span class="date-range-sep">s/d</span>
        <input
          type="date"
          class="date-range-input"
          :value="rangeEnd"
          aria-label="Sampai tanggal"
          @input="updateRangeEnd"
        />
      </div>
    </div>

    <div class="table-filter view-filter">
      <span>Periode</span>
      <div class="view-switch">
        <button
          type="button"
          class="view-btn"
          :class="{ active: viewMode === 'day' }"
          @click="updateViewMode('day')"
        >
          Hari
        </button>
        <button
          type="button"
          class="view-btn"
          :class="{ active: viewMode === 'week' }"
          @click="updateViewMode('week')"
        >
          Minggu
        </button>
        <button
          type="button"
          class="view-btn"
          :class="{ active: viewMode === 'month' }"
          @click="updateViewMode('month')"
        >
          Bulan
        </button>
      </div>
    </div>

    <label v-if="viewMode === 'week'" class="table-filter">
      <span>Pilih minggu</span>
      <select :value="pickerWeek" @change="updateWeek">
        <option
          v-for="week in weekOptions"
          :key="week.weekNo"
          :value="week.weekNo"
        >
          Minggu {{ week.weekNo }} ({{ week.rangeLabel }})
        </option>
      </select>
    </label>

    <label v-if="viewMode === 'month'" class="table-filter">
      <span>Pilih bulan</span>
      <select :value="pickerMonth" @change="updateMonth">
        <option
          v-for="(name, index) in MONTH_LABELS_ID"
          :key="name"
          :value="index"
        >
          {{ name }}
        </option>
      </select>
    </label>

    <label class="table-filter area-filter">
      <span>Area</span>
      <select :value="props.locationValue" @change="updateLocation">
        <option value="ALL">All GM</option>
        <option
          v-for="location in props.locationOptions"
          :key="location"
          :value="location"
        >
          {{ location }}
        </option>
      </select>
    </label>

    <label v-if="props.showShiftFilter" class="table-filter area-filter">
      <span>Shift</span>
      <select :value="props.shiftValue" @change="updateShift">
        <option
          v-for="shift in props.shiftOptions"
          :key="shift.value"
          :value="shift.value"
        >
          {{ shift.label }}
        </option>
      </select>
    </label>

    <label class="table-filter area-filter">
      <span>Status</span>
      <select :value="props.statusValue" @change="updateStatus">
        <option
          v-for="status in props.statusOptions"
          :key="status.value"
          :value="status.value"
        >
          {{ status.label }}
        </option>
      </select>
    </label>

    <label class="table-filter search-filter">
      <span>Search</span>
      <input
        type="text"
        :value="props.keyword"
        :placeholder="searchPlaceholder"
        @input="updateKeyword"
      />
    </label>

    <MachineTableColumnPicker
      :open="props.columnPickerOpen"
      :columns="props.columnPickerColumns"
      :visibility="props.columnVisibility"
      :hidden-count="props.columnHiddenCount"
      @toggle-open="emit('toggle-column-picker')"
      @close="emit('close-column-picker')"
      @toggle-column="emit('toggle-column', $event)"
      @show-all="emit('show-all-columns')"
    />

    <div class="toolbar-actions">
      <button
        v-if="props.showActions"
        type="button"
        class="qr-btn"
        @click="emit('open-qr')"
      >
        Generate QR Mesin
      </button>

      <button
        type="button"
        class="download-btn"
        :disabled="props.loading"
        @click="emit('download')"
      >
        Export Excel
      </button>
    </div>
  </div>
  <p class="range-line">Range: {{ rangeLabel }}</p>
</template>
