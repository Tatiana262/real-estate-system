package aggregate

import (
	"time"

	"storage-service-refactor/internal/domain/entity"
	"storage-service-refactor/internal/domain/valueobject"

	"github.com/google/uuid"
)

// PropertyCluster - Корень агрегации (соответствует master_objects)
type PropertyCluster struct {
	ID        uuid.UUID
	BestPrice valueobject.PriceInfo
	CreatedAt time.Time
	UpdatedAt time.Time

	// Publications - все дубликаты этого объекта (general_properties).
	// Ключ - строковое представление SourceID (например, "kufar:12345")
	publications map[valueobject.AdID]*entity.AdPublication

	// Флаги для Use Case, чтобы он знал, что делать с БД
	// isNewCluster bool
	priceChanged bool
}


// NewPropertyCluster создает АБСОЛЮТНО НОВЫЙ кластер на основе первой публикации
func NewPropertyCluster() *PropertyCluster {
	now := time.Now().UTC()
	cluster := &PropertyCluster{
		ID:           uuid.New(), // Генерируем UUID для нового master_object
		CreatedAt:    now,
		UpdatedAt:    now,
		publications: make(map[valueobject.AdID]*entity.AdPublication),
		// isNewCluster: true,
		// priceChanged: true, // При создании кластера цена появляется впервые, история нужна
	}

	// cluster.publications[firstPub.SourceID] = firstPub
	// cluster.BestPrice = firstPub.Price

	return cluster
}

// RestorePropertyCluster восстанавливает существующий кластер из Базы Данных
func RestorePropertyCluster(
	id uuid.UUID,
	bestPrice valueobject.PriceInfo,
	createdAt, updatedAt time.Time,
	pubs []*entity.AdPublication,
) *PropertyCluster {
	cluster := &PropertyCluster{
		ID:           id,
		BestPrice:    bestPrice,
		CreatedAt:    createdAt,
		UpdatedAt:    updatedAt,
		publications: make(map[valueobject.AdID]*entity.AdPublication),
		// isNewCluster: false,
		priceChanged: false,
	}

	for _, pub := range pubs {
		cluster.publications[pub.SourceID] = pub
	}

	return cluster
}

// UpsertPublication - главный метод. Он добавляет новый дубликат
// или обновляет старый, а затем пересчитывает лучшую цену.
func (c *PropertyCluster) UpsertPublication(newPub *entity.AdPublication) {
	c.UpdatedAt = time.Now().UTC()

	if oldPub, exists := c.publications[newPub.SourceID]; exists {
		newPub.CurrentMutation = valueobject.MutationUpdate
		// Если объявление БЫЛО в архиве, и ОСТАЕТСЯ в архиве
		if oldPub.Status == valueobject.StatusArchived && newPub.Status == valueobject.StatusArchived {
			// Сохраняем оригинальную (старую) дату архивации!
			newPub.ArchivedAt = oldPub.ArchivedAt
		}

		// Если объявление БЫЛО в архиве, а СТАЛО активным (разархивация)
		if oldPub.Status == valueobject.StatusArchived && newPub.Status == valueobject.StatusActive {
			newPub.ArchivedAt = nil // Сбрасываем дату!
		}

		newPub.ID = oldPub.ID
	} else {
		newPub.CurrentMutation = valueobject.MutationNew
	}

	// 1. Добавляем или перезаписываем публикацию
	// (Если она уже была, мы просто заменяем старый объект новым)
	c.publications[newPub.SourceID] = newPub

	// 2. Запускаем пересчет мастер-цены
	c.recalculateBestPrice()
}


// func (c *PropertyCluster) recalculateBestPrice() {
// 	var bestActivePub *entity.AdPublication
// 	var bestArchivedPub *entity.AdPublication // Резервный победитель

// 	for _, pub := range c.publications {
// 		pub.IsBestInCluster = false
// 		if pub.Status == valueobject.StatusActive {
// 			if bestActivePub == nil {
// 				bestActivePub = pub
// 			} else if pub.Price.IsLessThan(bestActivePub.Price) {
// 				bestActivePub = pub
// 			} else if pub.Price.Equals(bestActivePub.Price) {
// 				if pub.ParsedAt.After(bestActivePub.ParsedAt) {
// 					bestActivePub = pub
// 				}
// 			}
// 		} else {
// 			if bestArchivedPub == nil {
// 				bestArchivedPub = pub
// 			} else if pub.ParsedAt.After(bestArchivedPub.ParsedAt) {
// 				bestArchivedPub = pub
// 			}
// 		}
// 	}

// 	// 1. Выбираем победителя: если есть активный - он победил. Иначе - победил архивный.
// 	var finalBestPub *entity.AdPublication
// 	if bestActivePub != nil {
// 		finalBestPub = bestActivePub
// 	} else if bestArchivedPub != nil {
// 		finalBestPub = bestArchivedPub
// 	}

// 	// 2. Если кластер вообще пуст (аномалия), выходим
// 	if finalBestPub == nil {
// 		return
// 	}

// 	// 3. Назначаем победителя!
// 	finalBestPub.IsBestInCluster = true

