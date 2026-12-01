package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"backend_machine/models"
)

var ErrProcessStyleNotFound = errors.New("process style tidak ditemukan")

func (r *Repository) EnsureProcessStylePairExists(
	ctx context.Context,
	tx *sql.Tx,
	styleName string,
	processName string,
	woNo ...string,
) error {
	styleName = strings.TrimSpace(styleName)
	processName = strings.TrimSpace(processName)
	wo := ""
	if len(woNo) > 0 {
		wo = strings.TrimSpace(woNo[0])
	}

	if styleName == "" {
		return fmt.Errorf("style wajib diisi")
	}
	if processName == "" {
		return fmt.Errorf("proses wajib diisi")
	}

	query := `
		SELECT TOP 1 [id]
		FROM dbo.gcc_smv_process
		WHERE LOWER(LTRIM(RTRIM(style))) = LOWER(LTRIM(RTRIM(@style)))
		  AND LOWER(LTRIM(RTRIM(nama_proses))) = LOWER(LTRIM(RTRIM(@proses)))
		  AND (@wo = '' OR LOWER(LTRIM(RTRIM(wo_no))) = LOWER(LTRIM(RTRIM(@wo))));
	`

	var id int64
	var err error

	if tx != nil {
		err = tx.QueryRowContext(
			ctx,
			query,
			sql.Named("style", styleName),
			sql.Named("proses", processName),
			sql.Named("wo", wo),
		).Scan(&id)
	} else {
		err = r.DB.QueryRowContext(
			ctx,
			query,
			sql.Named("style", styleName),
			sql.Named("proses", processName),
			sql.Named("wo", wo),
		).Scan(&id)
	}

	if err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf(
				"%w: wo=%s style=%s proses=%s",
				ErrProcessStylePairNotFound,
				wo,
				styleName,
				processName,
			)
		}
		return err
	}

	return nil
}

