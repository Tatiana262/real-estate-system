package valueobject

type Progress struct {
	Expected int
	New      int
	Updated  int
	Pinged   int
	Errors   int
}

// NewProgress создает начальный прогресс
func NewProgress(expected int) Progress {
	return Progress{Expected: expected}
}
