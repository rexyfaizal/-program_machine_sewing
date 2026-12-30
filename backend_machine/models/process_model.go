package models

type ProcessCycle struct {
	No             int     `json:"no"`
	FileName       string  `json:"fileName"`
	StartTime      string  `json:"startTime"`
	EndTime        string  `json:"endTime"`
	ProcSec        int64   `json:"procSec"`
	ProcTime       string  `json:"procTime"`
	ProcCounts     int64   `json:"procCounts"`
	OutputPerCycle float64 `json:"outputPerCycle"` // dari Master IE (fallback 1)
	Output         float64 `json:"output"`         // ProcCounts x OutputPerCycle
	EndStitch      int64   `json:"endStitch"`
	FileStitches   int64   `json:"fileStitches"`
	NodeDistance   int64   `json:"nodeDistance"`
	Status         string  `json:"status"`
	AbnormalReason string  `json:"abnormalReason"`
	SPM            float64 `json:"spm"`
	EffectiveSec   int64    `json:"effectiveSec"`  // waktu efektif (dipotong waktu mesin mati)
	EffectiveTime  string   `json:"effectiveTime"`
	Damaged        bool     `json:"damaged"` // siklus rusak
	Standar        *float64 `json:"standar"` // Standart Time Sewing (detik); null jika belum diisi
	Rumus1         *float64 `json:"rumus1"`  // Proc efektif ÷ Standar; null jika tidak ikut utilisasi
}

type ProcessGroup struct {
	FileName     string  `json:"fileName"`
	Output       int64   `json:"output"`
	Cycles       int64   `json:"cycles"`
	Complete     int64   `json:"complete"`
	Incomplete   int64   `json:"incomplete"`
	ProcSec      int64   `json:"procSec"`
	ProcTime     string  `json:"procTime"`
	AvgCycle     float64 `json:"avgCycle"`
	MaxCycle     int64   `json:"maxCycle"`
	FirstProcess string  `json:"firstProcess"`
	LastProcess  string  `json:"lastProcess"`
}

type HourBar struct {
	Hour     string `json:"hour"`
	ProcSec  int64  `json:"procSec"`
	ProcTime string `json:"procTime"`
	Output   int64  `json:"output"`
	Cycles   int64  `json:"cycles"`
}

// BadCycleOffPeriod = rentang waktu mesin mati di dalam siklus rusak.
type BadCycleOffPeriod struct {
	Start string `json:"start"`
	End   string `json:"end"`
	Sec   int64  `json:"sec"`
	Text  string `json:"text"`
}

// BadCycle = siklus yang ProcTime-nya jauh lebih besar dari waktu mesin menyala.
type BadCycle struct {
	FileName      string              `json:"fileName"`
	StartTime     string              `json:"startTime"`
	EndTime       string              `json:"endTime"`
	RecordedSec   int64               `json:"recordedSec"`
	RecordedText  string              `json:"recordedText"`
	EffectiveSec  int64               `json:"effectiveSec"`
	EffectiveText string              `json:"effectiveText"`
	OffSec        int64               `json:"offSec"`
	OffText       string              `json:"offText"`
	OffPeriods    []BadCycleOffPeriod `json:"offPeriods"`
	ProcCounts    int64               `json:"procCounts"`
	EndStitch     int64               `json:"endStitch"`
	FileStitches  int64               `json:"fileStitches"`
	StopInterval  *float64            `json:"stopInterval,omitempty"`
	ProcTimeStop  *float64            `json:"procTimeWithStop,omitempty"`
	Reason        string              `json:"reason"`
}
