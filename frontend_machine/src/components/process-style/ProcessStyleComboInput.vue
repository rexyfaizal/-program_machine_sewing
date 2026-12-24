<script setup>
import { computed, ref, watch } from "vue";

const props = defineProps({
  modelValue: { type: String, default: "" },
  options: { type: Array, default: () => [] },
  placeholder: { type: String, default: "" },
  /**
   * true  = filter ikut berubah saat mengetik (cocok sebagian, mis. Style)
   * false = filter berubah hanya saat memilih saran / Enter (cocok persis, mis. WO)
   */
  liveApply: { type: Boolean, default: false },
  maxItems: { type: Number, default: 8 },
});

const emit = defineEmits(["update:modelValue"]);

const text = ref(props.modelValue);
const open = ref(false);
const active = ref(0);

watch(
  () => props.modelValue,
  (value) => {
    if (value !== text.value) text.value = value;
  }
);

const suggestions = computed(() => {
  const q = text.value.trim().toLowerCase();
  const list = Array.isArray(props.options) ? props.options : [];

  if (!q) return list.slice(0, props.maxItems);

  const starts = [];
  const contains = [];
  for (const option of list) {
    const lower = String(option).toLowerCase();
    if (lower.startsWith(q)) starts.push(option);
    else if (lower.includes(q)) contains.push(option);
    if (starts.length >= props.maxItems) break;
  }
  return [...starts, ...contains].slice(0, props.maxItems);
});

watch(suggestions, () => {
  active.value = 0;
});

function parts(option) {
  const value = String(option);
  const q = text.value.trim().toLowerCase();
  if (!q) return { before: value, match: "", after: "" };
  const idx = value.toLowerCase().indexOf(q);
  if (idx < 0) return { before: value, match: "", after: "" };
  return {
    before: value.slice(0, idx),
    match: value.slice(idx, idx + q.length),
    after: value.slice(idx + q.length),
  };
}

function commit(value) {
  text.value = value;
  open.value = false;
  if (value !== props.modelValue) emit("update:modelValue", value);
}

function onInput(event) {
  text.value = event.target.value;
  open.value = true;
  if (props.liveApply) emit("update:modelValue", text.value);
  else if (!text.value.trim()) commit("");
}

function onKeydown(event) {
  if (event.key === "ArrowDown") {
    event.preventDefault();
    open.value = true;
    if (suggestions.value.length) {
      active.value = (active.value + 1) % suggestions.value.length;
    }
  } else if (event.key === "ArrowUp") {
    event.preventDefault();
    if (suggestions.value.length) {
      active.value =
        (active.value - 1 + suggestions.value.length) % suggestions.value.length;
    }
  } else if (event.key === "Enter") {
    event.preventDefault();
    const picked = open.value ? suggestions.value[active.value] : null;
    if (picked !== undefined && picked !== null) {
      commit(String(picked));
    } else if (props.liveApply) {
      commit(text.value.trim());
    }
  } else if (event.key === "Escape") {
    open.value = false;
  }
}

function onBlur() {
  open.value = false;
  const value = text.value.trim();

  if (props.liveApply) return;

  if (!value) {
    commit("");
    return;
  }

  // WO harus persis salah satu opsi; kalau tidak, kembali ke nilai terakhir.
  const exact = props.options.find(
    (option) => String(option).toLowerCase() === value.toLowerCase()
  );
  if (exact !== undefined) commit(String(exact));
  else text.value = props.modelValue;
}
</script>

<template>
  <div class="combo">
    <input
      :value="text"
      type="text"
      autocomplete="off"
      :placeholder="placeholder"
      @input="onInput"
      @focus="open = true"
      @blur="onBlur"
      @keydown="onKeydown"
    />

    <ul v-if="open && suggestions.length" class="combo-list" role="listbox">
      <li
        v-for="(option, index) in suggestions"
        :key="option"
        role="option"
        :aria-selected="index === active"
        :class="{ active: index === active }"
        @mousedown.prevent="commit(String(option))"
        @mouseenter="active = index"
      >
        <template v-for="p in [parts(option)]" :key="option">
          {{ p.before }}<mark v-if="p.match">{{ p.match }}</mark>{{ p.after }}
        </template>
      </li>
    </ul>

    <div
      v-else-if="open && text.trim() && !suggestions.length"
      class="combo-list combo-empty"
    >
      Tidak ada saran yang cocok
    </div>
  </div>
</template>

<style scoped>
.combo {
  position: relative;
  min-width: 0;
}

.combo input {
  width: 100%;
  height: 38px;
  min-width: 0;
  padding: 0 12px;
  border: 1px solid #bfdbfe;
  border-radius: 12px;
  background: #ffffff;
  font-weight: 800;
  color: #0f172a;
  box-sizing: border-box;
}

.combo input:focus {
  outline: 2px solid #2563eb;
  outline-offset: -1px;
}

.combo-list {
  position: absolute;
  z-index: 30;
  top: calc(100% + 4px);
  left: 0;
  right: 0;
  min-width: 180px;
  max-height: 260px;
  margin: 0;
  padding: 4px;
  list-style: none;
  overflow-y: auto;
  border: 1px solid #bfdbfe;
  border-radius: 12px;
  background: #ffffff;
  box-shadow: 0 14px 30px rgba(15, 23, 42, 0.16);
}

.combo-list li {
  padding: 7px 10px;
  border-radius: 8px;
  font-size: 13px;
  font-weight: 800;
  color: #0f172a;
  cursor: pointer;
}

.combo-list li.active {
  background: #eff6ff;
}

.combo-list mark {
  background: #fde68a;
  color: inherit;
  border-radius: 3px;
  padding: 0 1px;
}

.combo-empty {
  padding: 10px 12px;
  font-size: 12px;
  font-weight: 800;
  color: #64748b;
}
</style>
