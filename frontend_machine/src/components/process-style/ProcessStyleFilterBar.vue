<script setup>
import { computed } from "vue";
import ProcessStyleComboInput from "./ProcessStyleComboInput.vue";

const props = defineProps({
  filters: { type: Object, required: true },
  options: {
    type: Object,
    default: () => ({ wos: [], styles: [], buyers: [], mesins: [] }),
  },
  hasActiveFilters: { type: Boolean, default: false },
});

const emit = defineEmits(["change", "remove", "reset"]);

const STATUS_LABEL = {
  empty: "Belum diisi",
  filled: "Sudah diisi",
};

const chips = computed(() => {
  const list = [];
  const f = props.filters;
  if (f.wo) list.push({ key: "wo", label: `WO: ${f.wo}` });
  if (f.style) list.push({ key: "style", label: `Style: ${f.style}` });
  if (f.buyer) list.push({ key: "buyer", label: `Buyer: ${f.buyer}` });
  if (f.mesin) list.push({ key: "mesin", label: `Mesin: ${f.mesin}` });
  if (f.proses) list.push({ key: "proses", label: `Proses: ${f.proses}` });
  if (f.status && f.status !== "all") {
    list.push({ key: "status", label: STATUS_LABEL[f.status] || f.status });
  }
  return list;
});

function update(key, event) {
  emit("change", key, event.target.value);
}
</script>

<template>
  <section class="filter-bar">
    <div class="filter-grid">
      <div class="filter-field">
        <span>WO</span>
        <ProcessStyleComboInput
          :model-value="filters.wo"
          :options="options.wos"
          placeholder="Ketik no WO..."
          @update:model-value="emit('change', 'wo', $event)"
        />
      </div>

      <div class="filter-field">
        <span>Style</span>
        <ProcessStyleComboInput
          :model-value="filters.style"
          :options="options.styles"
          placeholder="Ketik style..."
          live-apply
          @update:model-value="emit('change', 'style', $event)"
        />
      </div>

      <label class="filter-field">
        <span>Buyer</span>
        <select :value="filters.buyer" @change="update('buyer', $event)">
          <option value="">Semua</option>
          <option v-for="b in options.buyers" :key="b" :value="b">{{ b }}</option>
        </select>
      </label>

      <label class="filter-field">
        <span>Mesin</span>
        <select :value="filters.mesin" @change="update('mesin', $event)">
          <option value="">Semua</option>
          <option v-for="m in options.mesins" :key="m" :value="m">{{ m }}</option>
        </select>
      </label>

      <label class="filter-field filter-proses">
        <span>Nama Proses</span>
        <input
          :value="filters.proses"
          type="text"
          placeholder="Contoh: seamsealing"
          @input="update('proses', $event)"
        />
      </label>

      <label class="filter-field">
        <span>Status isi</span>
        <select :value="filters.status" @change="update('status', $event)">
          <option value="all">Semua</option>
          <option value="empty">Belum diisi</option>
          <option value="filled">Sudah diisi</option>
        </select>
      </label>

      <div class="filter-actions">
        <button
          type="button"
          class="btn-soft small"
          :disabled="!hasActiveFilters"
          @click="emit('reset')"
        >
          Reset filter
        </button>
      </div>
    </div>

    <div v-if="chips.length" class="filter-chips">
      <button
        v-for="chip in chips"
        :key="chip.key"
        type="button"
        class="chip"
        :title="`Hapus filter ${chip.label}`"
        @click="emit('remove', chip.key)"
      >
        {{ chip.label }} <span aria-hidden="true">✕</span>
      </button>
    </div>
  </section>
</template>

<style scoped>
.filter-bar {
  display: grid;
  gap: 10px;
  padding: 12px 16px;
  border-radius: 24px;
  background: #ffffff;
  border: 1px solid #dbeafe;
  box-shadow: 0 16px 34px rgba(15, 23, 42, 0.06);
}

.filter-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(150px, 1fr));
  gap: 10px;
  align-items: end;
}

.filter-field {
  display: grid;
  gap: 4px;
  min-width: 0;
}

.filter-field.filter-proses {
  grid-column: span 2;
}

.filter-field span {
  font-size: 11px;
  font-weight: 900;
  color: #475569;
  text-transform: uppercase;
}

.filter-field input,
.filter-field select {
  height: 38px;
  min-width: 0;
  padding: 0 12px;
  border: 1px solid #bfdbfe;
  border-radius: 12px;
  background: #ffffff;
  font-weight: 800;
  color: #0f172a;
}

.filter-field input:focus,
.filter-field select:focus {
  outline: 2px solid #2563eb;
  outline-offset: -1px;
}

.filter-actions {
  display: flex;
  align-items: end;
}

.filter-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.chip {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 4px 10px;
  border-radius: 999px;
  border: 1px solid #bfdbfe;
  background: #eff6ff;
  color: #1e40af;
  font-size: 12px;
  font-weight: 900;
  cursor: pointer;
}

.chip:hover {
  background: #dbeafe;
}
</style>
