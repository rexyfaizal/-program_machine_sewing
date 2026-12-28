import * as XLSX from "xlsx";

function normalizeHeader(value) {
  return String(value || "")
    .trim()
    .toUpperCase()
    .replace(/[_-]+/g, " ")
    .replace(/\s+/g, " ");
}

function getCellValue(row, ...headerNames) {
  for (const headerName of headerNames) {
    const target = normalizeHeader(headerName);
    for (const key of Object.keys(row || {})) {
      if (normalizeHeader(key) === target) {
        return row[key];
      }
    }
  }
  return "";
}

// Nama proses hanya di-trim (tidak merapikan spasi di tengah) supaya sama
// dengan kunci di backend: LOWER(LTRIM(RTRIM(nama_proses))).
function cleanName(value) {
  return String(value ?? "")
    .replace(/\u00a0/g, " ")
    .trim();
}

// Return { empty, valid, value }.
function parseDecimal(raw) {
  if (raw === null || raw === undefined) return { empty: true };
  if (typeof raw === "number") {
    return Number.isFinite(raw) && raw >= 0
      ? { empty: false, valid: true, value: raw }
      : { empty: false, valid: false };
  }
  let text = String(raw).trim().replace(/\u00a0/g, "").replace(/\s+/g, "");
  if (!text) return { empty: true };

  if (text.includes(",") && text.includes(".")) {
    // 1.234,56 -> 1234.56
    text = text.replace(/\./g, "").replace(",", ".");
  } else if (text.includes(",")) {
    text = text.replace(",", ".");
  }

  if (!/^\d+(\.\d+)?$/.test(text)) return { empty: false, valid: false };
  const value = Number(text);
  return Number.isFinite(value)
    ? { empty: false, valid: true, value }
    : { empty: false, valid: false };
}

export function normalizeMasterIeStandarRows(excelRows) {
  const uniqueMap = new Map();
  const errorRows = [];

  let skippedEmpty = 0;
  let skippedDuplicate = 0;
  let skippedInvalid = 0;

  (Array.isArray(excelRows) ? excelRows : []).forEach((row, index) => {
    const excelRowNumber = index + 2;
    const namaProses = cleanName(
      getCellValue(row, "NAMA PROSES", "PROSES", "NAMA PROSES GCC")
    );
    const standarRaw = getCellValue(
      row,
      "STANDAR (DETIK)",
      "STANDAR DETIK",
      "STANDAR"
    );
    const targetanRaw = getCellValue(row, "TARGETAN", "TARGET");

    const standar = parseDecimal(standarRaw);
    const targetan = parseDecimal(targetanRaw);

    if (!namaProses) {
      if (standar.empty && targetan.empty) {
        skippedEmpty += 1;
      } else {
        skippedInvalid += 1;
        errorRows.push({ excelRowNumber, message: "NAMA PROSES kosong." });
      }
      return;
    }

    // Baris template yang belum diisi dilewati (nilai lama tetap).
    if (standar.empty && targetan.empty) {
      skippedEmpty += 1;
      return;
    }

    if (
      (!standar.empty && !standar.valid) ||
      (!targetan.empty && !targetan.valid)
    ) {
      skippedInvalid += 1;
      errorRows.push({
        excelRowNumber,
        namaProses,
        message: "STANDAR / TARGETAN harus angka (boleh desimal, tidak negatif).",
      });
      return;
    }

    const key = namaProses.toLowerCase();
    if (uniqueMap.has(key)) skippedDuplicate += 1;

    uniqueMap.set(key, {
      namaProses,
      standar: standar.empty ? null : standar.value,
      targetan: targetan.empty ? null : targetan.value,
      excelRowNumber,
    });
  });

  const rows = [...uniqueMap.values()];

  return {
    rows,
    errorRows,
    stats: {
      totalExcelRows: Array.isArray(excelRows) ? excelRows.length : 0,
      readyRows: rows.length,
      skippedEmpty,
      skippedDuplicate,
      skippedInvalid,
    },
  };
}

export async function parseMasterIeStandarFile(file) {
  const buffer = await file.arrayBuffer();
  const workbook = XLSX.read(buffer, { type: "array" });
  const sheetName = workbook.SheetNames[0];
  if (!sheetName) throw new Error("Sheet Excel kosong.");

  const sheet = workbook.Sheets[sheetName];
  const excelRows = XLSX.utils.sheet_to_json(sheet, { defval: "" });
  return normalizeMasterIeStandarRows(excelRows);
}

export function downloadMasterIeStandarTemplate(templateRows = [], { filtered = false } = {}) {
  const data = (Array.isArray(templateRows) ? templateRows : [])
    .map((item) => ({
      WO: String(item?.wo || "").trim(),
      STYLE: String(item?.style || "").trim(),
      "NAMA PROSES": String(item?.namaProses || "").trim(),
      "PROSES ID": String(item?.prosesId || "").trim(),
      "STANDAR (DETIK)":
        item?.standar === null || item?.standar === undefined ? "" : item.standar,
      TARGETAN:
        item?.targetan === null || item?.targetan === undefined ? "" : item.targetan,
    }))
    .filter((row) => row["NAMA PROSES"]);

  if (!data.length) {
    throw new Error(
      filtered
        ? "Tidak ada nama proses yang sesuai filter."
        : "Data Master IE kosong. Sinkron GCC dulu."
    );
  }

  const worksheet = XLSX.utils.json_to_sheet(data);
  worksheet["!cols"] = [
    { wch: 22 },
    { wch: 26 },
    { wch: 48 },
    { wch: 14 },
    { wch: 16 },
    { wch: 12 },
  ];
  const workbook = XLSX.utils.book_new();
  XLSX.utils.book_append_sheet(workbook, worksheet, "STANDAR_TARGETAN");
  XLSX.writeFile(
    workbook,
    filtered
      ? "template-master-ie-standar-targetan-filter.xlsx"
      : "template-master-ie-standar-targetan.xlsx"
  );

  return { rowCount: data.length };
}
