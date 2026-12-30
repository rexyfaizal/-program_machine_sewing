package repository

import (
	"os"
	"strings"

	"backend_machine/models"
	"backend_machine/utils"
)

const (
	utilisasiModeHybrid  = "hybrid"
	utilisasiModeStandar = "standar"
	utilisasiModeRuntime = "runtime"

	// Status khusus: mesin belum punya Standart Time Sewing (mode "standar").
	StatusNoStandar = "NO_STD"
)

// utilisasiMode membaca env UTILISASI_MODE:
//   - hybrid  (default): pakai rumus Standart Time Sewing kalau ada; kalau tidak, Process Time ÷ Runtime.
//   - standar: hanya rumus Standart Time Sewing; tanpa Standar -> "-" (tidak ikut rata-rata/status).
//   - runtime: rumus lama saja (Process Time ÷ Runtime).
func utilisasiMode() string {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("UTILISASI_MODE"))) {
	case utilisasiModeStandar:
		return utilisasiModeStandar
	case utilisasiModeRuntime:
		return utilisasiModeRuntime
	default:
		return utilisasiModeHybrid
	}
}

// utilisasiFromStandar menghitung Utilisasi berbasis Standart Time Sewing:
//
//	Waktu Siklus x Output = SUM(Standar x Output)
//	Utilisasi = (Waktu Siklus x Output) / Total Process Time x 100, maksimal 100.
//
// ok=false kalau tidak ada siklus ber-Standar / Total Process Time = 0.
func utilisasiFromStandar(ps models.ProductionStats) (earned, raw, pct float64, ok bool) {
	if ps.StdCycles <= 0 || ps.StdProcSec <= 0 {
		return 0, 0, 0, false
	}
	earned = ps.StdEarnedSec
	raw = earned / float64(ps.StdProcSec) * 100
	pct = raw
	if pct > 100 {
		pct = 100
	}
	if pct < 0 {
		pct = 0
	}
	return earned, raw, pct, true
}

// applyUtilisasiStandar menimpa Utilisasi (pct/raw/status) pada baris sesuai mode.
// Dipanggil SETELAH rumus lama (Process ÷ Runtime) terisi, sebagai fallback.
func applyUtilisasiStandar(row *models.ProductivityRow, ps models.ProductionStats) {
	row.UtilisasiSource = "runtime"
	row.UtilisasiAvailable = true
	row.StdProc = 0
	row.StdEarnedSec = 0
	row.StdProcSec = 0
	row.StdOutput = 0

	mode := utilisasiMode()
	if mode == utilisasiModeRuntime {
		return
	}

	if earned, raw, pct, ok := utilisasiFromStandar(ps); ok {
		row.UtilisasiSource = "standar"
		row.StdProc = earned
		row.StdEarnedSec = earned
		row.StdProcSec = ps.StdProcSec
		row.StdOutput = ps.StdOutput
		row.ProductivityRaw = utils.Round2(raw)
		row.ProductivityPct = utils.Round2(pct)
		row.Status = utils.StatusFromPct(row.ProductivityPct)
		row.Category = row.Status
		row.MainSource = "standar_time_sewing"
		return
	}

	if mode == utilisasiModeStandar {
		row.UtilisasiSource = "none"
		row.UtilisasiAvailable = false
		row.ProductivityRaw = 0
		row.ProductivityPct = 0
		row.Status = StatusNoStandar
		row.Category = StatusNoStandar
	}
}
