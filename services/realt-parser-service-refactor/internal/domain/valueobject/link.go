package valueobject

import (
	"time"

	"realt-parser-service-refactor/internal/domain/errorsx"
)

type LinkInfo struct {
	ListedAt time.Time
	AdID     int64
	AdURL    string  
}

func NewLinkInfo(listedAt time.Time, id int64, url string) (LinkInfo, error) {
	switch {
	case listedAt.IsZero():
		return LinkInfo{}, errorsx.ErrLinkInfoListedAtValidation
	case id <= 0:
		return LinkInfo{}, errorsx.ErrLinkInfoAdIdValidation
	case url == "":
		return LinkInfo{}, errorsx.ErrLinkInfoUrlValidation
	}
	return LinkInfo{
		ListedAt: listedAt,
		AdID:     id,
		AdURL:    url,
	}, nil
}