func (r *Repository) GetProcessStyleStyles(ctx context.Context, q string, woNo string) ([]models.ProcessStyleItem, error) {
	q = strings.TrimSpace(q)
	woNo = strings.TrimSpace(woNo)

	query := `
		SELECT DISTINCT style AS styleName
		FROM dbo.gcc_smv_process
		WHERE
			(@wo = '' OR LOWER(LTRIM(RTRIM(wo_no))) = LOWER(LTRIM(RTRIM(@wo))))
			AND (@q = '' OR style LIKE '%' + @q + '%')
		ORDER BY style;
	`

	rows, err := r.DB.QueryContext(
		ctx,
		query,
		sql.Named("q", q),
		sql.Named("wo", woNo),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	data := make([]models.ProcessStyleItem, 0)

	for rows.Next() {
		var item models.ProcessStyleItem
		if err := rows.Scan(&item.StyleName); err != nil {
			return nil, err
		}
		data = append(data, item)
	}

	return data, rows.Err()
}

func (r *Repository) GetProcessStyleProcesses(ctx context.Context, style string, q string, woNo string) ([]models.ProcessStyleProcess, error) {
	style = strings.TrimSpace(style)
	q = strings.TrimSpace(q)
	woNo = strings.TrimSpace(woNo)

	query := `
		SELECT
			id,
			nama_proses AS processName,
			style AS styleName
		FROM dbo.gcc_smv_process
		WHERE
			style = @style
			AND (@wo = '' OR LOWER(LTRIM(RTRIM(wo_no))) = LOWER(LTRIM(RTRIM(@wo))))
			AND (@q = '' OR nama_proses LIKE '%' + @q + '%')
		ORDER BY
			nama_proses, id;
	`

	rows, err := r.DB.QueryContext(
		ctx,
		query,
		sql.Named("style", style),
		sql.Named("q", q),
		sql.Named("wo", woNo),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	data := make([]models.ProcessStyleProcess, 0)

	for rows.Next() {
		var item models.ProcessStyleProcess
		if err := rows.Scan(&item.ID, &item.ProcessName, &item.StyleName); err != nil {
			return nil, err
		}
		data = append(data, item)
	}

	return data, rows.Err()
}

func (r *Repository) ListProcessStyle(ctx context.Context, q string) ([]models.ProcessStyleRecord, error) {
	q = strings.TrimSpace(q)

	query := `
		SELECT
			ps.[id],
			ISNULL(ps.[proses], '') AS processName,
			CAST(ps.[style] AS NVARCHAR(100)) AS styleName,
			ISNULL(CONVERT(VARCHAR(19), ps.[created_at], 120), '') AS createdAt,
			ct.ct_total AS ctTotal
		FROM [sewingiot].[dbo].[dt_proses_style] ps
		LEFT JOIN dbo.operator_ct_style ct
			ON LOWER(LTRIM(RTRIM(ct.style_name))) = LOWER(LTRIM(RTRIM(CAST(ps.[style] AS NVARCHAR(100)))))
		   AND LOWER(LTRIM(RTRIM(ct.process_name))) = LOWER(LTRIM(RTRIM(ISNULL(ps.[proses], ''))))
		WHERE
			@q = ''
			OR CAST(ps.[style] AS NVARCHAR(100)) LIKE '%' + @q + '%'
			OR ps.[proses] LIKE '%' + @q + '%'
		ORDER BY
			CAST(ps.[style] AS NVARCHAR(100)),
			ps.[id];
	`

	rows, err := r.DB.QueryContext(ctx, query, sql.Named("q", q))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	data := make([]models.ProcessStyleRecord, 0)

	for rows.Next() {
		var item models.ProcessStyleRecord
		var ctTotal sql.NullFloat64

		if err := rows.Scan(
			&item.ID,
			&item.ProcessName,
			&item.StyleName,
			&item.CreatedAt,
			&ctTotal,
		); err != nil {
			return nil, err
		}

		if ctTotal.Valid {
			value := ctTotal.Float64
			item.CtTotal = &value
		}

		data = append(data, item)
	}

	return data, rows.Err()
}

func (r *Repository) GetProcessStyleByID(ctx context.Context, id int64) (models.ProcessStyleRecord, error) {
	query := `
		SELECT TOP 1
			ps.[id],
			ISNULL(ps.[proses], '') AS processName,
			CAST(ps.[style] AS NVARCHAR(100)) AS styleName,
			ISNULL(CONVERT(VARCHAR(19), ps.[created_at], 120), '') AS createdAt,
			ct.ct_total AS ctTotal
		FROM [sewingiot].[dbo].[dt_proses_style] ps
		LEFT JOIN dbo.operator_ct_style ct
			ON LOWER(LTRIM(RTRIM(ct.style_name))) = LOWER(LTRIM(RTRIM(CAST(ps.[style] AS NVARCHAR(100)))))
		   AND LOWER(LTRIM(RTRIM(ct.process_name))) = LOWER(LTRIM(RTRIM(ISNULL(ps.[proses], ''))))
		WHERE ps.[id] = @id;
	`

	var item models.ProcessStyleRecord
	var ctTotal sql.NullFloat64

	err := r.DB.QueryRowContext(ctx, query, sql.Named("id", id)).Scan(
		&item.ID,
		&item.ProcessName,
		&item.StyleName,
		&item.CreatedAt,
		&ctTotal,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return item, ErrProcessStyleNotFound
		}
		return item, err
	}

	if ctTotal.Valid {
		value := ctTotal.Float64
		item.CtTotal = &value
	}

	return item, nil
}

func (r *Repository) CreateProcessStyle(ctx context.Context, input models.ProcessStyleRequest) (models.ProcessStyleRecord, error) {
	processName := strings.TrimSpace(input.ProcessName)
	styleName := strings.TrimSpace(input.StyleName)

	query := `
		INSERT INTO [sewingiot].[dbo].[dt_proses_style] (
			[proses],
			[style],
			[created_at]
		)
		OUTPUT INSERTED.[id]
		VALUES (
			@proses,
			@style,
			SYSDATETIME()
		);
	`

	var id int64

	err := r.DB.QueryRowContext(
		ctx,
		query,
		sql.Named("proses", processName),
		sql.Named("style", styleName),
	).Scan(&id)

	if err != nil {
		return models.ProcessStyleRecord{}, err
	}

	if input.CtTotal != nil {
		if err := r.UpsertOperatorCtStylePair(ctx, styleName, processName, *input.CtTotal); err != nil {
			return models.ProcessStyleRecord{}, err
		}
	}

	return r.GetProcessStyleByID(ctx, id)
}

func (r *Repository) UpdateProcessStyle(ctx context.Context, id int64, input models.ProcessStyleRequest) (models.ProcessStyleRecord, error) {
	processName := strings.TrimSpace(input.ProcessName)
	styleName := strings.TrimSpace(input.StyleName)

	existing, err := r.GetProcessStyleByID(ctx, id)
	if err != nil {
		return models.ProcessStyleRecord{}, err
	}

	query := `
		UPDATE [sewingiot].[dbo].[dt_proses_style]
		SET
			[proses] = @proses,
			[style] = @style
		WHERE [id] = @id;
	`

	result, err := r.DB.ExecContext(
		ctx,
		query,
		sql.Named("id", id),
		sql.Named("proses", processName),
		sql.Named("style", styleName),
	)
	if err != nil {
		return models.ProcessStyleRecord{}, err
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return models.ProcessStyleRecord{}, err
	}

	if affected == 0 {
		return models.ProcessStyleRecord{}, ErrProcessStyleNotFound
	}

	oldStyle := strings.TrimSpace(existing.StyleName)
	oldProcess := strings.TrimSpace(existing.ProcessName)
	styleChanged := !strings.EqualFold(oldStyle, styleName) ||
		!strings.EqualFold(oldProcess, processName)

	if styleChanged {
		_ = r.DeleteOperatorCtStylePair(ctx, oldStyle, oldProcess)
	}

	if input.CtTotal != nil {
		if err := r.UpsertOperatorCtStylePair(ctx, styleName, processName, *input.CtTotal); err != nil {
			return models.ProcessStyleRecord{}, err
		}
	} else if styleChanged {
		// Style/proses berubah tanpa CT baru: jangan pindahkan CT lama.
	} else {
		// CT dikosongkan saat edit → hapus CT pair.
		_ = r.DeleteOperatorCtStylePair(ctx, styleName, processName)
	}

	return r.GetProcessStyleByID(ctx, id)
}

func (r *Repository) DeleteProcessStyle(ctx context.Context, id int64) error {
	existing, err := r.GetProcessStyleByID(ctx, id)
	if err != nil {
		return err
	}

	query := `
		DELETE FROM [sewingiot].[dbo].[dt_proses_style]
		WHERE [id] = @id;
	`

	result, err := r.DB.ExecContext(ctx, query, sql.Named("id", id))
	if err != nil {
		return err
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrProcessStyleNotFound
	}

	_ = r.DeleteOperatorCtStylePair(ctx, existing.StyleName, existing.ProcessName)

	return nil
}
