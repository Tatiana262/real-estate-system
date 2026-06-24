package valueobject

import (
	"actualization-service-refactor/internal/domain/errorsx"
	"strings"
)

// Target инкапсулирует данные о том, ЧТО и ГДЕ мы парсим
type Target struct {
	source   Source
	category string
	location string
}

func NewTarget(source, category, location string) (Target, error) {
	s := strings.TrimSpace(source)
	c := strings.TrimSpace(category)
	l := strings.TrimSpace(location)

	if s == "" || c == "" || l == "" {
		return Target{}, errorsx.ErrEmptyTargetFields
	}

	src, err := NewSource(s)
	if !src.isValid() {
		return Target{}, err
	}

	return Target{
		source:   src,
		category: c,
		location: l,
	}, nil
}

// Геттеры нужны, так как поля приватные (чтобы их нельзя было изменить в обход конструктора)
func (t Target) Source() string   { return t.source.String() }
func (t Target) Category() string { return t.category }
func (t Target) Location() string { return t.location }