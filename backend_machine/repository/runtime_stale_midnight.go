package repository

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"strings"
	"time"

	"backend_machine/utils"
)

// Mesin ini pernah tercatat menyala terus melewati tengah malam padahal sudah mati.
// Sesi Record_RunTime yang mulai tepat 00:00:00 dan tidak berisi siklus jahit
// tidak dihitung sebagai Power On. Hanya UUID ini yang dikoreksi.
const staleMidnightPowerUUID = "21BNeLqdqZcPDMf2"

func (r *Repository) correctStaleMidnightPower(
	ctx context.Context,
	uuid string,
	start, end time.Time,
	runtimeSec int64,
) int64 {
	if runtimeSec <= 0 || !strings.EqualFold(strings.TrimSpace(uuid), staleMidnightPowerUUID) {
		return runtimeSec
	}

	cut, err := r.staleMidnightPowerSec(ctx, uuid, start, end)
	if err != nil {
		log.Printf("koreksi runtime tengah malam uuid=%s: %v", uuid, err)
		return runtimeSec
	}
	if cut <= 0 {
		return runtimeSec
	}
	if cut >= runtimeSec {
		return 0
	}
	return runtimeSec - cut
}

func naiveLocal(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), t.Second(), 0, time.Local)
}

func (r *Repository) staleMidnightPowerSec(
	ctx context.Context,
	uuid string,
	start, end time.Time,
) (int64, error) {
	now := time.Now()
	if end.After(now) {
		end = now
	}
	if !end.After(start) {
		return 0, nil
	}

	tableName := "m" + strings.ToLower(strings.TrimSpace(uuid))
	if !utils.SafeTableName(tableName) {
		return 0, fmt.Errorf("nama tabel proses tidak aman")
	}

	rows, err := r.DB.QueryContext(ctx, `
SELECT
	TRY_CONVERT(DATETIME2(0), StartTime),
	TRY_CONVERT(DATETIME2(0), ShutTime)
FROM dbo.Record_RunTime
WHERE LOWER(LTRIM(RTRIM(UUID))) = LOWER(LTRIM(RTRIM(@uuid)))
  AND TRY_CONVERT(DATETIME2(0), StartTime) >= @start_time
  AND TRY_CONVERT(DATETIME2(0), StartTime) < @end_time
  AND CONVERT(VARCHAR(8), TRY_CONVERT(DATETIME2(0), StartTime), 108) = '00:00:00';
`,
		sql.Named("uuid", uuid),
		sql.Named("start_time", formatNaiveDateTime(start)),
		sql.Named("end_time", formatNaiveDateTime(end)),
	)
	if err != nil {
		return 0, err
	}
	defer rows.Close()

	type session struct {
		start time.Time
		end   time.Time
	}
	sessions := make([]session, 0, 2)
	for rows.Next() {
		var sessionStart time.Time
		var sessionEnd sql.NullTime
		if err := rows.Scan(&sessionStart, &sessionEnd); err != nil {
			return 0, err
		}
		// Driver membaca DATETIME sebagai UTC, padahal jam di DB adalah jam lokal.
		sessionStart = naiveLocal(sessionStart)
		stop := end
		if sessionEnd.Valid {
			stop = naiveLocal(sessionEnd.Time)
		}
		if stop.After(end) {
			stop = end
		}
		if sessionStart.Before(start) {
			sessionStart = start
		}
		if stop.After(sessionStart) {
			sessions = append(sessions, session{start: sessionStart, end: stop})
		}
	}
	if err := rows.Err(); err != nil {
		return 0, err
	}

	var tableExists int
	if err := r.DB.QueryRowContext(ctx, `
SELECT CASE WHEN OBJECT_ID(@table_name, N'U') IS NULL THEN 0 ELSE 1 END;
`, sql.Named("table_name", "dbo."+tableName)).Scan(&tableExists); err != nil {
		return 0, err
	}

	var cut int64
	for _, item := range sessions {
		if tableExists == 1 {
			var cycles int
			query := fmt.Sprintf(`
SELECT COUNT(*)
FROM dbo.%s
WHERE TRY_CONVERT(DATETIME2(0), StartTime) >= @session_start
  AND TRY_CONVERT(DATETIME2(0), StartTime) < @session_end;
`, tableName)
			if err := r.DB.QueryRowContext(
				ctx,
				query,
				sql.Named("session_start", formatNaiveDateTime(item.start)),
				sql.Named("session_end", formatNaiveDateTime(item.end)),
			).Scan(&cycles); err != nil {
				return 0, err
			}
			if cycles > 0 {
				continue
			}
		}
		cut += int64(item.end.Sub(item.start).Seconds())
	}
	return cut, nil
}