// 	// 4. Пересчитываем цену кластера (Только если победитель АКТИВЕН)
// 	// Для полностью проданных кластеров цена "замораживается"
// 	if finalBestPub.Status == valueobject.StatusActive {
// 		if !c.BestPrice.Equals(finalBestPub.Price) {
// 			c.BestPrice = finalBestPub.Price
// 			c.priceChanged = true 
// 		}
// 	}
// }


func (c *PropertyCluster) recalculateBestPrice() {
	var bestActivePub *entity.AdPublication
	var bestArchivedPub *entity.AdPublication 

	for _, pub := range c.publications {
		pub.IsBestInCluster = false

		if pub.Status == valueobject.StatusActive {
			if bestActivePub == nil {
				bestActivePub = pub
			} else {
				// ВЫЧИСЛЯЕМ ЦЕНЫ БЕЗОПАСНО (Здесь оба указателя гарантированно не nil!)
				pubNormPrice := pub.GetNormalizedTotalPrice()
				bestNormPrice := bestActivePub.GetNormalizedTotalPrice()

				if pubNormPrice.IsLessThan(bestNormPrice) {
					bestActivePub = pub
				} else if pubNormPrice.Equals(bestNormPrice) {
					if pub.ParsedAt.After(bestActivePub.ParsedAt) {
						bestActivePub = pub
					}
				}
			}
		} else {
			if bestArchivedPub == nil {
				bestArchivedPub = pub
			} else if pub.ParsedAt.After(bestArchivedPub.ParsedAt) {
				bestArchivedPub = pub
			}
		}
	}

	// 1. Выбираем победителя
	var finalBestPub *entity.AdPublication
	if bestActivePub != nil {
		finalBestPub = bestActivePub
	} else if bestArchivedPub != nil {
		finalBestPub = bestArchivedPub
	}

	if finalBestPub == nil {
		return
	}

	// 3. Назначаем победителя!
	finalBestPub.IsBestInCluster = true

	// 4. Пересчитываем цену кластера
	if finalBestPub.Status == valueobject.StatusActive {
		finalNormPrice := finalBestPub.GetNormalizedTotalPrice()

		// Сравниваем нормализованную цену с тем, что хранилось в агрегате
		if !c.BestPrice.Equals(finalNormPrice) {
			c.BestPrice = finalNormPrice 
			c.priceChanged = true 
		}
	}
}



// HasPriceChanged возвращает true, если UseCase должен сделать INSERT в price_history
func (c *PropertyCluster) HasPriceChanged() bool {
	return c.priceChanged
}

// DuplicatesCount возвращает количество уникальных объявлений в кластере
func (c *PropertyCluster) DuplicatesCount() int {
	return len(c.publications)
}

// GetPublications отдает список для сохранения в general_properties
func (c *PropertyCluster) GetPublications() []*entity.AdPublication {
	list := make([]*entity.AdPublication, 0, len(c.publications))
	for _, pub := range c.publications {
		list = append(list, pub)
	}
	return list
}

// func (c *PropertyCluster) GetReferencePublication() *entity.AdPublication {
// 	// Сначала пытаемся найти активную
// 	for _, pub := range c.publications {
// 		if pub.Status == valueobject.StatusActive && len(pub.Embedding) > 0 {
// 			return pub
// 		}
// 	}
	
// 	// Если активных нет, берем любую (первую попавшуюся в мапе)
// 	for _, pub := range c.publications {
// 		if len(pub.Embedding) > 0 { return pub }
// 	}

// 	// Иначе просто любую
// 	for _, pub := range c.publications { return pub }

// 	// Защита от пустых кластеров
// 	return nil
// }

// GetReferencePublicationFor возвращает лучшую публикацию для сравнения,
// учитывая статус активности, наличие вектора (IsComparable) и совпадение источника.
func (c *PropertyCluster) GetReferencePublicationFor(source string) *entity.AdPublication {
	if len(c.publications) == 0 {
		return nil
	}

	// Приоритет 1: АКТИВНАЯ, из того же ИСТОЧНИКА и С ВЕКТОРОМ (Абсолютный идеал)
	for _, pub := range c.publications {
		if pub.Status == valueobject.StatusActive && pub.SourceID.Source == source && pub.IsComparable() {
			return pub
		}
	}

	// Приоритет 2: Любая АКТИВНАЯ публикация С ВЕКТОРОМ (Важно для косинусного поиска!)
	for _, pub := range c.publications {
		if pub.Status == valueobject.StatusActive && pub.IsComparable() {
			return pub
		}
	}

	// Приоритет 3: АКТИВНАЯ из того же ИСТОЧНИКА (Но без вектора, для обычной сверки атрибутов)
	for _, pub := range c.publications {
		if pub.Status == valueobject.StatusActive && pub.SourceID.Source == source {
			return pub
		}
	}

	// Приоритет 4: Просто любая АКТИВНАЯ публикация
	for _, pub := range c.publications {
		if pub.Status == valueobject.StatusActive {
			return pub
		}
	}

	// Приоритет 5: Фолбэк (крайний случай)
	for _, pub := range c.publications {
		return pub
	}

	return nil
}

func (c *PropertyCluster) HasPublication(adId valueobject.AdID) bool {
	for id := range c.publications {
		if valueobject.IsEqualsAdIds(id, adId) {
			return true
		}
	}
	return false
}
