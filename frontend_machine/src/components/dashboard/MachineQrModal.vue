<script setup>
import { computed, ref, watch } from "vue";
import QRCode from "qrcode";

const props = defineProps({
  show: {
    type: Boolean,
    default: false,
  },
  machines: {
    type: Array,
    default: () => [],
  },
});

const emit = defineEmits(["close"]);

const keyword = ref("");
const baseUrl = ref(window.location.origin);
const qrItems = ref([]);
const generating = ref(false);
const errorMessage = ref("");

const validMachines = computed(() => {
  return props.machines.filter((m) => {
    const uuid = String(m?.uuid || "").trim();
    return uuid && uuid !== "-";
  });
});

const filteredQrItems = computed(() => {
  const key = keyword.value.toLowerCase().trim();

  if (!key) return qrItems.value;

  return qrItems.value.filter((item) => {
    return [
      item.machineName,
      item.originalMachineName,
      item.location,
      item.ip,
      item.uuid,
      item.pic,
      item.spv,
    ]
      .join(" ")
      .toLowerCase()
      .includes(key);
  });
});

function closeModal() {
  emit("close");
}

function cleanBaseUrl(value) {
  return String(value || "")
    .trim()
    .replace(/\/+$/, "");
}

function buildQrUrl(machine) {
  const uuid = String(machine?.uuid || "").trim();
  const url = cleanBaseUrl(baseUrl.value || window.location.origin);

  return `${url}/?page=operator-pic-spv&uuid=${encodeURIComponent(uuid)}`;
}

function normalizeMachine(machine) {
  return {
    uuid: String(machine?.uuid || "").trim(),
    machineId: String(machine?.machineId || machine?.machine_id || "").trim(),
    machineName: String(machine?.machineName || machine?.nickName || "-"),
    originalMachineName: String(machine?.originalMachineName || ""),
    location: String(machine?.location || "-"),
    ip: String(machine?.ip || "-"),
    pic: String(machine?.pic || ""),
    spv: String(machine?.spv || ""),
  };
}

async function generateQrCodes() {
  if (!props.show) return;

  generating.value = true;
  errorMessage.value = "";

  try {
    const items = [];

    for (const machine of validMachines.value) {
      const normalized = normalizeMachine(machine);
      const qrUrl = buildQrUrl(normalized);

      const qrDataUrl = await QRCode.toDataURL(qrUrl, {
        errorCorrectionLevel: "M",
        margin: 1,
        width: 260,
        color: {
          dark: "#0f172a",
          light: "#ffffff",
        },
      });

      items.push({
        ...normalized,
        qrUrl,
        qrDataUrl,
      });
    }

    qrItems.value = items;
  } catch (err) {
    errorMessage.value = `Gagal membuat QR Code: ${err.message}`;
  } finally {
    generating.value = false;
  }
}

function escapeHtml(value) {
  return String(value ?? "")
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;")
    .replaceAll("'", "&#039;");
}

