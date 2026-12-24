package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"backend_machine/models"
	"backend_machine/utils"
)

// alarmWhereSQL = filter alarm per mesin + rentang waktu.
//
// Dibuat "sargable" supaya index PK record_alarmlog
// (AlarmDate, AlarmTime, UUID, Content) bisa dipakai (seek, bukan scan 200rb+ baris):
//   - kolom AlarmDate dibiarkan polos (tanpa TRY_CONVERT),
//   - parameter UUID di-CAST ke varchar (kolom UUID bertipe varchar; parameter
//     nvarchar akan memaksa konversi tipe di setiap baris),
//   - batas waktu (datetimeoffset dari driver) diubah ke datetime2 UTC. Ini setara
//     dengan perilaku lama (datetime2 dibandingkan dengan datetimeoffset dianggap UTC),
//     jadi hasil hitungan tidak berubah.
const alarmWhereSQL = `
WHERE UUID = CAST(@uuid AS varchar(64))
  AND AlarmDate >= CONVERT(datetime2, SWITCHOFFSET(@start_time, '+00:00'))
  AND AlarmDate < CONVERT(datetime2, SWITCHOFFSET(@end_time, '+00:00'))`

func (r *Repository) GetAlarmStats(ctx context.Context, uuid string, start, end time.Time) (models.AlarmStats, error) {
	var alarmCount int64

	// 1 query: 3 alarm teratas + total semua alarm (SUM(COUNT) OVER dihitung
	// sebelum TOP, jadi = jumlah seluruh baris alarm pada rentang).
	query := `
SELECT TOP (3)
    ISNULL(CONVERT(nvarchar(500), Content), '-') AS Content,
    COUNT(1) AS Total,
    SUM(COUNT(1)) OVER () AS AllTotal
FROM dbo.record_alarmlog` + alarmWhereSQL + `
GROUP BY ISNULL(CONVERT(nvarchar(500), Content), '-')
ORDER BY COUNT(1) DESC, Content ASC;
`

	rows, err := r.DB.QueryContext(ctx, query,
		sql.Named("uuid", uuid),
		sql.Named("start_time", start),
		sql.Named("end_time", end),
	)
	if err != nil {
		return models.AlarmStats{}, err
	}
	defer rows.Close()

	var parts []string

	for rows.Next() {
		var content string
		var total int64
		var allTotal int64

		if err := rows.Scan(&content, &total, &allTotal); err != nil {
			return models.AlarmStats{}, err
		}

		alarmCount = allTotal

		content = utils.CleanDisplayText(content)
		if content == "" {
			content = "Alarm"
		}

		parts = append(parts, fmt.Sprintf("%s (%d)", content, total))
	}

	if err := rows.Err(); err != nil {
		return models.AlarmStats{}, err
	}

	return models.AlarmStats{
		AlarmCount: alarmCount,
		AlarmTypes: strings.Join(parts, " | "),
	}, nil
}

func (r *Repository) GetAlarmGroups(ctx context.Context, uuid string, start, end time.Time) ([]models.AlarmGroup, error) {
	query := `
SELECT TOP (10)
    ISNULL(CONVERT(nvarchar(500), Content), '-') AS Content,
    COUNT(1) AS Total
FROM dbo.record_alarmlog` + alarmWhereSQL + `
GROUP BY ISNULL(CONVERT(nvarchar(500), Content), '-')
ORDER BY COUNT(1) DESC, Content ASC;
`

	rows, err := r.DB.QueryContext(ctx, query,
		sql.Named("uuid", uuid),
		sql.Named("start_time", start),
		sql.Named("end_time", end),
	)
	if err != nil {
		return []models.AlarmGroup{}, err
	}
	defer rows.Close()

	var list []models.AlarmGroup

	for rows.Next() {
		var content string
		var total int64

		if err := rows.Scan(&content, &total); err != nil {
			return []models.AlarmGroup{}, err
		}

		content = utils.CleanDisplayText(content)
		if content == "" {
			content = "Alarm"
		}

		list = append(list, models.AlarmGroup{
			Content: content,
			Total:   total,
		})
	}

	return list, rows.Err()
}
