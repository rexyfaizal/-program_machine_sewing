export function toNumber(value) {
  const n = Number(value);
  return Number.isFinite(n) ? n : 0;
}

export function downTimeSec(machine) {
  const powerOnDuration = toNumber(machine?.runtime);
  const runningTime = toNumber(machine?.procTime);

  return Math.max(0, powerOnDuration - runningTime);
}

export function statusClass(status) {
  const s = String(status || "BAD").toUpperCase();

  if (s === "GOOD") return "good";
  if (s === "NORMAL") return "normal";
  if (s === "NO_STD") return "unknown";

  return "bad";
}

export function formatHour(seconds) {
  const totalSeconds = Math.max(0, Math.floor(toNumber(seconds)));
  const hours = Math.floor(totalSeconds / 3600);
  const minutes = Math.floor((totalSeconds % 3600) / 60);

  return `${hours}h ${minutes}m`;
}

export function formatMinute(seconds) {
  const totalSeconds = Math.max(0, Math.floor(toNumber(seconds)));
  const minutes = Math.floor(totalSeconds / 60);

  return `${minutes}m`;
}

export function getDisplayMachineName(machine) {
  return machine?.displayMachineName || machine?.machineName || "-";
}

/**
 * Tampilkan Machine ID 2 baris jika ada model + nomor:
 * "JUKI PS-800 8045-0051" → ["JUKI PS-800", "8045-0051"]
 * "JUKI-0049" → ["JUKI-0049"]
 */
/**
 * Process Id tampilan: Style-ProsesID-01
 * nomor urut = urutan proses unik dalam style yang sama.
 */
export function formatCompositeProsesId(style, prosesId, seq = 1) {
  const styleText = String(style || "").trim();
  const prosesText = String(prosesId || "").trim();
  if (!styleText && !prosesText) return "-";

  const seqNum = Math.max(1, Math.floor(Number(seq) || 1));
  const seqText = String(seqNum).padStart(2, "0");
  return [styleText, prosesText, seqText].filter(Boolean).join("-");
}

export function resolveMachineStyleName(machine, operatorRow = null) {
  return (
    String(operatorRow?.styleName || "").trim() ||
    String(machine?.operatorStyleName || "").trim() ||
    String(machine?.styleName || "").trim()
  );
}

export function resolveMachineProsesId(machine, operatorRow = null) {
  return (
    String(operatorRow?.prosesId || "").trim() ||
    String(machine?.operatorProsesId || "").trim() ||
    ""
  );
}

export function resolveMachineWo(machine, operatorRow = null) {
  return (
    String(operatorRow?.woNo || operatorRow?.wo || "").trim() ||
    String(machine?.wo || machine?.operatorWoNo || machine?.workOrder || "").trim()
  );
}

/** style|prosesId → nomor urut (1-based) dalam style. */
export function buildProsesSeqByStyleMap(machines = []) {
  const prosesByStyle = new Map();

  for (const machine of Array.isArray(machines) ? machines : []) {
    const rows = getOperatorDisplayRows(machine);
    const pairs = rows.length
      ? rows.map((row) => ({
          style: resolveMachineStyleName(machine, row),
          prosesId: resolveMachineProsesId(machine, row),
        }))
      : [
          {
            style: resolveMachineStyleName(machine),
            prosesId: resolveMachineProsesId(machine),
          },
        ];

    for (const pair of pairs) {
      const style = String(pair.style || "").trim();
      const prosesId = String(pair.prosesId || "").trim();
      if (!style || !prosesId) continue;

      const styleKey = style.toLowerCase();
      if (!prosesByStyle.has(styleKey)) {
        prosesByStyle.set(styleKey, {
          style,
          prosesIds: new Set(),
        });
      }
      prosesByStyle.get(styleKey).prosesIds.add(prosesId);
    }
  }

  const seqMap = new Map();
  for (const group of prosesByStyle.values()) {
    const sorted = [...group.prosesIds].sort((a, b) =>
      a.localeCompare(b, "id", { sensitivity: "base", numeric: true })
    );
    sorted.forEach((prosesId, index) => {
      const key = `${group.style.toLowerCase()}|${prosesId.toLowerCase()}`;
      seqMap.set(key, index + 1);
    });
  }

  return seqMap;
}

export function getProsesSeqFor(style, prosesId, seqMap) {
  const styleText = String(style || "").trim();
  const prosesText = String(prosesId || "").trim();
  if (!styleText || !prosesText || !seqMap) return 1;
  const key = `${styleText.toLowerCase()}|${prosesText.toLowerCase()}`;
  return Number(seqMap.get(key) || 1);
}

export function formatMachineIdLines(machineId) {
  const text = String(machineId || "").trim();
  if (!text) return ["-"];

  const parts = text.split(/\s+/).filter(Boolean);
  if (parts.length < 2) return [text];

  const last = parts[parts.length - 1];
  // Nomor/serial biasanya diawali angka (contoh: 8045-0051).
  if (!/^\d/.test(last)) return [text];

  const model = parts.slice(0, -1).join(" ");
  if (!model) return [text];

  return [model, last];
}

