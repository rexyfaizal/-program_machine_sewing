package repository

import (
	"context"
	"database/sql"
	"fmt"
	"math"
	"strings"

	"backend_machine/models"
)

const masterIeStandarBatchSize = 200

// EnsureMasterIeStandarSchema membuat tabel STANDAR/TARGETAN per nama proses.
// Dipisah dari gcc_smv_process supaya isian IE tidak hilang saat sync GCC
// (baris GCC bisa dihapus / diganti per WO).
func (r *Repository) EnsureMasterIeStandarSchema(ctx context.Context) error {
	_, err := r.DB.ExecContext(ctx, `
IF OBJECT_ID(N'dbo.master_ie_standar', N'U') IS NULL
BEGIN
	CREATE TABLE dbo.master_ie_standar (
		id BIGINT IDENTITY(1,1) NOT NULL CONSTRAINT PK_master_ie_standar PRIMARY KEY,
		nama_proses_key NVARCHAR(500) NOT NULL,
		nama_proses NVARCHAR(500) NOT NULL,
		standar DECIMAL(18, 4) NULL,
		targetan DECIMAL(18, 4) NULL,
		updated_at DATETIME2 NOT NULL CONSTRAINT DF_master_ie_standar_updated_at DEFAULT SYSUTCDATETIME()
	);

	CREATE UNIQUE INDEX UX_master_ie_standar_key
		ON dbo.master_ie_standar (nama_proses_key);
END;
`)
	return err
}

// normalizeProsesKey = kunci pencocokan nama proses (sama dengan LOWER(LTRIM(RTRIM())) di SQL).
func normalizeProsesKey(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}

