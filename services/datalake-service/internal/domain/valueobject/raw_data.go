package valueobject

import (
	"crypto/sha256"
	"datalake-service/internal/domain/errorsx"
	"encoding/hex"
	"encoding/json"
)


type RawData struct {
	payload map[string]any
}

func NewRawData(data map[string]any) (RawData, error) {
	if data == nil {
		return RawData{}, errorsx.ErrEmptyRawData
	}
	return RawData{payload: data}, nil
}

func (r RawData) GetPayload() map[string]any {
	return r.payload
}

// Хэш для контента (без шума)
func (r RawData) CalculateContentHash(noiseFields []string) string {
	clean := make(map[string]any)
	for k, v := range r.payload {
		clean[k] = v
	}
	for _, f := range noiseFields {
		delete(clean, f)
	}
	return hashMap(clean)
}

// Хэш для семантики (только ядерные поля)
func (r RawData) CalculateSemanticHash(semanticFields []string) string {
	semantic := make(map[string]any)
	for _, field := range semanticFields {
		if val, ok := r.payload[field]; ok {
			semantic[field] = val
		}
	}
	return hashMap(semantic)
}

func hashMap(m map[string]any) string {
	bytes, err := json.Marshal(m)
	if err != nil {
		return ""
	}
	hash := sha256.Sum256(bytes)
	return hex.EncodeToString(hash[:])
}