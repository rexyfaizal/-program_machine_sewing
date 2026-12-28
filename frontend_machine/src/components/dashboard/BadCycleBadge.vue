<script setup>
import { computed, nextTick, onBeforeUnmount, ref } from "vue";

const props = defineProps({
  count: { type: Number, default: 0 },
  cutSec: { type: Number, default: 0 },
  cycles: { type: Array, default: () => [] },
});

const open = ref(false);
const btnRef = ref(null);
const popRef = ref(null);
const pos = ref({ top: 0, left: 0 });

function durText(sec) {
  const s = Math.max(0, Math.round(Number(sec) || 0));
  const h = Math.floor(s / 3600);
  const m = Math.floor((s % 3600) / 60);
  const r = s % 60;
  if (h > 0) return `${h}j ${String(m).padStart(2, "0")}m ${String(r).padStart(2, "0")}s`;
  if (m > 0) return `${m}m ${String(r).padStart(2, "0")}s`;
  return `${r}s`;
}

const label = computed(() => `${props.count} siklus rusak`);
const cutText = computed(() => durText(props.cutSec));

function place() {
  const btn = btnRef.value;
  if (!btn) return;
  const rect = btn.getBoundingClientRect();
  const width = Math.min(420, window.innerWidth - 16);
  let left = rect.left + rect.width / 2 - width / 2;
  left = Math.max(8, Math.min(left, window.innerWidth - width - 8));
  let top = rect.bottom + 6;
  const popHeight = popRef.value?.offsetHeight || 0;
  if (popHeight && top + popHeight > window.innerHeight - 8) {
    top = Math.max(8, rect.top - popHeight - 6);
  }
  pos.value = { top, left, width };
}

function onDocClick(event) {
  if (btnRef.value?.contains(event.target)) return;
  if (popRef.value?.contains(event.target)) return;
  close();
}

function onKey(event) {
  if (event.key === "Escape") close();
}

function close() {
  open.value = false;
  document.removeEventListener("click", onDocClick, true);
  document.removeEventListener("keydown", onKey);
  window.removeEventListener("resize", place);
  window.removeEventListener("scroll", close, true);
}

async function toggle() {
  if (open.value) {
    close();
    return;
  }
  open.value = true;
  place();
  await nextTick();
  place();
  document.addEventListener("click", onDocClick, true);
  document.addEventListener("keydown", onKey);
  window.addEventListener("resize", place);
  window.addEventListener("scroll", close, true);
}

onBeforeUnmount(close);
</script>

<template>
  <span v-if="count > 0" class="bad-cycle">
    <button
      ref="btnRef"
      type="button"
      class="bad-cycle__btn"
      :aria-expanded="open"
      :title="`Waktu dipotong ${cutText}. Klik untuk rincian.`"
      @click.stop="toggle"
    >
      ⚠ {{ label }}
    </button>

    <Teleport to="body">
      <div
        v-if="open"
        ref="popRef"
        class="bad-cycle__pop"
        role="dialog"
        aria-label="Rincian siklus rusak"
        :style="{ top: pos.top + 'px', left: pos.left + 'px', width: (pos.width || 420) + 'px' }"
      >
        <header>
          <strong>Siklus rusak ({{ count }})</strong>
          <button type="button" class="bad-cycle__close" aria-label="Tutup" @click="close">
            ×
          </button>
        </header>
        <p class="bad-cycle__sum">
          Mesin mati di tengah siklus, sehingga ProcTime tercatat lebih besar dari
          waktu mesin menyala. Total dipotong <b>{{ cutText }}</b>.
        </p>

        <div v-for="(c, idx) in cycles" :key="`${c.startTime}-${idx}`" class="bad-cycle__item">
          <div class="bad-cycle__title">
            <b>{{ c.fileName }}</b>
            <span>mulai {{ c.startTime }}</span>
          </div>
          <dl>
            <div><dt>ProcTime tercatat</dt><dd>{{ c.recordedText }}</dd></div>
            <div><dt>Mesin menyala</dt><dd>{{ c.effectiveText }}</dd></div>
            <div><dt>Mesin mati</dt><dd>{{ c.offText }}</dd></div>
          </dl>
          <ul v-if="c.offPeriods && c.offPeriods.length" class="bad-cycle__off">
            <li v-for="(p, pIdx) in c.offPeriods" :key="pIdx">
              Mati {{ p.start }} - {{ p.end }} ({{ p.text }})
            </li>
          </ul>
          <p v-if="c.stopInterval != null && c.stopInterval > 100000" class="bad-cycle__warn">
            StopInterval korup ({{ Math.round(c.stopInterval) }})
          </p>
          <p v-if="c.procTimeWithStop != null && c.procTimeWithStop < 0" class="bad-cycle__warn">
            ProcTimeWithStop negatif ({{ Math.round(c.procTimeWithStop) }})
          </p>
          <p class="bad-cycle__calc">Dihitung sebagai {{ c.effectiveText }}.</p>
        </div>

        <p v-if="!cycles.length" class="bad-cycle__sum">Rincian belum tersedia.</p>
      </div>
    </Teleport>
  </span>
</template>

<style scoped>
.bad-cycle {
  display: inline-block;
  margin-top: 4px;
}

.bad-cycle__btn {
  border: 1px solid #f59e0b;
  background: #fffbeb;
  color: #b45309;
  font-size: 11px;
  font-weight: 800;
  line-height: 1;
  padding: 3px 8px;
  border-radius: 999px;
  cursor: pointer;
  white-space: nowrap;
}

.bad-cycle__btn:hover {
  background: #fef3c7;
}

.bad-cycle__pop {
  position: fixed;
  z-index: 13000;
  max-height: min(70vh, 520px);
  overflow-y: auto;
  padding: 12px 14px;
  border-radius: 14px;
  background: #ffffff;
  border: 1px solid #fcd34d;
  box-shadow: 0 18px 40px rgba(15, 23, 42, 0.25);
  color: #0f172a;
  font-size: 12.5px;
  text-align: left;
}

.bad-cycle__pop header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 6px;
  font-size: 14px;
}

.bad-cycle__close {
  border: 0;
  background: transparent;
  font-size: 20px;
  line-height: 1;
  cursor: pointer;
  color: #64748b;
}

.bad-cycle__sum {
  margin: 0 0 8px;
  color: #475569;
  line-height: 1.45;
}

.bad-cycle__item {
  padding: 8px 10px;
  margin-top: 8px;
  border-radius: 10px;
  background: #fffbeb;
  border: 1px solid #fde68a;
}

.bad-cycle__title {
  display: flex;
  flex-wrap: wrap;
  gap: 4px 10px;
  justify-content: space-between;
  margin-bottom: 4px;
}

.bad-cycle__title span {
  color: #64748b;
  font-weight: 600;
}

.bad-cycle__item dl {
  margin: 0;
}

.bad-cycle__item dl div {
  display: flex;
  justify-content: space-between;
  gap: 10px;
}

.bad-cycle__item dt {
  color: #64748b;
}

.bad-cycle__item dd {
  margin: 0;
  font-weight: 800;
  font-variant-numeric: tabular-nums;
}

.bad-cycle__off {
  margin: 6px 0 0;
  padding-left: 16px;
  color: #92400e;
}

.bad-cycle__warn {
  margin: 4px 0 0;
  color: #b91c1c;
  font-weight: 700;
}

.bad-cycle__calc {
  margin: 6px 0 0;
  font-weight: 800;
  color: #166534;
}
</style>
