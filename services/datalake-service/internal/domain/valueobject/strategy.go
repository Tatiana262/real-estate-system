package valueobject

import "datalake-service/internal/domain/errorsx"

type ProcessingStrategy string

const (
	StrategyFullRecompute  ProcessingStrategy = "FULL_RECOMPUTE"
	StrategyAttributesOnly ProcessingStrategy = "ATTRIBUTES_ONLY"
	StrategySkip           ProcessingStrategy = "SKIP"
	StrategyDrop           ProcessingStrategy = "DROP"
)

func NewProcessingStrategy(s string) (ProcessingStrategy, error) {
	strategy := ProcessingStrategy(s)
	if !strategy.isValid() {
		return "", errorsx.ErrStrategyValidation // Не забудьте добавить эту ошибку в errorsx
	}
	return strategy, nil
}

func (s ProcessingStrategy) isValid() bool {
	switch s {
	case StrategyFullRecompute, StrategyAttributesOnly, StrategySkip, StrategyDrop:
		return true
	}
	return false
}

// Удобный метод для вывода строки (например, для JSON или логов)
func (s ProcessingStrategy) String() string {
	return string(s)
}