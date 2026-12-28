import * as XLSX from "xlsx";
import { parseLocationParts } from "./gm3Shift.js";

export const MAX_RECAP_DATES = 7;

const norm = (value) =>
  String(value ?? "")
    .trim()
    .toUpperCase()
    .replace(/\s+/g, " ");

export function recapLineKey(line) {
  const raw = norm(line);
  let match = raw.match(/^L\s*([1-9]|1[0-5])$/);
  if (match) return `L${Number(match[1])}`;
  match = raw.match(/^LINE\s*([1-9]|1[0-5])(?=$|[\s\-–_])/);
  if (match) return `L${Number(match[1])}`;
  return raw;
}

function displayLine(line) {
  const key = recapLineKey(line);
  const match = key.match(/^L(\d+)$/);
  return match ? match[1] : String(line || "");
}

export function extractRecapRows(data) {
  if (Array.isArray(data)) return data;
  const rows = data?.rows || data?.Rows || data?.data || data?.items;
  return Array.isArray(rows) ? rows : [];
}

export function recapDayMap(data) {
  const map = new Map();
  extractRecapRows(data).forEach((row) => {
    const uuid = norm(row?.uuid || row?.UUID);
    if (uuid) map.set(uuid, row);
  });
  return map;
}

const MONTHS = [
  "January", "February", "March", "April", "May", "June",
  "July", "August", "September", "October", "November", "December",
];

export function formatRecapDate(date) {
  const [y, m, d] = String(date || "").split("-").map(Number);
  if (!y || !m || !d) return String(date || "");
  return `${d} ${MONTHS[m - 1]} ${y}`;
}

export function recapCategory(row) {
  if (!row || row.utilisasiAvailable === false) return "under50";
  const pct = Number(row.productivityPct ?? row.ProductivityPct ?? 0);
  if (!Number.isFinite(pct)) return "under50";
  if (pct >= 80) return "good";
  if (pct >= 50) return "under80";
  return "under50";
}

function emptyDay() {
  return { good: 0, under80: 0, under50: 0 };
}

function findSpv(assignments, factory, key) {
  const hit = (assignments || []).find((a) => {
    const parts = parseLocationParts(a?.location);
    return (
      parts.factory === factory &&
      recapLineKey(parts.lineName) === key &&
      String(a?.spvNik || a?.spvName || "").trim()
    );
  });
  return hit ? String(hit.spvName || hit.spvNik || "").trim() : "";
}