function printQrCodes() {
  const items = filteredQrItems.value;

  if (!items.length) {
    alert("Tidak ada QR Code untuk dicetak.");
    return;
  }

  const htmlCards = items
    .map((item) => {
      return `
        <div class="qr-card">
          <div class="qr-notice">
            <strong>WAJIB SCAN</strong>
          </div>

          <img src="${item.qrDataUrl}" alt="QR ${escapeHtml(item.uuid)}" />

          <div class="qr-meta">
            <div class="qr-uuid">
              <span>UUID</span>
              <strong>${escapeHtml(item.uuid)}</strong>
            </div>
            <div class="qr-machine-id">
              <span>Machine Id</span>
              <strong>${escapeHtml(item.machineId || "-")}</strong>
            </div>
          </div>
        </div>
      `;
    })
    .join("");

  const printWindow = window.open("", "_blank");

  if (!printWindow) {
    alert("Popup print diblokir browser. Izinkan popup terlebih dahulu.");
    return;
  }

  printWindow.document.write(`
    <!doctype html>
    <html>
      <head>
        <title>QR Code Mesin</title>
        <style>
          @page {
            size: A4 portrait;
            margin: 8mm;
          }

          * {
            box-sizing: border-box;
          }

          body {
            margin: 0;
            padding: 6px;
            font-family: Arial, sans-serif;
            color: #0f172a;
            background: #ffffff;
          }

          .qr-grid {
            display: grid;
            grid-template-columns: repeat(3, 1fr);
            grid-auto-rows: calc((297mm - 16mm - 12px) / 3);
            gap: 6px;
          }

          .qr-card {
            border: 1.5px solid #0f172a;
            border-radius: 6px;
            padding: 0 7px 8px;
            page-break-inside: avoid;
            break-inside: avoid;
            text-align: center;
            display: flex;
            flex-direction: column;
            justify-content: flex-start;
            align-items: stretch;
            overflow: hidden;
          }

          .qr-notice {
            display: flex;
            align-items: center;
            justify-content: center;
            flex: 0 0 auto;
            min-height: 34px;
            margin: 0;
            padding: 0;
            border-bottom: 1px solid #0f172a;
          }

          .qr-notice strong {
            display: block;
            font-size: 16px;
            line-height: 1;
            font-weight: 900;
            letter-spacing: 0.04em;
            text-transform: uppercase;
          }

          img {
            display: block;
            width: 82%;
            max-width: 168px;
            height: auto;
            aspect-ratio: 1 / 1;
            object-fit: contain;
            margin: auto;
            flex: 0 0 auto;
          }

          .qr-meta {
            display: grid;
            gap: 4px;
            margin: 0 auto;
            width: 100%;
            max-width: 100%;
            flex: 0 0 auto;
          }

          .qr-uuid,
          .qr-machine-id {
            border: 1px solid #cbd5e1;
            border-radius: 5px;
            background: #f8fafc;
            padding: 4px 5px;
          }

          .qr-uuid span,
          .qr-machine-id span {
            display: block;
            font-size: 8px;
            font-weight: 800;
            color: #64748b;
            letter-spacing: 0.05em;
            text-transform: uppercase;
            margin-bottom: 1px;
          }

          .qr-uuid strong,
          .qr-machine-id strong {
            display: block;
            font-size: 11px;
            line-height: 1.2;
            font-weight: 800;
            word-break: break-word;
          }

          @media print {
            body {
              padding: 0;
            }

            .qr-grid {
              grid-template-columns: repeat(3, 1fr);
              grid-auto-rows: calc((297mm - 16mm - 12px) / 3);
              gap: 6px;
            }

            .qr-card:nth-child(9n + 1) {
              page-break-before: always;
              break-before: page;
            }

            .qr-card:first-child {
              page-break-before: auto;
              break-before: auto;
            }
          }
        </style>
      </head>

      <body>
        <div class="qr-grid">
          ${htmlCards}
        </div>

        <script>
          window.onload = function () {
            window.print();
          };
        <\/script>
      </body>
    </html>
  `);

  printWindow.document.close();
}

watch(
  () => props.show,
  (value) => {
    if (value) {
      generateQrCodes();
    }
  },
  { immediate: true }
);

watch(
  () => [props.machines, baseUrl.value],
  () => {
    if (props.show) {
      generateQrCodes();
    }
  },
  { deep: true }
);
</script>

