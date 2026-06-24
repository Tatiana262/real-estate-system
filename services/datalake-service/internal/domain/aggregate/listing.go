package aggregate

import (
	"time"

	"datalake-service/internal/domain/entity"
	"datalake-service/internal/domain/valueobject"
)

type Listing struct {
	id            valueobject.AdID
	latestVersion *entity.ListingVersion
	isNewVersion bool 
}

func NewListing(id valueobject.AdID) *Listing {
	return &Listing{ id: id, latestVersion: nil, isNewVersion: false }
}

func RestoreListing(id valueobject.AdID, latestVersion *entity.ListingVersion) *Listing {
	return &Listing{
		id:            id,
		latestVersion: latestVersion,
		isNewVersion:  false,
	}
}

func (l *Listing) ID() valueobject.AdID { return l.id }
func (l *Listing) LatestVersion() *entity.ListingVersion { return l.latestVersion }
func (l *Listing) IsNewVersion() bool { return l.isNewVersion }

func (l *Listing) DefineProcessingStrategy(category string, parsedAt time.Time, incomingData valueobject.RawData, status valueobject.Status) valueobject.ProcessingStrategy {
	// Если истории нет вообще (Абсолютно новое объявление)
	if l.latestVersion == nil {
		newVer := entity.NewListingVersion(l.id, category, incomingData, status)
		l.latestVersion = newVer 
		l.isNewVersion = true
		return valueobject.StrategyFullRecompute
	}

	// Вычисляем хэши пришедших данных
	newContentHash := incomingData.CalculateContentHash(entity.NoiseFields) 
	newSemanticHash := incomingData.CalculateSemanticHash(entity.SemanticFields)

	// Пинг: вообще ничего не изменилось
	if l.latestVersion.ContentHash() == newContentHash && !l.latestVersion.Status().IsChangedTo(status) {
		l.latestVersion.Ping(parsedAt, incomingData)
		return valueobject.StrategySkip
	}

	// Изменения есть. Новая версия
	newVer := entity.NewListingVersion(l.id, category, incomingData, status)

	// Определяем стратегию для ML
	strategy := valueobject.StrategyAttributesOnly
	if l.latestVersion.SemanticHash() != newSemanticHash {
		strategy = valueobject.StrategyFullRecompute
	}

	l.latestVersion = newVer // Агрегат обновил свою последнюю версию
	l.isNewVersion = true
	
	return strategy
}


// RecordStatusChange обрабатывает "легкие" сообщения,
// где нет полезной нагрузки (payload == null), а есть только факт изменения статуса
func (l *Listing) RecordStatusChange(parsedAt time.Time, newStatus valueobject.Status) valueobject.ProcessingStrategy {
	
	// Если мы вообще никогда не видели это объявление, но нам пришел сигнал "Оно в архиве".
	if l.latestVersion == nil {
		return valueobject.StrategyDrop 
	}

	// Если статус на самом деле не изменился (Link checker просто пинганул архивное объявление)
	if l.latestVersion.Status() == newStatus {
		l.latestVersion.Ping(parsedAt, l.latestVersion.RawData())
		return valueobject.StrategySkip
	}

	// 3. Статус изменился (например, active -> archived)!
	// Мы создаем новую версию в истории Datalake. 
	// Мы берем сырые данные от старой версии, чтобы не потерять их в БД!
	newVer := entity.NewListingVersion(
		l.id, 
		l.latestVersion.Category(), 
		l.latestVersion.RawData(), 
		newStatus,               
	)

	l.latestVersion = newVer
	l.isNewVersion = true
	
	// В ML-сервис (Storage-service) уйдет сигнал обновить только атрибуты (статус),
	// пересчитывать эмбеддинги для архивации не нужно!
	return valueobject.StrategyAttributesOnly 
}