export function buildSpvRecap({
  factory,
  includeGm3 = false,
  settings = [],
  assignments = [],
  lineLayout = {},
  dates = [],
  days = {},
}) {
  const factoryKey = norm(factory);
  const dayMaps = Object.fromEntries(
    dates.map((date) => [date, days[date] ? recapDayMap(days[date]) : null])
  );

  // Lokasi terbaru dari Location Template dipakai untuk semua tanggal.
  const inventory = new Map();
  settings.forEach((s) => {
    const uuid = norm(s?.uuid || s?.UUID);
    if (!uuid || uuid.startsWith("__LOCATION_LINE_LAYOUT_")) return;
    inventory.set(uuid, {
      uuid,
      location: String(s.location || s.Location || "").trim(),
      spv: String(s.spv || "").trim(),
    });
  });
  Object.values(dayMaps).forEach((map) => {
    if (!map) return;
    map.forEach((row, uuid) => {
      const current = inventory.get(uuid);
      if (!current) {
        inventory.set(uuid, {
          uuid,
          location: String(row.location || "").trim(),
          spv: "",
        });
      } else if (!current.location || current.location === "-") {
        current.location = String(row.location || "").trim();
      }
    });
  });

  const createRow = (key, line, spv) => ({
    key,
    line,
    spv,
    template: 0,
    days: Object.fromEntries(dates.map((d) => [d, emptyDay()])),
  });

  const groups = new Map();
  const layout = lineLayout?.[factoryKey] || [];
  layout.forEach((line) => {
    const key = recapLineKey(line);
    if (!key || groups.has(key)) return;
    groups.set(key, createRow(key, displayLine(line), findSpv(assignments, factoryKey, key)));
  });

  const gm3 =
    includeGm3 && factoryKey === "GM1"
      ? createRow("__GM3__", "", "GM3")
      : null;

  inventory.forEach((machine) => {
    const parts = parseLocationParts(machine.location);
    let group = null;
    if (parts.factory === factoryKey) {
      const key = recapLineKey(parts.lineName);
      if (!groups.has(key)) {
        groups.set(
          key,
          createRow(
            key,
            displayLine(parts.lineName) || "-",
            findSpv(assignments, factoryKey, key)
          )
        );
      }
      group = groups.get(key);
    } else if (gm3 && parts.factory === "GM3") {
      group = gm3;
    }
    if (!group) return;

    group.template += 1;
    if (!group.spv && machine.spv) group.spv = machine.spv;

    dates.forEach((date) => {
      const category = recapCategory(dayMaps[date]?.get(machine.uuid));
      group.days[date][category] += 1;
    });
  });

  const rows = [...groups.values()]
    .filter((g) => g.template > 0)
    .sort((a, b) =>
      String(a.line).localeCompare(String(b.line), "id", {
        numeric: true,
        sensitivity: "base",
      })
    );
  if (gm3) rows.push(gm3);
  rows.forEach((r) => {
    if (!r.spv) r.spv = "-";
  });

  const total = createRow("__TOTAL__", "", "Total");
  rows.forEach((r) => {
    total.template += r.template;
    dates.forEach((d) => {
      total.days[d].good += r.days[d].good;
      total.days[d].under80 += r.days[d].under80;
      total.days[d].under50 += r.days[d].under50;
    });
  });

  return { rows, total };
}

function rowValues(row, dates) {
  const line =
    row.line !== "" && /^\d+$/.test(String(row.line))
      ? Number(row.line)
      : row.line;
  return [
    line,
    row.key === "__TOTAL__" ? "" : row.spv,
    row.template,
    ...dates.flatMap((d) => [
      row.days[d].good,
      row.days[d].under80,
      row.days[d].under50,
    ]),
  ];
}

