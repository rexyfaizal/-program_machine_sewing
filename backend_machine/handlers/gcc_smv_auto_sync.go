package handlers

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"backend_machine/repository"
	"backend_machine/utils"
)

// gccSmvSyncMu mencegah sync Master IE berjalan dobel (manual vs scheduler).
var gccSmvSyncMu sync.Mutex

// ErrGccSmvSyncBusy dikembalikan jika sync lain masih berjalan.
var ErrGccSmvSyncBusy = errors.New("sync Master IE sedang berjalan")

// RunGccSmvAutoSync = sync otomatis Master IE (dipakai scheduler).
// Alur sama dengan tombol sync otomatis: WO dari get-wo-breakdown,
// fallback GCC_WO_NOS env, lalu tarik SMV dan upsert ke gcc_smv_process.
func RunGccSmvAutoSync(ctx context.Context, repo *repository.Repository) (summary string, err error) {
	if !gccSmvSyncMu.TryLock() {
		return "", ErrGccSmvSyncBusy
	}
	defer gccSmvSyncMu.Unlock()

	started := recordGccSmvSyncStart("otomatis")
	defer func() {
		recordGccSmvSyncFinish("otomatis", started, err, summary)
	}()

	startDateFrom := utils.GccWoBreakdownStartDateFrom(time.Now())
	woNos, errBreakdown := utils.FetchGccWoNosFromBreakdown(ctx, startDateFrom)

	source := "breakdown"
	if errBreakdown != nil || len(woNos) == 0 {
		woNos = utils.GccWoNosFromEnv()
		source = "env"
	}

	if len(woNos) == 0 {
		if errBreakdown != nil {
			return "", fmt.Errorf("daftar WO kosong (breakdown gagal: %w)", errBreakdown)
		}
		return "", errors.New("daftar WO kosong (breakdown kosong dan GCC_WO_NOS kosong)")
	}

	rows, _, batches, err := utils.FetchAllGccSmvFlatRowsByWoNos(ctx, woNos)
	if err != nil {
		return "", fmt.Errorf("gagal ambil data GCC WO: %w", err)
	}

	var stats repository.GccSmvUpsertStats
	if source == "breakdown" {
		stats, err = repo.UpsertGccSmvProcessFromGcc(ctx, rows, woNos...)
	} else {
		stats, err = repo.UpsertGccSmvProcessFromGcc(ctx, rows)
	}
	if err != nil {
		return "", fmt.Errorf("gagal upsert gcc_smv_process: %w", err)
	}

	return fmt.Sprintf(
		"sumber=%s wo=%d batch=%d baru=%d update=%d dihapus=%d",
		source,
		len(woNos),
		batches,
		stats.Inserted,
		stats.Updated,
		stats.Deleted,
	), nil
}
