package valueobject

import (
	"time"

	"kufar-parser-service-refactor/internal/domain/errorsx"
)

type LinkInfo struct {
	ListedAt time.Time
	AdID     int64
	IsVIP    bool
}

func NewLinkInfo(listedAt time.Time, id int64, isVIP bool) (LinkInfo, error) {
	switch {
	case listedAt.IsZero():
		return LinkInfo{}, errorsx.ErrLinkInfoListedAtValidation
	case id <= 0:
		return LinkInfo{}, errorsx.ErrLinkInfoAdIdValidation
	}
	return LinkInfo{
		ListedAt: listedAt,
		AdID:     id,
		IsVIP: isVIP,
	}, nil
}
