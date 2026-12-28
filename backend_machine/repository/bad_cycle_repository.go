package repository

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"sort"
	"strings"
	"time"

	"backend_machine/models"
	"backend_machine/utils"
)

const (
	// StopInterval di atas nilai ini dianggap korup (siklus normal 0 / kecil).
	corruptStopIntervalLimit = 100000.0
	minOffPeriodSec          = 5
)

// durText: 3485 -> "58m 05s", 5000 -> "1j 23m 20s".
func durText(sec int64) string {
	if sec < 0 {
		sec = 0
	}
	h := sec / 3600
	m := (sec % 3600) / 60
	s := sec % 60
	if h > 0 {
		return fmt.Sprintf("%dj %02dm %02ds", h, m, s)
	}
	if m > 0 {
		return fmt.Sprintf("%dm %02ds", m, s)
	}
	return fmt.Sprintf("%ds", s)
}

func (r *Repository) tableHasColumn(ctx context.Context, tableName, column string) bool {
	var n sql.NullInt64
	err := r.DB.QueryRowContext(ctx,
		`SELECT COL_LENGTH(@tbl, @col)`,
		sql.Named("tbl", "dbo."+tableName),
		sql.Named("col", column),
	).Scan(&n)
	return err == nil && n.Valid && n.Int64 > 0
}

type runtimeSpan struct {
	start time.Time
	end   time.Time
}

