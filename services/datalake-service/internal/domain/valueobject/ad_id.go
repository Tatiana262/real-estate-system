package valueobject

import "datalake-service/internal/domain/errorsx"

type AdID struct {
	Source     Source
	SourceAdID string
}

func NewAdID(source, sourceAdID string) (AdID, error) {
	src, err := NewSource(source)
	if err != nil {
		return AdID{}, err
	}
	if sourceAdID == "" {
		return AdID{}, errorsx.ErrInvalidAdID
	}
	return AdID{
		Source:     src,
		SourceAdID: sourceAdID,
	}, nil
}

func (id AdID) String() string {
	return id.Source.String() + ":" + id.SourceAdID
}