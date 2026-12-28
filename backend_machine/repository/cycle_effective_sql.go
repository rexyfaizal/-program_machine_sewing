package repository

import "fmt"

// Siklus rusak = ProcTime tercatat jauh lebih besar dari waktu mesin benar-benar
// menyala (Record_RunTime) selama siklus. Biasanya mesin dimatikan di tengah siklus,
// lalu controller menghitung ProcTime sebagai selisih jam mulai -> jam selesai
// (masa mati ikut terhitung).
//
// Waktu efektif siklus = irisan jendela [StartTime, StartTime + ProcTime]
// dengan sesi nyala Record_RunTime. Kalau tidak ada sesi Record_RunTime yang beririsan
// sama sekali, ProcTime dipakai apa adanya (data sesi dianggap tidak tersedia).
const badCycleThresholdSec = 60

// cycleEffectiveApplySQL dipasang setelah src0 (butuh kolom StartDT, ProcTimeBig)
// dan parameter @machine_uuid. Kolom hasil: cyc.EndDT, eff.N, eff.EffSec.
// Record_RunTime di-seek lewat PK (UUID, StartTime).
const cycleEffectiveApplySQL = `
OUTER APPLY (
    SELECT DATEADD(SECOND,
        CAST(CASE WHEN src0.ProcTimeBig > 0 AND src0.ProcTimeBig < 2000000000
                  THEN src0.ProcTimeBig ELSE 0 END AS int),
        src0.StartDT) AS EndDT
) cyc
OUTER APPLY (
    SELECT
        COUNT(1) AS N,
        CAST(ISNULL(SUM(DATEDIFF(SECOND, ov.s, ov.e)), 0) AS bigint) AS EffSec
    FROM dbo.Record_RunTime rt
    CROSS APPLY (
        SELECT
            CASE WHEN rt.StartTime > src0.StartDT THEN rt.StartTime ELSE src0.StartDT END AS s,
            CASE WHEN COALESCE(rt.ShutTime, SYSDATETIME()) < cyc.EndDT
                 THEN COALESCE(rt.ShutTime, SYSDATETIME()) ELSE cyc.EndDT END AS e
    ) ov
    WHERE rt.UUID = CAST(@machine_uuid AS varchar(50))
      AND rt.StartTime < cyc.EndDT
      AND COALESCE(rt.ShutTime, SYSDATETIME()) > src0.StartDT
) eff`

// Waktu efektif siklus (detik), maksimal = ProcTime tercatat.
const cycleEffSecExprSQL = `CASE
        WHEN eff.N > 0 THEN
            CASE WHEN eff.EffSec > ISNULL(src0.ProcTimeBig, 0)
                 THEN ISNULL(src0.ProcTimeBig, 0) ELSE eff.EffSec END
        ELSE ISNULL(src0.ProcTimeBig, 0)
    END`

// 1 = siklus rusak (mesin mati di tengah siklus lebih dari badCycleThresholdSec).
var cycleBadExprSQL = fmt.Sprintf(`CASE
        WHEN eff.N > 0 AND ISNULL(src0.ProcTimeBig, 0) - eff.EffSec > %d THEN 1 ELSE 0
    END`, badCycleThresholdSec)