// xlsx versi community tidak menulis warna, jadi style ditambahkan langsung ke arsip xlsx.
function addWorkbookStyles(bytes, { dateCount, rowCount }) {
  const zip = XLSX.CFB.read(new Uint8Array(bytes), { type: "array" });
  const decoder = new TextDecoder();
  const encoder = new TextEncoder();

  const styleEntry = XLSX.CFB.find(zip, "/xl/styles.xml");
  const sheetEntry = XLSX.CFB.find(zip, "/xl/worksheets/sheet1.xml");
  if (!styleEntry || !sheetEntry) throw new Error("Gagal membuat format Excel.");

  const fill = (color) =>
    `<fill><patternFill patternType="solid"><fgColor rgb="FF${color}"/><bgColor indexed="64"/></patternFill></fill>`;
  const xf = (fontId, fillId, horizontal = "center") =>
    `<xf numFmtId="0" fontId="${fontId}" fillId="${fillId}" borderId="1" xfId="0" applyFont="1" applyFill="1" applyBorder="1" applyAlignment="1"><alignment horizontal="${horizontal}" vertical="center" wrapText="1"/></xf>`;

  const styles =
    `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
    `<styleSheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">` +
    `<fonts count="2">` +
    `<font><sz val="12"/><color rgb="FF000000"/><name val="Calibri"/></font>` +
    `<font><b/><sz val="12"/><color rgb="FF000000"/><name val="Calibri"/></font>` +
    `</fonts>` +
    `<fills count="5"><fill><patternFill patternType="none"/></fill><fill><patternFill patternType="gray125"/></fill>` +
    fill("F8CBAD") + fill("00FF00") + fill("FFFF00") +
    `</fills>` +
    `<borders count="2"><border><left/><right/><top/><bottom/><diagonal/></border>` +
    `<border><left style="thin"><color rgb="FF000000"/></left><right style="thin"><color rgb="FF000000"/></right><top style="thin"><color rgb="FF000000"/></top><bottom style="thin"><color rgb="FF000000"/></bottom><diagonal/></border>` +
    `</borders>` +
    `<cellStyleXfs count="1"><xf numFmtId="0" fontId="0" fillId="0" borderId="0"/></cellStyleXfs>` +
    `<cellXfs count="6">` +
    `<xf numFmtId="0" fontId="0" fillId="0" borderId="0"/>` +
    xf(1, 2) + // 1 header utama
    xf(1, 3) + // 2 header tanggal
    xf(0, 0) + // 3 data
    xf(0, 0, "left") + // 4 nama SPV
    xf(1, 4) + // 5 total
    `</cellXfs>` +
    `<cellStyles count="1"><cellStyle name="Normal" xfId="0" builtinId="0"/></cellStyles>` +
    `</styleSheet>`;

  const lastRow = 3 + rowCount;
  const lastCol = 3 + dateCount * 3;
  let sheet = decoder.decode(new Uint8Array(sheetEntry.content));
  sheet = sheet.replace(/<c r="([A-Z]+)(\d+)"/g, (full, col, rowText) => {
    const r = Number(rowText);
    const c = XLSX.utils.decode_col(col);
    if (r < 1 || r > lastRow || c >= lastCol) return full;
    let s = 3;
    if (r <= 2) s = c >= 3 ? 2 : 1;
    else if (r === lastRow) s = 5;
    else if (c === 1) s = 4;
    return `${full} s="${s}"`;
  });

  const replace = (entry, text) => {
    const content = encoder.encode(text);
    entry.content = content;
    entry.size = content.length;
  };
  replace(styleEntry, styles);
  replace(sheetEntry, sheet);

  return new Uint8Array(XLSX.CFB.write(zip, { fileType: "zip", type: "array" }));
}

export function createSpvRecapExcel({ rows, total, dates }) {
  const first = ["Line", "SPV", "Jumlah Template"];
  const second = ["", "", ""];
  const merges = [];

  for (let c = 0; c < 3; c++) {
    merges.push({ s: { r: 0, c }, e: { r: 1, c } });
  }
  dates.forEach((date, i) => {
    const c = 3 + i * 3;
    first.push(formatRecapDate(date), "", "");
    second.push("Good", "Under 80%", "Under 50%");
    merges.push({ s: { r: 0, c }, e: { r: 0, c: c + 2 } });
  });

  const data = [
    first,
    second,
    ...rows.map((r) => rowValues(r, dates)),
    rowValues(total, dates),
  ];
  const sheet = XLSX.utils.aoa_to_sheet(data);
  sheet["!merges"] = merges;
  sheet["!cols"] = [
    { wch: 9 },
    { wch: 24 },
    { wch: 18 },
    ...dates.flatMap(() => [{ wch: 13 }, { wch: 13 }, { wch: 13 }]),
  ];
  sheet["!rows"] = data.map(() => ({ hpt: 22 }));

  const workbook = XLSX.utils.book_new();
  XLSX.utils.book_append_sheet(workbook, sheet, "Rekap SPV");
  const bytes = XLSX.write(workbook, { bookType: "xlsx", type: "array" });
  return addWorkbookStyles(bytes, { dateCount: dates.length, rowCount: rows.length });
}

export function exportSpvRecapExcel({ factory, ...recap }) {
  const bytes = createSpvRecapExcel(recap);
  const blob = new Blob([bytes], {
    type: "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
  });
  const url = URL.createObjectURL(blob);
  const a = document.createElement("a");
  a.href = url;
  a.download = `rekap-spv-${String(factory || "").toLowerCase()}-${recap.dates.join("_")}.xlsx`;
  document.body.appendChild(a);
  a.click();
  a.remove();
  setTimeout(() => URL.revokeObjectURL(url), 1000);
}