<template>
  <div v-if="show" class="modal-backdrop" @click.self="closeModal">
    <section class="modal">
      <div class="modal-head">
        <div>
          <p class="eyebrow">QR Code Mesin</p>
          <h3>Generate QR PIC & SPV</h3>
          <p>
            Label cetak: "WAJIB SCAN" + QR + UUID. Klik QR di layar untuk buka login operator.
          </p>
        </div>

        <button class="btn-secondary btn-small" type="button" @click="closeModal">
          Tutup
        </button>
      </div>

      <div class="toolbar">
        <label class="field base-field">
          <span>Base URL</span>
          <input
            v-model="baseUrl"
            type="text"
            placeholder="Contoh: http://10.5.0.8:5173"
            @change="generateQrCodes"
          />
        </label>

        <label class="field search-field">
          <span>Pencarian</span>
          <input
            v-model="keyword"
            type="text"
            placeholder="Cari mesin, location, IP, UUID..."
          />
        </label>

        <button class="btn-print" type="button" @click="printQrCodes">
          Print QR
        </button>
      </div>

      <div v-if="generating" class="alert">
        Membuat QR Code...
      </div>

      <div v-if="errorMessage" class="alert error">
        {{ errorMessage }}
      </div>

      <div class="summary">
        <span>Total mesin valid: {{ validMachines.length }}</span>
        <span>QR tampil: {{ filteredQrItems.length }}</span>
      </div>

      <div class="qr-scroll">
        <div v-if="!filteredQrItems.length && !generating" class="empty">
          Tidak ada data mesin untuk dibuat QR.
        </div>

        <div v-else class="qr-grid">
          <article
            v-for="item in filteredQrItems"
            :key="item.uuid"
            class="qr-card"
          >
            <div class="qr-notice">
              <strong>WAJIB SCAN</strong>
            </div>

            <a
              class="qr-link"
              :href="item.qrUrl"
              target="_blank"
              rel="noopener noreferrer"
              :title="`Buka login operator: ${item.uuid}`"
            >
              <img :src="item.qrDataUrl" :alt="`QR ${item.uuid}`" />
            </a>

            <div class="qr-meta">
              <div class="qr-uuid">
                <span>UUID</span>
                <strong>{{ item.uuid }}</strong>
              </div>
              <div class="qr-machine-id">
                <span>Machine Id</span>
                <strong>{{ item.machineId || "-" }}</strong>
              </div>
            </div>
          </article>
        </div>
      </div>
    </section>
  </div>
</template>

<style scoped>
.modal-backdrop {
  position: fixed;
  inset: 0;
  z-index: 9999;
  background: rgba(15, 23, 42, 0.55);
  display: grid;
  place-items: center;
  padding: 20px;
}

