package repository

import (
	"context"
	"fmt"
)

// EnsureMachineOperatorSessionSchema memastikan kolom wo_no ada di session login.
// Dipisah per langkah agar SQL Server tidak gagal compile batch ADD+UPDATE.
func (r *Repository) EnsureMachineOperatorSessionSchema(ctx context.Context) error {
	steps := []string{
		`
IF OBJECT_ID('dbo.machine_operator_sessions', 'U') IS NOT NULL
   AND COL_LENGTH('dbo.machine_operator_sessions', 'wo_no') IS NULL
BEGIN
	ALTER TABLE dbo.machine_operator_sessions ADD wo_no NVARCHAR(50) NULL;
END;
`,
		`
IF OBJECT_ID('dbo.machine_operator_sessions', 'U') IS NOT NULL
   AND COL_LENGTH('dbo.machine_operator_sessions', 'wo_no') IS NOT NULL
BEGIN
	UPDATE dbo.machine_operator_sessions SET wo_no = N'' WHERE wo_no IS NULL;
END;
`,
	}

	for i, step := range steps {
		if _, err := r.DB.ExecContext(ctx, step); err != nil {
			return fmt.Errorf("ensure machine_operator_sessions.wo_no step %d: %w", i+1, err)
		}
	}
	return nil
}
