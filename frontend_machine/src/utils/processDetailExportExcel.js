import * as XLSX from "xlsx";
import { formatDurationHHMMSS } from "./format";

function safeFileName(value) {
  return String(value || "")
    .trim()
    .replace(/[\\/:*?"<>|]/g, "-")
    .replace(/\s+/g, "_")
    .slice(0, 80);
}

function stitchText(event) {
  const endStitch = Number(event?.endStitch || 0);
  const fileStitches = Number(event?.fileStitches || 0);
  return `${endStitch}/${fileStitches}`;
}

function sumDurationSec(events, key) {
  return (Array.isArray(events) ? events : []).reduce((sum, event) => {
    if (event?.[key] == null) return sum;
    return sum + Math.max(0, Number(event[key]) || 0);
  }, 0);
}

function eventStandar(event) {
  const n = Number(event?.standar);
  if (!Number.isFinite(n) || n <= 0) return null;
  return n;
}

function eventOutput(event) {
  const n = Number(event?.output);
  if (Number.isFinite(n)) return n;
  return Number(event?.procCounts || 0);
}

function eventEffectiveSec(event) {
  const n = Number(event?.effectiveSec ?? event?.procSec ?? 0);
  return Number.isFinite(n) ? Math.max(0, n) : 0;
}

function eventRumus1(event) {
  if (event?.damaged) return null;
  if (event?.rumus1 != null && Number.isFinite(Number(event.rumus1))) {
    return Number(event.rumus1);
  }
  const std = eventStandar(event);
  if (std == null) return null;
  return eventEffectiveSec(event) / std;
}

/** Ringkasan Utilisasi dari baris Detail Output, sama dengan rumus dashboard. */
export function summarizeProcessUtilisasi(events = []) {
  const list = Array.isArray(events) ? events : [];
  const standarSet = new Set();
  let totalProcSec = 0;
  let earnedSec = 0;
  let stdProcSec = 0;
  let stdOutput = 0;
  let stdCycles = 0;
  let missingStandar = 0;

  for (const event of list) {
    totalProcSec += eventEffectiveSec(event);
    const std = eventStandar(event);
    if (std == null) {
      if (!event?.damaged) missingStandar += 1;
      continue;
    }
    standarSet.add(Number(std.toFixed(4)));
    if (event?.damaged) continue;
    stdCycles += 1;
    const output = eventOutput(event);
    earnedSec += std * output;
    stdProcSec += eventEffectiveSec(event);
    stdOutput += output;
  }

  const hasStandar = stdCycles > 0 && stdProcSec > 0;
  const rawPct = hasStandar ? (earnedSec / stdProcSec) * 100 : 0;
  const utilisasiPct = hasStandar ? Math.min(Math.max(rawPct, 0), 100) : 0;

  return {
    totalProcSec,
    earnedSec: Number(earnedSec.toFixed(4)),
    stdProcSec,
    rumus1: Number(earnedSec.toFixed(4)),
    stdOutput: Number(stdOutput.toFixed(4)),
    stdCycles,
    missingStandar,
    standarValues: [...standarSet].sort((a, b) => a - b),
    hasStandar,
    rawPct: Number(rawPct.toFixed(2)),
    utilisasiPct: Number(utilisasiPct.toFixed(2)),
  };
}

/** Baris rincian Rumus 1, urutannya sama dengan tabel Detail Output. */
export function buildRumus1DetailRows(events = []) {
  const list = Array.isArray(events) ? events : [];

  return list.map((event, index) => {
    const standar = eventStandar(event);
    const effectiveSec = eventEffectiveSec(event);
    let included = true;
    let note = "Ikut dihitung";

    if (event?.damaged) {
      included = false;
      note = "Siklus rusak, tidak ikut dihitung";
    } else if (standar == null) {
      included = false;
      note = "Tanpa Standar, tidak ikut dihitung";
    }

    return {
      no: index + 1,
      startTime: String(event?.startTime || "").trim() || "-",
      fileName: String(event?.fileName || "").trim() || "-",
      effectiveSec,
      standar,
      output: eventOutput(event),
      earnedSec: included ? standar * eventOutput(event) : null,
      rumus1: included ? eventRumus1(event) : null,
      included,
      note,
    };
  });
}

export function buildProcessDetailExportRows(
  events = [],
  { uuid = "", location = "" } = {}
) {
  const machineUuid = String(uuid || "").trim();
  const machineLocation = String(location || "").trim() || "-";
  const list = Array.isArray(events) ? events : [];

  const rows = list.map((event, index) => {
    const standar = eventStandar(event);

    return {
      No: index + 1,
      UUID: machineUuid || "-",
      "Nama Operator": String(event?.operatorName || "").trim() || "-",
      Location: machineLocation,
      Program: String(event?.fileName || "").trim() || "-",
      Start: String(event?.startTime || "").trim() || "-",
      End: String(event?.endTime || "").trim() || "-",
      "Jeda Waktu Antar Output":
        event?.gapSec == null ? "-" : String(event?.gapTime || "00:00:00"),
      "Detail Losstime":
        event?.lossTimeSec == null
          ? "-"
          : String(event?.detailLossTime || "-").trim() || "-",
      "Waktu Losstime":
        event?.lossTimeSec == null
          ? "-"
          : String(event?.lossTime || "00:00:00"),
      "Losstime (detik)":
        event?.lossTimeSec == null ? "" : Number(event.lossTimeSec),
      "Proc Time": String(event?.procTime || "00:00"),
      "Proc (detik)": Number(event?.procSec || 0),
      "Standar (detik)": standar == null ? "-" : Number(standar.toFixed(4)),
      "Proc Efektif (detik)": eventEffectiveSec(event),
      Output: eventOutput(event),
      "Output per Cycle": Number(event?.outputPerCycle || 1),
      Stitch: stitchText(event),
      "Node Distance": Number(event?.nodeDistance || 0),
      SPM: Number(event?.spm || 0),
      Status: String(event?.status || "ABNORMAL"),
      Reason: String(event?.abnormalReason || "").trim() || "-",
    };
  });

  const totalGapSec = sumDurationSec(list, "gapSec");
  const totalLossSec = sumDurationSec(list, "lossTimeSec");
  const totalOutput = rows.reduce((sum, row) => sum + (Number(row.Output) || 0), 0);
  const summary = summarizeProcessUtilisasi(list);

  rows.push({
    No: "",
    UUID: "",
    "Nama Operator": "",
    Location: "",
    Program: "TOTAL",
    Start: "",
    End: "",
    "Jeda Waktu Antar Output": formatDurationHHMMSS(totalGapSec),
    "Detail Losstime": "",
    "Waktu Losstime": formatDurationHHMMSS(totalLossSec),
    "Losstime (detik)": totalLossSec,
    "Proc Time": formatDurationHHMMSS(summary.totalProcSec),
    "Proc (detik)": "",
    "Standar (detik)": "",
    "Proc Efektif (detik)": summary.totalProcSec,
    Output: totalOutput,
    "Output per Cycle": "",
    Stitch: "",
    "Node Distance": "",
    SPM: "",
    Status: "",
    Reason: "",
  });

  return rows;
}

function summaryRows(events = []) {
  const summary = summarizeProcessUtilisasi(events);
  const standar =
    summary.standarValues.length === 0
      ? "-"
      : summary.standarValues.map((n) => Number(n.toFixed(4))).join(" / ");

  return [
    { Keterangan: "Total Process Time", Nilai: formatDurationHHMMSS(summary.totalProcSec) },
    { Keterangan: "Total Process Time (detik)", Nilai: summary.totalProcSec },
    { Keterangan: "Standart Time Sewing (detik)", Nilai: standar },
    { Keterangan: "Output dihitung", Nilai: summary.hasStandar ? summary.stdOutput : "-" },
    { Keterangan: "Waktu Siklus × Output (detik)", Nilai: summary.hasStandar ? Number(summary.earnedSec.toFixed(4)) : "-" },
    { Keterangan: "Total Process Time ikut hitung (detik)", Nilai: summary.hasStandar ? summary.stdProcSec : "-" },
    {
      Keterangan: "Utilisasi Mesin (%)",
      Nilai: summary.hasStandar ? summary.utilisasiPct : "-",
    },
    {
      Keterangan: "Hasil hitung sebelum batas 100% (%)",
      Nilai: summary.hasStandar ? summary.rawPct : "-",
    },
    {
      Keterangan: "Catatan",
      Nilai:
        "Utilisasi = (Standar Sewing × Output) ÷ Total Process Time × 100, maksimal 100%. Siklus rusak dan siklus tanpa Standar tidak ikut perhitungan.",
    },
  ];
}

export function exportProcessDetailExcel({
  events = [],
  machineName = "",
  uuid = "",
  location = "",
  date = "",
} = {}) {
  const rows = buildProcessDetailExportRows(events, { uuid, location });

  if (!rows.length) {
    throw new Error("Tidak ada data proses untuk diexport.");
  }

  const workbook = XLSX.utils.book_new();
  const sheet = XLSX.utils.json_to_sheet(rows);

  sheet["!cols"] = [
    { wch: 6 },
    { wch: 22 },
    { wch: 22 },
    { wch: 18 },
    { wch: 28 },
    { wch: 20 },
    { wch: 20 },
    { wch: 22 },
    { wch: 36 },
    { wch: 14 },
    { wch: 14 },
    { wch: 12 },
    { wch: 12 },
    { wch: 14 },
    { wch: 16 },
    { wch: 10 },
    { wch: 16 },
    { wch: 12 },
    { wch: 14 },
    { wch: 10 },
    { wch: 12 },
    { wch: 70 },
  ];

  XLSX.utils.book_append_sheet(workbook, sheet, "Detail Output");

  const utilSheet = XLSX.utils.json_to_sheet(summaryRows(events));
  utilSheet["!cols"] = [{ wch: 38 }, { wch: 78 }];
  XLSX.utils.book_append_sheet(workbook, utilSheet, "Utilisasi");

  const namePart = safeFileName(machineName || uuid || "mesin");
  const datePart = safeFileName(date || "tanggal");
  const fileName = `detail-output-${namePart}-${datePart}.xlsx`;

  XLSX.writeFile(workbook, fileName);

  return {
    fileName,
    rowCount: Math.max(0, rows.length - 1),
  };
}