.modal {
  width: min(1180px, 100%);
  max-height: 92vh;
  background: #ffffff;
  border: 1px solid #dbeafe;
  border-radius: 26px;
  box-shadow: 0 28px 80px rgba(15, 23, 42, 0.3);
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.modal-head {
  padding: 20px 22px;
  display: flex;
  justify-content: space-between;
  gap: 16px;
  align-items: flex-start;
  border-bottom: 1px solid #dbeafe;
  background: linear-gradient(135deg, #ffffff, #eff6ff);
}

.eyebrow {
  margin: 0 0 6px;
  color: #2563eb;
  font-size: 11px;
  font-weight: 1000;
  text-transform: uppercase;
  letter-spacing: 0.12em;
}

.modal-head h3 {
  margin: 0;
  color: #0f172a;
  font-size: 22px;
  letter-spacing: -0.03em;
}

.modal-head p {
  margin: 6px 0 0;
  color: #64748b;
  font-size: 13px;
  font-weight: 700;
}

.toolbar {
  padding: 16px 22px;
  display: grid;
  grid-template-columns: minmax(260px, 1.2fr) minmax(220px, 1fr) 130px;
  gap: 12px;
  align-items: stretch;
  border-bottom: 1px solid #dbeafe;
}

.field {
  min-width: 0;
  display: grid;
  gap: 5px;
  padding: 9px 12px;
  border-radius: 14px;
  background: #ffffff;
  border: 1px solid #dbeafe;
  box-shadow: 0 6px 14px rgba(15, 23, 42, 0.035);
}

.field span {
  color: #64748b;
  font-size: 10px;
  font-weight: 1000;
  text-transform: uppercase;
  letter-spacing: 0.08em;
}

.field input {
  width: 100%;
  min-width: 0;
  height: 24px;
  border: 0;
  outline: none;
  background: transparent;
  color: #0f172a;
  font-size: 13px;
  font-weight: 800;
}

.btn-print,
.btn-secondary {
  border: 0;
  border-radius: 14px;
  cursor: pointer;
  font-weight: 1000;
}

.btn-print {
  background: linear-gradient(135deg, #2563eb, #1d4ed8);
  color: white;
  box-shadow: 0 12px 22px rgba(37, 99, 235, 0.22);
}

.btn-secondary {
  background: #ffffff;
  color: #0f172a;
  border: 1px solid #bfdbfe;
}

.btn-small {
  padding: 9px 12px;
  font-size: 12px;
}

.alert {
  margin: 14px 22px 0;
  padding: 12px 14px;
  border-radius: 14px;
  background: #eff6ff;
  border: 1px solid #bfdbfe;
  color: #1e40af;
  font-size: 13px;
  font-weight: 900;
}

.alert.error {
  background: #fff1f2;
  border-color: #fecaca;
  color: #b91c1c;
}

.summary {
  padding: 12px 22px 0;
  display: flex;
  gap: 10px;
  flex-wrap: wrap;
}

.summary span {
  padding: 7px 10px;
  border-radius: 999px;
  background: #eff6ff;
  border: 1px solid #bfdbfe;
  color: #1e40af;
  font-size: 12px;
  font-weight: 900;
}

.qr-scroll {
  padding: 16px 22px 22px;
  overflow: auto;
}

.qr-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(190px, 1fr));
  gap: 14px;
}

.qr-card {
  min-width: 0;
  border-radius: 14px;
  border: 2px solid #0f172a;
  background: #ffffff;
  padding: 0 12px 14px;
  text-align: center;
  box-shadow: 0 12px 22px rgba(15, 23, 42, 0.05);
  display: flex;
  flex-direction: column;
  justify-content: flex-start;
}

.qr-notice {
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 38px;
  margin: 0 0 10px;
  padding: 0;
  border-bottom: 1px solid #0f172a;
}

.qr-notice strong {
  display: block;
  color: #0f172a;
  font-size: 16px;
  line-height: 1;
  font-weight: 1000;
  letter-spacing: 0.04em;
  text-transform: uppercase;
}

.qr-link {
  display: block;
  width: fit-content;
  margin: auto;
  line-height: 0;
  border-radius: 8px;
  cursor: pointer;
  transition: box-shadow 0.15s ease, transform 0.15s ease;
}

.qr-link:hover {
  box-shadow: 0 0 0 3px rgba(37, 99, 235, 0.28);
  transform: translateY(-1px);
}

.qr-link:focus-visible {
  outline: 2px solid #2563eb;
  outline-offset: 3px;
}

.qr-card img {
  display: block;
  width: 150px;
  height: 150px;
}

.qr-meta {
  display: grid;
  gap: 6px;
  margin: 10px auto 0;
  max-width: 180px;
}

.qr-uuid,
.qr-machine-id {
  background: #f8fafc;
  border: 1px solid #e2e8f0;
  border-radius: 10px;
  padding: 8px 10px;
}

.qr-uuid span,
.qr-machine-id span {
  display: block;
  color: #64748b;
  font-size: 9px;
  font-weight: 1000;
  text-transform: uppercase;
  letter-spacing: 0.06em;
  margin-bottom: 3px;
}

.qr-uuid strong,
.qr-machine-id strong {
  display: block;
  color: #0f172a;
  font-size: 12px;
  font-weight: 900;
  word-break: break-all;
}

.empty {
  padding: 28px;
  text-align: center;
  border-radius: 16px;
  background: #f8fafc;
  border: 1px dashed #cbd5e1;
  color: #64748b;
  font-weight: 900;
}

@media (max-width: 820px) {
  .modal-backdrop {
    padding: 12px;
  }

  .modal {
    max-height: 95vh;
    border-radius: 20px;
  }

  .modal-head {
    flex-direction: column;
  }

  .toolbar {
    grid-template-columns: 1fr;
  }

  .btn-print {
    min-height: 46px;
  }

  .qr-grid {
    grid-template-columns: repeat(auto-fill, minmax(160px, 1fr));
  }
}
</style>