// ListMasterIeStandarTemplate = daftar nama proses unik dari gcc_smv_process + nilai yang sudah diisi.
// Filter (opsional) membatasi baris gcc_smv_process yang dipakai; kolom WO / Style
// berisi daftar nilai unik (dipisah koma) dari baris yang lolos filter.
func (r *Repository) ListMasterIeStandarTemplate(
	ctx context.Context,
	filter models.GccSmvListFilter,
) ([]models.MasterIeStandarTemplateRow, error) {
	if err := r.EnsureGccSmvProcessSchema(ctx); err != nil {
		return nil, err
	}
	if err := r.EnsureMasterIeStandarSchema(ctx); err != nil {
		return nil, err
	}

	where, args := buildGccSmvListWhere(filter)
	notEmpty := "LTRIM(RTRIM(ISNULL(g.nama_proses, ''))) <> ''"
	if where == "" {
		where = "WHERE " + notEmpty
	} else {
		where += "\n  AND " + notEmpty
	}

	// Satu baris per kombinasi (nama proses, WO, style); digabung per nama proses di Go.
	query := `
SELECT DISTINCT
	LTRIM(RTRIM(g.nama_proses)) AS nama_proses,
	ISNULL(g.proses_id, '') AS proses_id,
	LTRIM(RTRIM(ISNULL(g.wo_no, ''))) AS wo_no,
	LTRIM(RTRIM(ISNULL(g.style, ''))) AS style,
	CAST(m.standar AS FLOAT) AS standar,
	CAST(m.targetan AS FLOAT) AS targetan
FROM dbo.gcc_smv_process g
LEFT JOIN dbo.master_ie_standar m
	ON m.nama_proses_key = LOWER(LTRIM(RTRIM(g.nama_proses)))
` + where + `
ORDER BY nama_proses, wo_no, style;
`

	rows, err := r.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	type agg struct {
		item   models.MasterIeStandarTemplateRow
		wos    []string
		styles []string
		woSet  map[string]struct{}
		stSet  map[string]struct{}
	}
	order := make([]string, 0, 2500)
	byKey := make(map[string]*agg, 2500)

	for rows.Next() {
		var name, prosesID, wo, style string
		var standar, targetan sql.NullFloat64
		if err := rows.Scan(&name, &prosesID, &wo, &style, &standar, &targetan); err != nil {
			return nil, err
		}
		key := normalizeProsesKey(name)
		a, ok := byKey[key]
		if !ok {
			a = &agg{
				woSet: map[string]struct{}{},
				stSet: map[string]struct{}{},
			}
			a.item.NamaProses = name
			a.item.ProsesID = prosesID
			if standar.Valid {
				v := standar.Float64
				a.item.Standar = &v
			}
			if targetan.Valid {
				v := targetan.Float64
				a.item.Targetan = &v
			}
			byKey[key] = a
			order = append(order, key)
		} else if prosesID != "" && (a.item.ProsesID == "" || prosesID < a.item.ProsesID) {
			a.item.ProsesID = prosesID
		}
		if wo != "" {
			if _, seen := a.woSet[wo]; !seen {
				a.woSet[wo] = struct{}{}
				a.wos = append(a.wos, wo)
			}
		}
		if style != "" {
			if _, seen := a.stSet[style]; !seen {
				a.stSet[style] = struct{}{}
				a.styles = append(a.styles, style)
			}
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	out := make([]models.MasterIeStandarTemplateRow, 0, len(order))
	for _, key := range order {
		a := byKey[key]
		a.item.Wo = strings.Join(a.wos, ", ")
		a.item.Style = strings.Join(a.styles, ", ")
		out = append(out, a.item)
	}
	return out, nil
}

func validStandarNumber(v *float64) bool {
	return v != nil && !math.IsNaN(*v) && !math.IsInf(*v, 0) && *v >= 0
}

// ImportMasterIeStandar upsert STANDAR/TARGETAN per nama proses.
// - Nama proses harus ada di gcc_smv_process (kalau tidak: dilaporkan error).
// - Sel kosong = tidak mengubah nilai lama.
func (r *Repository) ImportMasterIeStandar(
	ctx context.Context,
	input models.MasterIeStandarImportRequest,
) (models.MasterIeStandarImportResponse, error) {
	resp := models.MasterIeStandarImportResponse{
		Status: "ok",
		Total:  len(input.Rows),
	}

	if err := r.EnsureGccSmvProcessSchema(ctx); err != nil {
		return resp, err
	}
	if err := r.EnsureMasterIeStandarSchema(ctx); err != nil {
		return resp, err
	}

	known := make(map[string]string)
	knownRows, err := r.DB.QueryContext(ctx, `
SELECT DISTINCT LTRIM(RTRIM(nama_proses))
FROM dbo.gcc_smv_process
WHERE LTRIM(RTRIM(ISNULL(nama_proses, ''))) <> '';
`)
	if err != nil {
		return resp, err
	}
	for knownRows.Next() {
		var name string
		if err := knownRows.Scan(&name); err != nil {
			knownRows.Close()
			return resp, err
		}
		known[normalizeProsesKey(name)] = name
	}
	if err := knownRows.Err(); err != nil {
		knownRows.Close()
		return resp, err
	}
	knownRows.Close()

	type readyRow struct {
		key      string
		name     string
		standar  *float64
		targetan *float64
	}

	ready := make(map[string]readyRow, len(input.Rows))
	addError := func(row models.MasterIeStandarImportRow, msg string) {
		resp.Skipped++
		resp.Errors = append(resp.Errors, models.MasterIeStandarImportError{
			ExcelRow:   row.ExcelRow,
			NamaProses: row.NamaProses,
			Message:    msg,
		})
	}

	for _, row := range input.Rows {
		name := strings.TrimSpace(row.NamaProses)
		if name == "" {
			addError(row, "Nama proses kosong.")
			continue
		}

		if row.Standar == nil && row.Targetan == nil {
			resp.Skipped++ // sel kosong: lewati tanpa error
			continue
		}
		if row.Standar != nil && !validStandarNumber(row.Standar) {
			addError(row, "STANDAR harus angka >= 0.")
			continue
		}
		if row.Targetan != nil && !validStandarNumber(row.Targetan) {
			addError(row, "TARGETAN harus angka >= 0.")
			continue
		}

		key := normalizeProsesKey(name)
		canonical, ok := known[key]
		if !ok {
			addError(row, "Nama proses tidak ada di Master IE (gcc_smv_process).")
			continue
		}

		// Duplikat di file: baris terakhir menang.
		ready[key] = readyRow{key: key, name: canonical, standar: row.Standar, targetan: row.Targetan}
	}

	list := make([]readyRow, 0, len(ready))
	for _, item := range ready {
		list = append(list, item)
	}

	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return resp, err
	}
	defer tx.Rollback()

	for i := 0; i < len(list); i += masterIeStandarBatchSize {
		end := i + masterIeStandarBatchSize
		if end > len(list) {
			end = len(list)
		}
		batch := list[i:end]

		var source strings.Builder
		args := make([]any, 0, len(batch)*4)
		for j, item := range batch {
			if j > 0 {
				source.WriteString(" UNION ALL ")
			}
			source.WriteString(fmt.Sprintf(
				"SELECT @k%d AS nama_proses_key, @n%d AS nama_proses, CAST(@s%d AS DECIMAL(18,4)) AS standar, CAST(@t%d AS DECIMAL(18,4)) AS targetan",
				j, j, j, j,
			))
			args = append(args,
				sql.Named(fmt.Sprintf("k%d", j), item.key),
				sql.Named(fmt.Sprintf("n%d", j), item.name),
				sql.Named(fmt.Sprintf("s%d", j), nullFloat64(item.standar)),
				sql.Named(fmt.Sprintf("t%d", j), nullFloat64(item.targetan)),
			)
		}

		query := `
MERGE dbo.master_ie_standar WITH (HOLDLOCK) AS target
USING (
` + source.String() + `
) AS source
ON target.nama_proses_key = source.nama_proses_key
WHEN MATCHED THEN
	UPDATE SET
		nama_proses = source.nama_proses,
		standar = ISNULL(source.standar, target.standar),
		targetan = ISNULL(source.targetan, target.targetan),
		updated_at = SYSUTCDATETIME()
WHEN NOT MATCHED THEN
	INSERT (nama_proses_key, nama_proses, standar, targetan, updated_at)
	VALUES (source.nama_proses_key, source.nama_proses, source.standar, source.targetan, SYSUTCDATETIME());
`
		res, err := tx.ExecContext(ctx, query, args...)
		if err != nil {
			return resp, fmt.Errorf("gagal simpan STANDAR/TARGETAN: %w", err)
		}
		if n, err := res.RowsAffected(); err == nil {
			resp.Upserted += int(n)
		}
	}

	if err := tx.Commit(); err != nil {
		return resp, err
	}

	resp.Message = fmt.Sprintf(
		"Import selesai. %d nama proses tersimpan, %d dilewati.",
		resp.Upserted,
		resp.Skipped,
	)
	return resp, nil
}

// SaveMasterIeStandar = simpan manual 1 nama proses (edit / tambah).
// Beda dengan import: nilai nil MENGHAPUS nilai lama (kosong = null).
// Return: nama proses kanonik + jumlah baris Master IE yang terpengaruh.
func (r *Repository) SaveMasterIeStandar(
	ctx context.Context,
	input models.MasterIeStandarSaveRequest,
) (models.MasterIeStandarSaveResponse, error) {
	resp := models.MasterIeStandarSaveResponse{Status: "ok"}

	name := strings.TrimSpace(input.NamaProses)
	if name == "" {
		return resp, fmt.Errorf("nama proses wajib diisi")
	}
	if input.Standar != nil && !validStandarNumber(input.Standar) {
		return resp, fmt.Errorf("STANDAR harus angka >= 0")
	}
	if input.Targetan != nil && !validStandarNumber(input.Targetan) {
		return resp, fmt.Errorf("TARGETAN harus angka >= 0")
	}

	if err := r.EnsureGccSmvProcessSchema(ctx); err != nil {
		return resp, err
	}
	if err := r.EnsureMasterIeStandarSchema(ctx); err != nil {
		return resp, err
	}

	key := normalizeProsesKey(name)

	var canonical string
	var affected int
	err := r.DB.QueryRowContext(ctx, `
SELECT TOP 1 LTRIM(RTRIM(nama_proses)),
	(SELECT COUNT(*) FROM dbo.gcc_smv_process
	 WHERE LOWER(LTRIM(RTRIM(nama_proses))) = @key)
FROM dbo.gcc_smv_process
WHERE LOWER(LTRIM(RTRIM(nama_proses))) = @key;
`, sql.Named("key", key)).Scan(&canonical, &affected)
	if err == sql.ErrNoRows {
		return resp, fmt.Errorf("nama proses %q tidak ada di Master IE (gcc_smv_process)", name)
	}
	if err != nil {
		return resp, err
	}

	_, err = r.DB.ExecContext(ctx, `
MERGE dbo.master_ie_standar WITH (HOLDLOCK) AS target
USING (SELECT @key AS nama_proses_key) AS source
ON target.nama_proses_key = source.nama_proses_key
WHEN MATCHED THEN
	UPDATE SET
		nama_proses = @name,
		standar = CAST(@standar AS DECIMAL(18,4)),
		targetan = CAST(@targetan AS DECIMAL(18,4)),
		updated_at = SYSUTCDATETIME()
WHEN NOT MATCHED THEN
	INSERT (nama_proses_key, nama_proses, standar, targetan, updated_at)
	VALUES (@key, @name, CAST(@standar AS DECIMAL(18,4)), CAST(@targetan AS DECIMAL(18,4)), SYSUTCDATETIME());
`,
		sql.Named("key", key),
		sql.Named("name", canonical),
		sql.Named("standar", nullFloat64(input.Standar)),
		sql.Named("targetan", nullFloat64(input.Targetan)),
	)
	if err != nil {
		return resp, fmt.Errorf("gagal simpan STANDAR/TARGETAN: %w", err)
	}

	resp.NamaProses = canonical
	resp.AffectedRows = affected
	resp.Message = fmt.Sprintf("Tersimpan untuk \"%s\" (berlaku di %d baris Master IE).", canonical, affected)
	return resp, nil
}

func nullFloat64(v *float64) any {
	if v == nil {
		return nil
	}
	return *v
}
