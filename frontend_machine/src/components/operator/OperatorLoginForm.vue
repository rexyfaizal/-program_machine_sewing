<script setup>
defineProps({
  saving: Boolean,
  loading: Boolean,
  forceReplace: Boolean,

  operatorName: String,
  operatorBranch: String,

  employeeOptions: {
    type: Array,
    default: () => [],
  },
  employeeSearching: Boolean,
  showEmployeeOptions: Boolean,
  employeeLabel: {
    type: Function,
    required: true,
  },

  woOptions: {
    type: Array,
    default: () => [],
  },
  woSearching: Boolean,
  showWoOptions: Boolean,

  styleOptions: {
    type: Array,
    default: () => [],
  },
  styleSearching: Boolean,
  showStyleOptions: Boolean,

  processOptions: {
    type: Array,
    default: () => [],
  },
  processSearching: Boolean,
  showProcessOptions: Boolean,
});

const operatorNik = defineModel("operatorNik", {
  type: String,
  default: "",
});

const woNo = defineModel("woNo", {
  type: String,
  default: "",
});

const processName = defineModel("processName", {
  type: String,
  default: "",
});

const styleName = defineModel("styleName", {
  type: String,
  default: "",
});

const emit = defineEmits([
  "input-employee",
  "focus-employee",
  "blur-employee",
  "select-employee",

  "input-wo",
  "focus-wo",
  "blur-wo",
  "select-wo",

  "input-style",
  "focus-style",
  "blur-style",
  "select-style",

  "input-process",
  "focus-process",
  "blur-process",
  "select-process",

  "submit-login",
]);

let lastPickKey = "";
let lastPickAt = 0;
let touchStartY = 0;
let touchMoved = false;

function emitOnce(eventName, payload, key) {
  const now = Date.now();
  const pickKey = `${eventName}:${key}`;

  if (lastPickKey === pickKey && now - lastPickAt < 500) {
    return;
  }

  lastPickKey = pickKey;
  lastPickAt = now;

  emit(eventName, payload);
}

function onSuggestTouchStart(event) {
  touchMoved = false;
  touchStartY = Number(event?.touches?.[0]?.clientY || 0);
}

function onSuggestTouchMove(event) {
  const y = Number(event?.touches?.[0]?.clientY || 0);
  if (Math.abs(y - touchStartY) > 8) {
    touchMoved = true;
  }
}

function pickEmployee(emp) {
  if (touchMoved) return;
  emitOnce("select-employee", emp, `${emp?.nik || ""}-${emp?.name || ""}`);
}

function pickWo(item) {
  if (touchMoved) return;
  emitOnce("select-wo", item, `${item || ""}`);
}

function pickStyle(item) {
  if (touchMoved) return;
  emitOnce("select-style", item, `${item?.styleName || ""}`);
}

function pickProcess(item) {
  if (touchMoved) return;
  emitOnce(
    "select-process",
    item,
    `${item?.id || ""}-${item?.processName || ""}`
  );
}
</script>

