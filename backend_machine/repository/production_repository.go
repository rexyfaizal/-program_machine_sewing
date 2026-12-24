package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"backend_machine/models"
	"backend_machine/utils"
)

func (r *Repository) GetProductionStats(ctx context.Context, tableName string, start, end time.Time) (models.ProductionStats, error) {
	if !utils.SafeTableName(tableName) {
		return models.ProductionStats{}, fmt.Errorf("nama tabel tidak aman: %s", tableName)
	}

	if err := r.ensureMasterIeStandarOnce(ctx); err != nil {
		return models.ProductionStats{}, err
	}

	// Output = SUM(ProcCounts x Output per Cycle Master IE), fallback x1.
	// Complete / Incomplete / Cycles tetap hitungan siklus (tidak dibobot).
	query := fmt.Sprintf(`
WITH src0 AS (
    SELECT
        ISNULL(CONVERT(nvarchar(500), FileName), '-') AS FileName,
        TRY_CONVERT(int, ProcCounts) AS ProcCountsInt,
        TRY_CONVERT(bigint, ProcTime) AS ProcTimeBig,
        TRY_CONVERT(int, EndStitch) AS EndStitchInt,
        TRY_CONVERT(int, FileStitches) AS FileStitchesInt,
        TRY_CONVERT(datetime2, StartTime) AS StartDT
    FROM dbo.[%s]
    WHERE TRY_CONVERT(datetime2, StartTime) >= TRY_CONVERT(datetime2, @start_time)
      AND TRY_CONVERT(datetime2, StartTime) < TRY_CONVERT(datetime2, @end_time)
), src AS (
    SELECT src0.*,
        CAST(` + outputWeightExprSQL + ` AS DECIMAL(18, 4)) AS Weight,
        CAST(` + outputStdExprSQL + ` AS DECIMAL(18, 4)) AS Std
    FROM src0
    %s
), agg AS (
    SELECT
        ISNULL(SUM(ISNULL(ProcTimeBig, 0)), 0) AS ProcSec,
        ISNULL(SUM(CASE
            WHEN ProcCountsInt = 1 AND EndStitchInt = FileStitchesInt
            THEN ISNULL(ProcTimeBig, 0) ELSE 0 END), 0) AS OkProcSec,
        CAST(ROUND(ISNULL(SUM(CASE WHEN ProcCountsInt IS NULL THEN 0 ELSE ProcCountsInt * Weight END), 0), 0) AS BIGINT) AS Output,
        COUNT(1) AS Cycles,
        ISNULL(SUM(CASE
            WHEN ProcCountsInt = 1 AND EndStitchInt = FileStitchesInt THEN 1 ELSE 0 END), 0) AS Complete,
        ISNULL(SUM(CASE
            WHEN ISNULL(ProcCountsInt, 0) = 0 OR ISNULL(EndStitchInt, 0) < ISNULL(FileStitchesInt, 0)
            THEN 1 ELSE 0 END), 0) AS Incomplete,
        ISNULL(AVG(CASE WHEN ProcTimeBig IS NOT NULL THEN CONVERT(float, ProcTimeBig) END), 0) AS AvgCycle,
        ISNULL(MIN(CASE WHEN ProcTimeBig IS NOT NULL AND ProcTimeBig > 0 THEN CONVERT(float, ProcTimeBig) END), 0) AS MinCycle,
        ISNULL(MAX(ISNULL(ProcTimeBig, 0)), 0) AS MaxCycle,
        ISNULL(SUM(CASE WHEN ISNULL(ProcTimeBig, 0) >= 300 THEN 1 ELSE 0 END), 0) AS SlowCycles,
        COUNT(DISTINCT NULLIF(FileName, '')) AS UniqueFiles,
        ISNULL(SUM(CASE WHEN Std IS NOT NULL THEN CAST(ISNULL(ProcTimeBig, 0) AS float) / CAST(Std AS float) ELSE 0 END), 0) AS StdRumus1,
        ISNULL(SUM(CASE WHEN Std IS NOT NULL THEN CAST(ISNULL(ProcCountsInt, 0) AS float) * CAST(Weight AS float) ELSE 0 END), 0) AS StdOutput,
        ISNULL(SUM(CASE WHEN Std IS NOT NULL THEN 1 ELSE 0 END), 0) AS StdCycles,
        MIN(StartDT) AS FirstProcess,
        MAX(StartDT) AS LastProcess
    FROM src
)
SELECT
    agg.ProcSec,
    agg.OkProcSec,
    agg.Output,
    agg.Cycles,
    agg.Complete,
    agg.Incomplete,
    agg.AvgCycle,
    agg.MinCycle,
    agg.MaxCycle,
    agg.SlowCycles,
    agg.UniqueFiles,
    ISNULL((
        SELECT TOP (1) s.FileName
        FROM src s
        WHERE s.FileName IS NOT NULL AND s.FileName <> ''
        GROUP BY s.FileName
        ORDER BY COUNT(1) DESC, s.FileName ASC
    ), '-') AS TopFile,
    agg.StdRumus1,
    agg.StdOutput,
    agg.StdCycles,
    agg.FirstProcess,
    agg.LastProcess
FROM agg;
`, tableName, outputWeightApplySQL)

	var ps models.ProductionStats
	var first sql.NullTime
	var last sql.NullTime

	err := r.DB.QueryRowContext(ctx, query,
		sql.Named("start_time", formatNaiveDateTime(start)),
		sql.Named("end_time", formatNaiveDateTime(end)),
		sql.Named("machine_uuid", machineUUIDFromTable(tableName)),
	).Scan(
		&ps.ProcSec,
		&ps.OkProcSec,
		&ps.Output,
		&ps.Cycles,
		&ps.Complete,
		&ps.Incomplete,
		&ps.AvgCycle,
		&ps.MinCycle,
		&ps.MaxCycle,
		&ps.SlowCycles,
		&ps.UniqueFiles,
		&ps.TopFile,
		&ps.StdRumus1,
		&ps.StdOutput,
		&ps.StdCycles,
		&first,
		&last,
	)
	if err != nil {
		return models.ProductionStats{}, err
	}

	ps.TopFile = utils.CleanDisplayText(ps.TopFile)
	if ps.TopFile == "" {
		ps.TopFile = "-"
	}

	if first.Valid {
		ps.FirstProcess = first.Time.Format("2006-01-02 15:04:05")
	}

	if last.Valid {
		ps.LastProcess = last.Time.Format("2006-01-02 15:04:05")
	}

	return ps, nil
}
