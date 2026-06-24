package valueobject

import (
	"math"
	"storage-service-refactor/internal/domain/errorsx"
)

const priceEpsilon = 0.01

type PriceInfo struct {
	USD              float64
	BYN              float64
	OriginalCurrency string
	Type             PriceType
}

func NewPriceInfo(usd float64, byn float64, originalCurrency string, pType PriceType) (PriceInfo, error) {
	if usd < 0 || byn < 0 {
		return PriceInfo{}, errorsx.ErrNegativeAmount
	}
	
	if originalCurrency != "" && originalCurrency != "USD" && originalCurrency != "BYN" && originalCurrency != "EUR" {
		return PriceInfo{}, errorsx.ErrCurrencyValidation
	}

	return PriceInfo{
		USD:              usd,
		BYN:              byn,
		OriginalCurrency: originalCurrency,
		Type:             pType,
	}, nil
}

// IsNegotiable - цена договорная, только если ОБЕ валюты равны 0
func (p PriceInfo) IsNegotiable() bool {
	return p.USD < priceEpsilon && p.BYN < priceEpsilon
}

// Equals сравнивает цены
func (p PriceInfo) Equals(other PriceInfo) bool {
	// 1. Если обе договорные - они равны
	if p.IsNegotiable() && other.IsNegotiable() {
		return true 
	}
	
	// 2. Если одна договорная, а другая нет - они не равны
	if p.IsNegotiable() != other.IsNegotiable() {
		return false
	}
	
	// 3. Если у обоих есть USD - сравниваем по USD
	if p.USD > priceEpsilon && other.USD > priceEpsilon {
		return math.Abs(p.USD-other.USD) < priceEpsilon
	}

	// 4. Резервный вариант: если у кого-то USD нет, сравниваем по BYN
	return math.Abs(p.BYN-other.BYN) < priceEpsilon
}

// IsLessThan - выбор лучшей цены
func (p PriceInfo) IsLessThan(other PriceInfo) bool {
	// 1. Проверка договорных цен
	if p.IsNegotiable() {
		return false // Договорная цена никогда не "меньше" реальной
	}
	if other.IsNegotiable() {
		return true // Любая реальная цена лучше договорной
	}

	// 2. Если у обоих заполнен USD - сравниваем по USD (основной сценарий)
	if p.USD > priceEpsilon && other.USD > priceEpsilon {
		return (other.USD - p.USD) > priceEpsilon
	}

	// 3. РЕЗЕРВНЫЙ СЦЕНАРИЙ (Для отелей в BYN): 
	// Если у кого-то из них USD равен 0 (но BYN > 0), сравниваем по BYN!
	return (other.BYN - p.BYN) > priceEpsilon
}