<template>
  <form class="form" @submit.prevent="emit('submit-login')">
    <label class="field">
      <span>NIK Operator</span>

      <div class="suggest-wrap">
        <input
          v-model="operatorNik"
          type="text"
          placeholder="Ketik NIK"
          autocomplete="off"
          inputmode="numeric"
          enterkeyhint="done"
          @input="emit('input-employee')"
          @focus="emit('focus-employee')"
          @blur="emit('blur-employee')"
        />

        <div
          v-if="showEmployeeOptions && (employeeSearching || employeeOptions.length)"
          class="suggest-box"
        >
          <div v-if="employeeSearching" class="suggest-loading">
            Mencari operator...
          </div>

          <button
            v-for="emp in employeeOptions"
            :key="`emp-${emp.nik}-${emp.name}`"
            type="button"
            class="suggest-item"
            @touchstart="onSuggestTouchStart"
            @touchmove="onSuggestTouchMove"
            @mousedown.prevent
            @click.prevent.stop="pickEmployee(emp)"
          >
            <strong>{{ emp.nik }}</strong>
            <span>{{ emp.name }}</span>
            <small v-if="emp.branchdetail">{{ emp.branchdetail }}</small>
          </button>
        </div>
      </div>
    </label>

    <label class="field">
      <span>Nama Operator</span>
      <input
        :value="operatorName"
        type="text"
        placeholder="Nama otomatis setelah pilih NIK"
        readonly
      />
    </label>

    <label v-if="operatorBranch" class="field">
      <span>Branch</span>
      <input :value="operatorBranch" type="text" readonly />
    </label>

    <label class="field">
      <span>WO</span>

      <div class="suggest-wrap">
        <input
          v-model="woNo"
          type="text"
          placeholder="Ketik / pilih WO terlebih dahulu"
          autocomplete="off"
          enterkeyhint="done"
          @input="emit('input-wo')"
          @focus="emit('focus-wo')"
          @blur="emit('blur-wo')"
        />

        <div
          v-if="showWoOptions && (woSearching || woOptions.length)"
          class="suggest-box"
        >
          <div v-if="woSearching" class="suggest-loading">
            Mencari WO...
          </div>

          <button
            v-for="item in woOptions"
            :key="`wo-${item}`"
            type="button"
            class="suggest-item style-only"
            @touchstart="onSuggestTouchStart"
            @touchmove="onSuggestTouchMove"
            @mousedown.prevent
            @click.prevent.stop="pickWo(item)"
          >
            <strong>{{ item }}</strong>
          </button>
        </div>
      </div>
    </label>

    <label class="field">
      <span>Style</span>

      <div class="suggest-wrap">
        <input
          v-model="styleName"
          type="text"
          placeholder="Pilih style sesuai WO"
          autocomplete="off"
          enterkeyhint="done"
          :disabled="!woNo"
          @input="emit('input-style')"
          @focus="emit('focus-style')"
          @blur="emit('blur-style')"
        />

        <div
          v-if="showStyleOptions && (styleSearching || styleOptions.length)"
          class="suggest-box"
        >
          <div v-if="styleSearching" class="suggest-loading">
            Mencari style...
          </div>

          <button
            v-for="item in styleOptions"
            :key="`style-${item.styleName}`"
            type="button"
            class="suggest-item style-only"
            @touchstart="onSuggestTouchStart"
            @touchmove="onSuggestTouchMove"
            @mousedown.prevent
            @click.prevent.stop="pickStyle(item)"
          >
            <strong>{{ item.styleName }}</strong>
          </button>
        </div>
      </div>
    </label>

    <label class="field">
      <span>Proses</span>

      <div class="suggest-wrap">
        <input
          v-model="processName"
          type="text"
          placeholder="Pilih proses sesuai style"
          autocomplete="off"
          enterkeyhint="done"
          :disabled="!woNo || !styleName"
          @input="emit('input-process')"
          @focus="emit('focus-process')"
          @blur="emit('blur-process')"
        />

        <div
          v-if="showProcessOptions && (processSearching || processOptions.length)"
          class="suggest-box"
        >
          <div v-if="processSearching" class="suggest-loading">
            Mencari proses...
          </div>

          <button
            v-for="item in processOptions"
            :key="`process-${item.id}-${item.processName}`"
            type="button"
            class="suggest-item"
            @touchstart="onSuggestTouchStart"
            @touchmove="onSuggestTouchMove"
            @mousedown.prevent
            @click.prevent.stop="pickProcess(item)"
          >
            <strong>{{ item.styleName }}</strong>
            <span>{{ item.processName }}</span>
          </button>
        </div>
      </div>
    </label>

    <div v-if="forceReplace" class="replace-note">
      Login ini akan mengganti operator aktif sebelumnya.
    </div>

    <button class="btn-save" type="submit" :disabled="saving || loading">
      {{ saving ? "Login..." : "Login Operator" }}
    </button>
  </form>
</template>