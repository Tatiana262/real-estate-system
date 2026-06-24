package valueobject

import "kufar-parser-service-refactor/internal/domain/errorsx"

type TaskReport struct {
	NewLinksFound     int
}

func NewTaskReport(links int) (TaskReport, error) {
	switch {
	case links < 0:
		return TaskReport{}, errorsx.ErrReportNewLinksFoundValidation
	}
	return TaskReport{
		NewLinksFound:     links,
	}, nil
}
