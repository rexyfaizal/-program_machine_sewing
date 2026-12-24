package repository

import (
	"context"
	"database/sql"
	"strings"

	"backend_machine/models"
)

// escapeLike meng-escape karakter wildcard LIKE (% _ [) dengan ESCAPE '\'.
func escapeLike(value string) string {
	r := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`, `[`, `\[`)
	return r.Replace(value)
}

// buildGccSmvListWhere membangun klausa WHERE untuk list Master IE.
// Alias tabel: g = gcc_smv_process, m = master_ie_standar.
// Semua nilai user lewat parameter SQL (tidak digabung ke string query).
func buildGccSmvListWhere(f models.GccSmvListFilter) (string, []any) {
	var conds []string
	var args []any

	if q := strings.TrimSpace(f.Q); q != "" {
		conds = append(conds, `(
	g.wo_no LIKE '%' + @q + '%' ESCAPE '\'
	OR g.style LIKE '%' + @q + '%' ESCAPE '\'
	OR g.nama_proses LIKE '%' + @q + '%' ESCAPE '\'
	OR ISNULL(g.proses_id, '') LIKE '%' + @q + '%' ESCAPE '\'
	OR ISNULL(g.buyer, '') LIKE '%' + @q + '%' ESCAPE '\'
	OR ISNULL(g.item, '') LIKE '%' + @q + '%' ESCAPE '\'
	OR ISNULL(g.mesin, '') LIKE '%' + @q + '%' ESCAPE '\'
)`)
		args = append(args, sql.Named("q", escapeLike(q)))
	}

	if v := strings.TrimSpace(f.Wo); v != "" {
		conds = append(conds, `LTRIM(RTRIM(g.wo_no)) = @f_wo`)
		args = append(args, sql.Named("f_wo", v))
	}
	if v := strings.TrimSpace(f.Style); v != "" {
		conds = append(conds, `g.style LIKE '%' + @f_style + '%' ESCAPE '\'`)
		args = append(args, sql.Named("f_style", escapeLike(v)))
	}
	if v := strings.TrimSpace(f.Buyer); v != "" {
		conds = append(conds, `LTRIM(RTRIM(ISNULL(g.buyer, ''))) = @f_buyer`)
		args = append(args, sql.Named("f_buyer", v))
	}
	if v := strings.TrimSpace(f.Mesin); v != "" {
		conds = append(conds, `LTRIM(RTRIM(ISNULL(g.mesin, ''))) = @f_mesin`)
		args = append(args, sql.Named("f_mesin", v))
	}
	if v := strings.TrimSpace(f.Proses); v != "" {
		conds = append(conds, `g.nama_proses LIKE '%' + @f_proses + '%' ESCAPE '\'`)
		args = append(args, sql.Named("f_proses", escapeLike(v)))
	}

	switch strings.ToLower(strings.TrimSpace(f.Status)) {
	case "empty":
		conds = append(conds, `(m.standar IS NULL OR m.targetan IS NULL)`)
	case "filled":
		conds = append(conds, `(m.standar IS NOT NULL AND m.targetan IS NOT NULL)`)
	}

	if len(conds) == 0 {
		return "", args
	}
	return "WHERE " + strings.Join(conds, "\n  AND "), args
}

// GetGccSmvFilterOptions = daftar nilai unik untuk dropdown filter.
// Kalau wo diisi, daftar Style dan Mesin dipersempit ke WO tersebut.
func (r *Repository) GetGccSmvFilterOptions(ctx context.Context, wo string) (models.GccSmvFilterOptions, error) {
	out := models.GccSmvFilterOptions{Status: "ok"}

	if err := r.EnsureGccSmvProcessSchema(ctx); err != nil {
		return out, err
	}

	wo = strings.TrimSpace(wo)

	readList := func(query string, args ...any) ([]string, error) {
		rows, err := r.DB.QueryContext(ctx, query, args...)
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		list := make([]string, 0, 64)
		for rows.Next() {
			var s string
			if err := rows.Scan(&s); err != nil {
				return nil, err
			}
			list = append(list, s)
		}
		return list, rows.Err()
	}

	var err error

	if out.Wos, err = readList(`
SELECT DISTINCT LTRIM(RTRIM(wo_no))
FROM dbo.gcc_smv_process
WHERE LTRIM(RTRIM(ISNULL(wo_no, ''))) <> ''
ORDER BY 1 DESC;`); err != nil {
		return out, err
	}

	if out.Buyers, err = readList(`
SELECT DISTINCT LTRIM(RTRIM(buyer))
FROM dbo.gcc_smv_process
WHERE LTRIM(RTRIM(ISNULL(buyer, ''))) <> ''
ORDER BY 1;`); err != nil {
		return out, err
	}

	if out.Mesins, err = readList(`
SELECT DISTINCT LTRIM(RTRIM(mesin))
FROM dbo.gcc_smv_process
WHERE LTRIM(RTRIM(ISNULL(mesin, ''))) <> ''
  AND (@wo = '' OR LTRIM(RTRIM(wo_no)) = @wo)
ORDER BY 1;`, sql.Named("wo", wo)); err != nil {
		return out, err
	}

	if out.Styles, err = readList(`
SELECT DISTINCT LTRIM(RTRIM(style))
FROM dbo.gcc_smv_process
WHERE LTRIM(RTRIM(ISNULL(style, ''))) <> ''
  AND (@wo = '' OR LTRIM(RTRIM(wo_no)) = @wo)
ORDER BY 1;`, sql.Named("wo", wo)); err != nil {
		return out, err
	}

	return out, nil
}