export function isUsingProcessName(machine) {
  const display = String(machine?.displayMachineName || "").trim();
  const original = String(machine?.machineName || "").trim();

  return Boolean(display && original && display !== original);
}

export function getOperatorNote(machine) {
  return machine?.operatorNote || machine?.spv || "";
}

export function getOperatorNoteItems(machine) {
  if (Array.isArray(machine?.operatorNoteItems) && machine.operatorNoteItems.length) {
    return machine.operatorNoteItems;
  }

  const rows = getOperatorDisplayRows(machine);
  const fromRows = rows.flatMap((row) =>
    Array.isArray(row?.noteItems) ? row.noteItems : []
  );

  if (fromRows.length) return fromRows;

  // Fallback: note tersimpan di baris operator (bukan field machine.operatorNotes).
  const fromRowNotes = rows
    .map((row) => String(row?.note || "").trim())
    .filter((text) => text && text !== "-");
  if (fromRowNotes.length) {
    return fromRowNotes.map((text) => ({
      text,
      timeRange: "",
      reasonName: "",
      body: text,
      isActive: false,
    }));
  }

  const raw = String(getOperatorNote(machine) || "").trim();
  if (!raw || raw === "-") return [];

  return raw
    .split(/\s*\|\s*/)
    .map((text) => text.trim())
    .filter(Boolean)
    .map((text) => ({ text, timeRange: "", reasonName: "", body: text, isActive: false }));
}

/** Gabungan keterangan loss/note seperti yang tampil di tabel dashboard. */
export function collectMachineOperatorNotes(machine) {
  const items = getOperatorNoteItems(machine);
  if (items.length) {
    return items
      .map((note) => {
        const line =
          [
            [note.reasonName, note.body].filter(Boolean).join(" "),
            note.timeRange,
          ]
            .filter(Boolean)
            .join(" | ") || String(note.text || "").trim();
        return String(line || "").trim();
      })
      .filter(Boolean)
      .join(" | ");
  }

  return String(machine?.operatorNotes || machine?.operatorNote || "")
    .trim()
    .replace(/^-$/, "");
}

export function getOperatorName(machine) {
  return machine?.pic || "";
}

export function getOperatorSubText(machine) {
  return machine?.operatorSubText || "";
}

function splitOperatorLabel(raw) {
  const text = String(raw || "").trim();
  if (!text) return { nik: "", name: "" };
  const match = text.match(/^(\d{5,})\s*[-–]\s*(.+)$/);
  if (match) {
    return { nik: match[1], name: String(match[2] || "").trim() };
  }
  return { nik: "", name: text };
}

export function getOperatorDisplayRows(machine) {
  if (Array.isArray(machine?.operatorDisplayRows) && machine.operatorDisplayRows.length) {
    return machine.operatorDisplayRows.map((row) => {
      const fromLabel = splitOperatorLabel(row?.label);
      const nik = String(row?.nik || machine?.operatorNik || fromLabel.nik || "").trim();
      const name = String(
        row?.name || fromLabel.name || machine?.operatorName || ""
      ).trim();
      const displayName = name || nik || String(row?.label || "").trim();
      return {
        ...row,
        nik,
        name: displayName,
        label: displayName,
      };
    });
  }

  const nik = String(machine?.operatorNik || "").trim();
  const nameOnly = String(machine?.operatorName || "").trim();
  const fallback = splitOperatorLabel(getOperatorName(machine));
  const name = nameOnly || fallback.name;
  const resolvedNik = nik || fallback.nik;
  if (!name && !resolvedNik) return [];

  return [
    {
      nik: resolvedNik,
      name: name || resolvedNik,
      label: name || resolvedNik,
      subText: getOperatorSubText(machine),
      note: getOperatorNote(machine),
    },
  ];
}

/** Operator belum login, tapi mesin ON / ada power-on / ada process. */
export function isNoLoginRunning(machine) {
  const rows = getOperatorDisplayRows(machine);
  const hasLogin = rows.some((row) => {
    const label = String(row?.label || "").trim();
    if (!label) return false;
    return !/^not\s*logged\s*in$/i.test(label);
  });
  if (hasLogin) return false;

  const mac = String(
    machine?.macState ?? machine?.MacState ?? machine?.mac_state ?? ""
  ).trim();
  if (mac === "1" || mac === "2") return true;

  const runtime = toNumber(machine?.runtime ?? machine?.runtimeSec);
  const proc = toNumber(machine?.procTime ?? machine?.procSec);
  if (proc > 0) return true;
  // Power on ≥ 1 menit sebagai sinyal mesin sempat/masih nyala.
  if (runtime >= 60) return true;
  return false;
}

export function noLoginRunningLabel(machine) {
  const proc = toNumber(machine?.procTime ?? machine?.procSec);
  const mac = String(
    machine?.macState ?? machine?.MacState ?? machine?.mac_state ?? ""
  ).trim();
  if (proc > 0 || mac === "2") return "Tanpa login · mesin jalan";
  return "Tanpa login · mesin ON";
}