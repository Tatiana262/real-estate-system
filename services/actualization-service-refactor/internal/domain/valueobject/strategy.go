package valueobject

import "actualization-service-refactor/internal/domain/errorsx"

// Strategy определяет тип парсинга
type Strategy string

const (
	StrategySearchNew       Strategy = "SEARCH_NEW"
	StrategyActualizeActive Strategy = "ACTUALIZE_ACTIVE"
	StrategyActualizeArch   Strategy = "ACTUALIZE_ARCHIVED"
	StrategyActualizeOne    Strategy = "ACTUALIZE_ONE"
)

// NewStrategy проверяет, существует ли такая стратегия
func NewStrategy(code string) (Strategy, error) {
	s := Strategy(code)
	if !s.isValid() {
		return "", errorsx.ErrUnknownStrategy
	}
	return s, nil
}

func (s Strategy) isValid() bool {
	switch s {
	case StrategySearchNew, StrategyActualizeActive, StrategyActualizeArch:
		return true
	}
	return false
}

func (s Strategy) String() string {
	return string(s)
}