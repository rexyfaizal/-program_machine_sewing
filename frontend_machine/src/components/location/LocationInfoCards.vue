<script setup>
defineProps({
  selectedFactory: {
    type: String,
    default: "-",
  },
  lineCount: {
    type: Number,
    default: 0,
  },
  assignedCount: {
    type: Number,
    default: 0,
  },
  statusCounts: {
    type: Object,
    default: () => ({ working: 0, online: 0, offline: 0 }),
  },
});
</script>

<template>
  <section class="info-grid">
    <article class="info-card primary">
      <div class="card-kicker">Factory</div>
      <div class="card-value">{{ selectedFactory || "-" }}</div>
    </article>

    <article class="info-card">
      <div class="card-kicker">Jumlah Line</div>
      <div class="card-value">{{ lineCount }}</div>
    </article>

    <article class="info-card">
      <div class="card-kicker">Mesin Terpasang</div>
      <div class="card-value">{{ assignedCount }}</div>
      <div class="status-chips">
        <span class="chip working" title="Working: mesin sedang menjalankan proses">
          <i class="dot"></i>Working <b>{{ statusCounts?.working ?? 0 }}</b>
        </span>
        <span class="chip online" title="Online: mesin menyala, belum menjalankan proses">
          <i class="dot"></i>Online <b>{{ statusCounts?.online ?? 0 }}</b>
        </span>
        <span class="chip offline" title="Offline: mesin tidak terhubung">
          <i class="dot"></i>Offline <b>{{ statusCounts?.offline ?? 0 }}</b>
        </span>
      </div>
    </article>
  </section>
</template>

<style scoped>
.info-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 12px;
  margin-bottom: 16px;
}

.info-card {
  position: relative;
  overflow: hidden;
  min-height: 88px;
  padding: 14px 16px;
  border-radius: 18px;
  border: 1px solid #dbeafe;
  background:
    linear-gradient(135deg, rgba(255, 255, 255, 0.98), rgba(248, 250, 252, 0.98));
  box-shadow:
    0 10px 20px rgba(15, 23, 42, 0.045),
    inset 0 1px 0 rgba(255, 255, 255, 0.85);
  display: flex;
  flex-direction: column;
  justify-content: center;
}

.info-card::after {
  content: "";
  position: absolute;
  right: -22px;
  top: -22px;
  width: 84px;
  height: 84px;
  border-radius: 999px;
  background: rgba(37, 99, 235, 0.06);
}

.info-card.primary {
  background:
    linear-gradient(135deg, #eff6ff 0%, #dbeafe 100%);
  border-color: #93c5fd;
}

.card-kicker {
  position: relative;
  z-index: 1;
  color: #64748b;
  font-size: 11px;
  font-weight: 900;
  text-transform: uppercase;
  letter-spacing: 0.10em;
  margin-bottom: 8px;
}

.card-value {
  position: relative;
  z-index: 1;
  color: #0f172a;
  font-size: 30px;
  line-height: 1;
  font-weight: 950;
  letter-spacing: -0.04em;
}

.status-chips {
  position: relative;
  z-index: 1;
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin-top: 10px;
}

.chip {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 3px 9px;
  border-radius: 999px;
  border: 1px solid #e2e8f0;
  background: #f8fafc;
  color: #334155;
  font-size: 11px;
  font-weight: 800;
  line-height: 1.4;
}

.chip b {
  font-weight: 950;
  color: #0f172a;
}

.chip .dot {
  width: 8px;
  height: 8px;
  border-radius: 999px;
  background: #94a3b8;
}

.chip.working {
  background: #f0fdf4;
  border-color: #bbf7d0;
}

.chip.working .dot {
  background: #22c55e;
}

.chip.online {
  background: #eff6ff;
  border-color: #bfdbfe;
}

.chip.online .dot {
  background: #2563eb;
}

.chip.offline .dot {
  background: #94a3b8;
}

.primary .card-value {
  color: #1d4ed8;
}

@media (max-width: 980px) {
  .info-grid {
    grid-template-columns: 1fr;
  }

  .card-value {
    font-size: 28px;
  }
}
</style>