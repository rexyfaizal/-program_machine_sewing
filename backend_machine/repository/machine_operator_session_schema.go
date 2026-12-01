package repository

import "context"

// EnsureMachineOperatorSessionSchema memastikan kolom wo_no ada di session login.
func (r *Repository) EnsureMachineOperatorSessionSchema(ctx context.Context) error {
	query := `
IF OBJECT_ID('dbo.machine_operator_sessions', 'U') IS NOT NULL
   AND COL_LENGTH('dbo.machine_operator_sessions', 'wo_no') IS NULL
BEGIN
	ALTER TABLE dbo.machine_operator_sessions ADD wo_no NVARCHAR(50) NULL;
END;

IF OBJECT_ID('dbo.machine_operator_sessions', 'U') IS NOT NULL
   AND COL_LENGTH('dbo.machine_operator_sessions', 'wo_no') IS NOT NULL
BEGIN
	UPDATE dbo.machine_operator_sessions SET wo_no = N'' WHERE wo_no IS NULL;
END;
`
	_, err := r.DB.ExecContext(ctx, query)
	return err
}