// GetBadCycles mengambil rincian siklus rusak pada window [start, end):
// siklus yang ProcTime tercatat-nya lebih besar dari waktu mesin menyala
// (lihat cycleEffectiveApplySQL) lebih dari badCycleThresholdSec.
func (r *Repository) GetBadCycles(ctx context.Context, tableName string, start, end time.Time) ([]models.BadCycle, error) {
	if !utils.SafeTableName(tableName) {
		return nil, fmt.Errorf("nama tabel tidak aman: %s", tableName)
	}

	stopExpr := "CAST(NULL AS float)"
	if r.tableHasColumn(ctx, tableName, "StopInterval") {
		stopExpr = "TRY_CONVERT(float, StopInterval)"
	}
	procStopExpr := "CAST(NULL AS float)"
	if r.tableHasColumn(ctx, tableName, "ProcTimeWithStop") {
		procStopExpr = "TRY_CONVERT(float, ProcTimeWithStop)"
	}

	query := fmt.Sprintf(`
WITH src0 AS (
    SELECT
        ISNULL(CONVERT(nvarchar(500), FileName), '-') AS FileName,
        TRY_CONVERT(int, ProcCounts) AS ProcCountsInt,
        TRY_CONVERT(bigint, ProcTime) AS ProcTimeBig,
        TRY_CONVERT(int, EndStitch) AS EndStitchInt,
        TRY_CONVERT(int, FileStitches) AS FileStitchesInt,
        TRY_CONVERT(datetime2, StartTime) AS StartDT,
        %s AS StopIntervalF,
        %s AS ProcTimeWithStopF
    FROM dbo.[%s]
    WHERE TRY_CONVERT(datetime2, StartTime) >= TRY_CONVERT(datetime2, @start_time)
      AND TRY_CONVERT(datetime2, StartTime) < TRY_CONVERT(datetime2, @end_time)
)
SELECT
    src0.FileName,
    src0.StartDT,
    ISNULL(src0.ProcTimeBig, 0) AS Recorded,
    CAST(`+cycleEffSecExprSQL+` AS bigint) AS EffSec,
    ISNULL(src0.ProcCountsInt, 0),
    ISNULL(src0.EndStitchInt, 0),
    ISNULL(src0.FileStitchesInt, 0),
    src0.StopIntervalF,
    src0.ProcTimeWithStopF
FROM src0
%s
WHERE (`+cycleBadExprSQL+`) = 1
ORDER BY src0.StartDT ASC;
`, stopExpr, procStopExpr, tableName, cycleEffectiveApplySQL)

	rows, err := r.DB.QueryContext(ctx, query,
		sql.Named("start_time", formatNaiveDateTime(start)),
		sql.Named("end_time", formatNaiveDateTime(end)),
		sql.Named("machine_uuid", machineUUIDFromTable(tableName)),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []models.BadCycle
	for rows.Next() {
		var fileName string
		var startDT sql.NullTime
		var recorded, eff, procCounts, endStitch, fileStitches int64
		var stopF, procStopF sql.NullFloat64
		if err := rows.Scan(&fileName, &startDT, &recorded, &eff, &procCounts, &endStitch, &fileStitches, &stopF, &procStopF); err != nil {
			return nil, err
		}
		if !startDT.Valid {
			continue
		}

		fileName = utils.CleanDisplayText(fileName)
		if fileName == "" {
			fileName = "-"
		}

		endDT := startDT.Time.Add(time.Duration(recorded) * time.Second)
		offSec := recorded - eff
		if offSec < 0 {
			offSec = 0
		}

		bc := models.BadCycle{
			FileName:      fileName,
			StartTime:     startDT.Time.Format("2006-01-02 15:04:05"),
			EndTime:       endDT.Format("2006-01-02 15:04:05"),
			RecordedSec:   recorded,
			RecordedText:  durText(recorded),
			EffectiveSec:  eff,
			EffectiveText: durText(eff),
			OffSec:        offSec,
			OffText:       durText(offSec),
			OffPeriods:    []models.BadCycleOffPeriod{},
			ProcCounts:    procCounts,
			EndStitch:     endStitch,
			FileStitches:  fileStitches,
		}
		if stopF.Valid {
			v := stopF.Float64
			bc.StopInterval = &v
		}
		if procStopF.Valid {
			v := procStopF.Float64
			bc.ProcTimeStop = &v
		}
		out = append(out, bc)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(out) == 0 {
		return out, nil
	}

	r.fillBadCycleOffPeriods(ctx, tableName, out)
	for i := range out {
		out[i].Reason = badCycleReason(out[i])
	}
	return out, nil
}

// fillBadCycleOffPeriods mengisi rentang mesin mati (di luar sesi Record_RunTime)
// untuk tiap siklus rusak.
func (r *Repository) fillBadCycleOffPeriods(ctx context.Context, tableName string, cycles []models.BadCycle) {
	const layout = "2006-01-02 15:04:05"

	from, to := time.Time{}, time.Time{}
	for i, c := range cycles {
		s, err1 := time.Parse(layout, c.StartTime)
		e, err2 := time.Parse(layout, c.EndTime)
		if err1 != nil || err2 != nil {
			continue
		}
		if i == 0 || s.Before(from) || from.IsZero() {
			from = s
		}
		if e.After(to) {
			to = e
		}
	}
	if from.IsZero() || to.IsZero() {
		return
	}

	rows, err := r.DB.QueryContext(ctx, `
SELECT
    TRY_CONVERT(datetime2, StartTime),
    TRY_CONVERT(datetime2, COALESCE(ShutTime, SYSDATETIME()))
FROM dbo.Record_RunTime
WHERE UUID = CAST(@uuid AS varchar(50))
  AND StartTime < TRY_CONVERT(datetime2, @to)
  AND COALESCE(ShutTime, SYSDATETIME()) > TRY_CONVERT(datetime2, @from)
ORDER BY StartTime ASC;`,
		sql.Named("uuid", machineUUIDFromTable(tableName)),
		sql.Named("from", from.Format(layout)),
		sql.Named("to", to.Format(layout)),
	)
	if err != nil {
		log.Printf("bad cycle off periods uuid=%s: %v", machineUUIDFromTable(tableName), err)
		return
	}
	defer rows.Close()

	var spans []runtimeSpan
	for rows.Next() {
		var s, e sql.NullTime
		if err := rows.Scan(&s, &e); err != nil {
			continue
		}
		if s.Valid && e.Valid && e.Time.After(s.Time) {
			spans = append(spans, runtimeSpan{start: s.Time, end: e.Time})
		}
	}
	sort.Slice(spans, func(i, j int) bool { return spans[i].start.Before(spans[j].start) })

	for i := range cycles {
		cs, err1 := time.Parse(layout, cycles[i].StartTime)
		ce, err2 := time.Parse(layout, cycles[i].EndTime)
		if err1 != nil || err2 != nil {
			continue
		}

		cursor := cs
		addOff := func(a, b time.Time) {
			sec := int64(b.Sub(a).Seconds())
			if sec < minOffPeriodSec {
				return
			}
			cycles[i].OffPeriods = append(cycles[i].OffPeriods, models.BadCycleOffPeriod{
				Start: a.Format("15:04:05"),
				End:   b.Format("15:04:05"),
				Sec:   sec,
				Text:  durText(sec),
			})
		}
		for _, sp := range spans {
			a, b := sp.start, sp.end
			if a.Before(cs) {
				a = cs
			}
			if b.After(ce) {
				b = ce
			}
			if !b.After(a) {
				continue
			}
			if a.After(cursor) {
				addOff(cursor, a)
			}
			if b.After(cursor) {
				cursor = b
			}
		}
		if ce.After(cursor) {
			addOff(cursor, ce)
		}
	}
}

func badCycleReason(c models.BadCycle) string {
	var b strings.Builder
	fmt.Fprintf(&b, "ProcTime tercatat %s, mesin hanya menyala %s di dalam siklus (mati %s).",
		c.RecordedText, c.EffectiveText, c.OffText)
	if c.StopInterval != nil && *c.StopInterval > corruptStopIntervalLimit {
		fmt.Fprintf(&b, " StopInterval korup (%.0f).", *c.StopInterval)
	}
	if c.ProcTimeStop != nil && *c.ProcTimeStop < 0 {
		fmt.Fprintf(&b, " ProcTimeWithStop negatif (%.0f).", *c.ProcTimeStop)
	}
	fmt.Fprintf(&b, " Dihitung sebagai %s.", c.EffectiveText)
	return b.String()
}

// attachBadCycles mengisi info siklus rusak pada baris mesin.
// Rincian hanya diquery kalau GetProductionStats menemukan siklus rusak.
func (r *Repository) attachBadCycles(ctx context.Context, row *models.ProductivityRow, tableName string, ps models.ProductionStats, start, end time.Time) {
	row.BadCycleCount = ps.BadCycles
	row.BadCycleCutSec = ps.BadCutSec
	if ps.BadCycles <= 0 {
		return
	}
	cycles, err := r.GetBadCycles(ctx, tableName, start, end)
	if err != nil {
		log.Printf("bad cycles skip table=%s: %v", tableName, err)
		return
	}
	row.BadCycles = cycles
}
