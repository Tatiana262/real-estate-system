package valueobject

import "storage-service-refactor/internal/domain/errorsx"

type AdID struct {
	Source     string
	SourceAdID string
}

func NewAdID(source, sourceAdID string) (AdID, error) {
	if source == "" {
		return AdID{}, errorsx.ErrSourceValidation
	}
	if sourceAdID == "" {
		return AdID{}, errorsx.ErrInvalidAdID
	}
	return AdID{
		Source:     source,
		SourceAdID: sourceAdID,
	}, nil
}

func (id AdID) String() string {
	return id.Source + ":" + id.SourceAdID
}

func IsEqualsAdIds(id1 AdID, id2 AdID) bool{
	if id1.Source == id2.Source && id1.SourceAdID == id2.SourceAdID {
		return true
	}
	return false
}
