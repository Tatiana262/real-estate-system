package entity

import (
	"encoding/json"
	"time"

	"storage-service-refactor/internal/domain/valueobject"

	"github.com/google/uuid"
)

// AdPublication - это одно конкретное объявление (с Куфара или Реалта)
// В базе данных оно размажется по таблицам general_properties + apartments
type AdPublication struct {
	ID             uuid.UUID // Тот самый "id":"18e70d99..." из DTO Питона
	SourceID       valueobject.AdID
	Status         valueobject.Status
	Category       valueobject.Category
	DealType       valueobject.DealType
	Price          valueobject.PriceInfo
	Location       valueobject.Coordinate
	OSMAddress     valueobject.OSMAddress
	SourceListedAt time.Time
	ParsedAt       time.Time
	ArchivedAt     *time.Time
	AdLink         string
	SellerType     valueobject.SellerType
	SellerName     *string
	Embedding []float32

	Attributes      valueobject.CategoryAttributes
	IsBestInCluster bool

	RawPayload json.RawMessage

	CurrentMutation valueobject.MutationType 
	TaskID          uuid.UUID
}

func NewAdPublication(
	id uuid.UUID,
	sourceID valueobject.AdID,
	status valueobject.Status,
	category valueobject.Category,
	dealType valueobject.DealType,
	price valueobject.PriceInfo,
	location valueobject.Coordinate,
	listedAt time.Time,
	parsedAt time.Time,
	adLink string,
	sellerType valueobject.SellerType,
	sellerName *string,
	embedding []float32,
	attributes valueobject.CategoryAttributes,
	rawPayload json.RawMessage,
	taskID          uuid.UUID,
) *AdPublication {
	var archivedAt *time.Time
	if status == valueobject.StatusArchived {
		archivedAt = &parsedAt
	}

	return &AdPublication{
		ID:             id,
		SourceID:       sourceID,
		Status:         status,
		Category:       category,
		DealType:       dealType,
		Price:          price,
		Location:       location,
		SourceListedAt: listedAt,
		ParsedAt:       parsedAt,
		ArchivedAt:     archivedAt,
		AdLink:         adLink,
		SellerType:     sellerType,
		SellerName:     sellerName,
		Embedding:      embedding,
		Attributes:     attributes,
		RawPayload:     rawPayload,

		// Новые поля по умолчанию
		IsBestInCluster: false, // Решит агрегат!
		CurrentMutation: valueobject.MutationNone,
		TaskID: taskID,
	}
}

// RestoreAdPublication восстанавливает публикацию из Базы Данных.
// Сюда передаются ВСЕ поля, включая те, что вычисляются (IsBestInCluster, OSMAddress)
func RestoreAdPublication(
	id uuid.UUID,
	sourceID valueobject.AdID,
	status valueobject.Status,
	category valueobject.Category,
	dealType valueobject.DealType,
	price valueobject.PriceInfo,
	location valueobject.Coordinate,
	osmAddress valueobject.OSMAddress,
	listedAt time.Time,
	parsedAt time.Time,
	archivedAt *time.Time,
	adLink string,
	sellerType valueobject.SellerType,
	sellerName *string,
	embedding []float32,
	attributes valueobject.CategoryAttributes,
	isBestInCluster bool,
	rawPayload json.RawMessage,
) *AdPublication {
	return &AdPublication{
		ID:              id,
		SourceID:        sourceID,
		Status:          status,
		Category:        category,
		DealType:        dealType,
		Price:           price,
		Location:        location,
		OSMAddress:      osmAddress,
		SourceListedAt:  listedAt,
		ParsedAt:        parsedAt,
		ArchivedAt:      archivedAt,
		AdLink:          adLink,
		SellerType:      sellerType,
		SellerName:      sellerName,
		Embedding:       embedding,
		Attributes:      attributes,
		IsBestInCluster: isBestInCluster,
		RawPayload:      rawPayload,

		CurrentMutation: valueobject.MutationNone,
		TaskID: uuid.Nil,
	}
}

func (p *AdPublication) Archive() {
	p.Status = valueobject.StatusArchived
}

func (p *AdPublication) SetOSMAddress(address valueobject.OSMAddress) {
	p.OSMAddress = address
}

func (p *AdPublication) IsComparable() bool {
	return len(p.Embedding) != 0
}


// GetNormalizedTotalPrice возвращает полную цену объекта в USD и BYN.
// Если цена уже "total" - возвращает как есть.
// Если цена "per_m2" - умножает на общую площадь.
// Если площадь неизвестна или цена "per_person" - возвращает как есть (фолбэк).
func (p *AdPublication) GetNormalizedTotalPrice() valueobject.PriceInfo {
	// Если цена уже за весь объект или договорная, ничего не делаем
	if p.Price.Type == valueobject.PriceTypeTotal || p.Price.IsNegotiable() {
		return p.Price
	}

	// Нам нужна общая площадь для умножения
	var areaTotal *float64

	switch attr := p.Attributes.(type) {

	case valueobject.ApartmentAttributes:
		areaTotal = attr.AreaTotal

	case valueobject.HouseAttributes:
		areaTotal = attr.AreaTotal

	case valueobject.CommercialAttributes:
		if attr.AreaTotalMax != nil {
			areaTotal = attr.AreaTotalMax
		} else if attr.AreaTotalMin != nil {
			areaTotal = attr.AreaTotalMin
		}
	case valueobject.GarageAttributes:
		if attr.AreaTotalMax != nil {
			areaTotal = attr.AreaTotalMax
		} else if attr.AreaTotalMin != nil {
			areaTotal = attr.AreaTotalMin
		}

	case valueobject.RoomAttributes: 
		areaTotal = attr.AreaRoom 

	case valueobject.PlotAttributes: 
		areaTotal = attr.AreaPlot
	
	}

	// Если цена за метр, но площадь не указана, возвращаем как есть.
	if areaTotal == nil || *areaTotal <= 0 {
		return p.Price
	}

	// Вычисляем полную цену!
	newUSD := p.Price.USD * (*areaTotal)
	newBYN := p.Price.BYN * (*areaTotal)

	normalizedPrice, _ := valueobject.NewPriceInfo(
		newUSD, 
		newBYN, 
		p.Price.OriginalCurrency, 
		valueobject.PriceTypeTotal, // <--- Меняем тип на TOTAL!
	)

	return normalizedPrice
}