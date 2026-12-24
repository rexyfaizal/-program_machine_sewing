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
//	Rumus 1   = SUM(ProcTime / Standart Time Sewing)
//	Utilisasi = Rumus 1 / Output (ProcCounts x O/C) x 100, maksimal 100.
//
// ok=false kalau tidak ada siklus ber-Standar / Output = 0.
func utilisasiFromStandar(ps models.ProductionStats) (rumus1, raw, pct float64, ok bool) {
	if ps.StdCycles <= 0 || ps.StdOutput <= 0 {
		return 0, 0, 0, false
	}
	rumus1 = ps.StdRumus1
	raw = rumus1 / ps.StdOutput * 100
	pct = raw
	if pct > 100 {
		pct = 100
	}
	if pct < 0 {
		pct = 0
	}
	return rumus1, raw, pct, true
}

// applyUtilisasiStandar menimpa Utilisasi (pct/raw/status) pada baris sesuai mode.
// Dipanggil SETELAH rumus lama (Process ÷ Runtime) terisi, sebagai fallback.
func applyUtilisasiStandar(row *models.ProductivityRow, ps models.ProductionStats) {
	row.UtilisasiSource = "runtime"
	row.UtilisasiAvailable = true
	row.StdProc = 0
	row.StdOutput = 0

	mode := utilisasiMode()
	if mode == utilisasiModeRuntime {
		return
	}

	if rumus1, raw, pct, ok := utilisasiFromStandar(ps); ok {
		row.UtilisasiSource = "standar"
		row.StdProc = rumus1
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
