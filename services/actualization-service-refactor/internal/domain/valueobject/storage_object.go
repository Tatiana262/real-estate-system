package valueobject


type StorageObject struct {
	ID     string
	Link   string
	Source Source
}

func NewStorageObject(id, link, source string) (StorageObject, error) {
	src, err := NewSource(source)
	if err != nil {
		return StorageObject{}, nil
	}
	return StorageObject{
		ID:     id,
		Link:   link,
		Source: src,
	}, nil
}
