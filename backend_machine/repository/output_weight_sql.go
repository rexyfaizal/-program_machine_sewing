package repository

import (
	"context"
	"strings"
	"sync/atomic"
)

// outputWeightApplySQL = OUTER APPLY untuk 1 baris log mesin (kolom StartDT):
// pilih 1 sesi operator di mesin @machine_uuid, lalu ambil dari Master IE:
//   - sel.oc  = "Output per Cycle" (master_ie_standar.targetan)
//   - sel.std = "Standart Time Sewing" detik (master_ie_standar.standar)
// Keduanya diambil dari SESI YANG SAMA.
//
// Urutan pemilihan sesi:
//  1. sesi yang AKTIF pada jam siklus (login <= jam < logout / sampai sekarang),
//  2. kalau tidak ada: sesi yang MULAI SETELAH siklus pada tanggal yang sama (terdekat)
//     -> siklus sebelum operator login ikut proses yang dipilih setelahnya,
//  3. kalau tidak ada: sesi TERAKHIR sebelum siklus pada tanggal yang sama
//     -> siklus setelah logout / auto-logout ikut proses terakhir hari itu,
//  4. tanpa sesi sama sekali pada hari itu: sel.oc / sel.std = NULL.
//
// Pakai outputWeightExprSQL / outputStdExprSQL untuk membaca hasilnya.
const outputWeightApplySQL = `
OUTER APPLY (
    SELECT TOP (1)
        mis.targetan AS oc,
        mis.standar AS std
    FROM dbo.machine_operator_sessions sess
    LEFT JOIN dbo.master_ie_standar mis
        ON mis.nama_proses_key = LOWER(LTRIM(RTRIM(sess.process_name)))
    WHERE sess.uuid = @machine_uuid
      AND (
            (sess.login_time <= src0.StartDT
             AND COALESCE(sess.logout_time, SYSDATETIME()) > src0.StartDT)
         OR (sess.login_time >= CAST(CAST(src0.StartDT AS date) AS datetime2)
             AND sess.login_time < DATEADD(DAY, 1, CAST(CAST(src0.StartDT AS date) AS datetime2)))
      )
    ORDER BY
        CASE
            WHEN sess.login_time <= src0.StartDT
                 AND COALESCE(sess.logout_time, SYSDATETIME()) > src0.StartDT THEN 0
            WHEN sess.login_time > src0.StartDT THEN 1
            ELSE 2
        END,
        CASE WHEN sess.login_time > src0.StartDT THEN sess.login_time END ASC,
        sess.login_time DESC
) sel`

// Bobot output per siklus: O/C proses sesi terpilih; x1 kalau kosong / 0 / tanpa sesi.
const outputWeightExprSQL = `ISNULL(NULLIF(sel.oc, 0), 1)`

// Standart Time Sewing (detik) sesi terpilih; NULL kalau belum diisi / tanpa sesi.
const outputStdExprSQL = `NULLIF(sel.std, 0)`

// machineUUIDFromTable: nama tabel log mesin = LOWER('m' + UUID).
// Kolom uuid di sesi dibandingkan case-insensitive oleh collation DB.
func machineUUIDFromTable(tableName string) string {
	name := strings.TrimSpace(tableName)
	if len(name) > 1 && (name[0] == 'm' || name[0] == 'M') {
		return name[1:]
	}
	return name
}

var masterIeStandarReady atomic.Bool

// ensureMasterIeStandarOnce memastikan tabel master_ie_standar ada sebelum
// query output berbobot dipakai (cukup sekali per proses backend).
func (r *Repository) ensureMasterIeStandarOnce(ctx context.Context) error {
	if masterIeStandarReady.Load() {
		return nil
	}
	if err := r.EnsureMasterIeStandarSchema(ctx); err != nil {
		return err
	}
	masterIeStandarReady.Store(true)
	return nil
}
