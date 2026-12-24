<script setup>
const props = defineProps({
  summary: {
    type: Object,
    required: true,
    default: () => ({
      totalMachine: 0,
      avgProductivity: 0,
      good: 0,
      normal: 0,
      bad: 0,
      totalOutput: 0,
    }),
  },
});

const cards = [
  {
    key: "totalMachine",
    title: "Total Mesin",
    caption: "Mesin dari machineinfo",
    suffix: "",
  },
  {
    key: "avgProductivity",
    title: "Avg Produktivitas",
    caption: "Rata-rata seluruh mesin",
    suffix: "%",
  },
  {
    key: "good",
    title: "Good",
    caption: "≥ 90%",
    suffix: "",
  },
  {
    key: "normal",
    title: "Normal",
    caption: "80% sampai < 90%",
    suffix: "",
  },
  {
    key: "bad",
    title: "Bad",
    caption: "< 80%",
    suffix: "",
  },
  {
    key: "totalOutput",
    title: "Total Output",
    caption: "ProcCounts × Output per Cycle",
    suffix: "",
  },
];

function formatValue(key, value, suffix = "") {
  if (key === "avgProductivity") {
    return `${Number(value || 0).toFixed(2)}${suffix}`;
  }

  return `${Number(value || 0)}${suffix}`;
}
</script>

<template>
  <section class="kpi-grid">
    <article
      v-for="card in cards"
      :key="card.key"
      class="kpi-card"
      :title="card.caption"
    >
      <h3>{{ card.title }}</h3>
      <strong>
        {{ formatValue(card.key, props.summary?.[card.key], card.suffix) }}
      </strong>
      <p>{{ card.caption }}</p>
    </article>
  </section>
</template>

<style scoped>
.kpi-grid {
  display: grid;
  grid-template-columns: repeat(6, minmax(0, 1fr));
  gap: 10px;
  margin-bottom: 10px;
}

.kpi-card {
  border-radius: 12px;
  padding: 9px 14px;
  min-height: 0;
  border: 1px solid #2f6df6;
  background: linear-gradient(135deg, #3b82f6 0%, #2563eb 60%, #1d4ed8 100%);
  box-shadow: 0 4px 10px rgba(37, 99, 235, 0.14);
}

.kpi-card h3 {
  margin: 0 0 3px;
  font-size: 10.5px;
  font-weight: 800;
  letter-spacing: 0.06em;
  text-transform: uppercase;
  color: rgba(255, 255, 255, 0.9);
}

.kpi-card strong {
  display: block;
  margin-bottom: 2px;
  font-size: 20px;
  line-height: 1.1;
  font-weight: 900;
  color: #ffffff;
}

.kpi-card p {
  margin: 0;
  font-size: 11px;
  font-weight: 600;
  color: rgba(255, 255, 255, 0.85);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

@media (max-width: 1280px) {
  .kpi-grid {
    grid-template-columns: repeat(3, minmax(0, 1fr));
  }
}

@media (max-width: 768px) {
  .kpi-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (max-width: 520px) {
  .kpi-grid {
    grid-template-columns: 1fr;
  }
}
</style>