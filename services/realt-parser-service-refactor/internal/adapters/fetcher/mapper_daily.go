package fetcher

import (
	"encoding/json"
	"fmt"
	"realt-parser-service-refactor/internal/service/outgoingport"
	"strings"
	"time"
)

// Вспомогательные структуры для парсинга Apollo
type objectsAdvertisementView struct {
	Category     int             `json:"category"`
	IdentityInfo *reference       `json:"identityInfo"`
	LocationInfo *apolloLocation  `json:"locationInfo"`
	Sources      *apolloSources   `json:"sources"`
	ObjectParams *apolloParams    `json:"objectParams"`
	TextData     *apolloText      `json:"textData"`
	Statuses	 *apolloStatuses	 `json:"statuses"`
	ContactInfo  *apolloContact   `json:"contactInfo"`
    Facilities	 *apolloFacilities `json:"facilities"`
	Rules		 *apolloRules	  `json:"rules"`
	Parking      *apolloParking    `json:"parking"`
	SeoNew		 *apolloSeoNew		`json:"seoNew"`
}


type reference struct {
	Ref string `json:"__ref"`
}

type apolloLocation struct {
	StateRegionUuid	  *string    `json:"stateRegionUuid"`
	Address           string    `json:"address"`
	TownType		  *int8		`json:"townType"`
	TownName          *string    `json:"townName"`
	StreetName 		  *string   `json:"streetName"`
	HouseNumber		  *int		`json:"houseNumber"`
	StateRegionName   *string    `json:"stateRegionName"`
	StateDistrictName *string    `json:"stateDistrictName"`
	BuildingNumber	*string 	`json:"buildingNumber"`
	Coordinates 	[]float64 	`json:"location"`
	TownUuid	*string	`json:"townUuid"`
	StreetUuid *string        `json:"streetUuid"`
	MetroStationName *string `json:"metroStationName"`
	MetroTimeType   *int8 `json:"metroTimeType"`   // Тип пути: "пешком" или "на транспорте"
	MetroTime   *int8   `json:"metroTime"`   // Время в пути в минутах
	TownCat     *int8   `json:"townCat"`

}

type apolloSources struct {
	ImagesV2 []reference `json:"imagesV2"`
	Video	*string		 `json:"video"`
	Tour3d	*string		 `json:"tour3d"`
}

type apolloParams struct {
	RoomsAmount     *int8    `json:"rooms"`
	PropertyType        *string  `json:"objectType"` 
	AreaTotal    *float64 `json:"areaTotal"`
	AreaLiving   *float64 `json:"areaLiving"`
	AreaKitchen  *float64 `json:"areaKitchen"`
	FloorNumber     *int8    `json:"storey"`
	BuildingFloors  *int8    `json:"storeys"`
	YearBuilt       *int16   `json:"buildingYear"`
	BookingObjectDescription *string	`json:"bookingObjectDescription"`
	BookingObjectSubTypeDescription *string	`json:"bookingObjectSubTypeDescription"`
	BookingObject  *int8    `json:"bookingObject"`
	// BookingObjectSubType  *int8    `json:"bookingObjectSubType"`
	MaxCapacity		*int16    `json:"maxCapacity"`
	Beds		*int8    `json:"beds"`
	IsolateRooms	*string	`json:"isolateRooms"`
	Elevator	*bool 	`json:"elevator"`
	Kitchen	*string 	`json:"kitchen"`
	RepairYear       *int16   `json:"repairYear"`	
	RepairState  *string  `json:"repairState"`
	SleepingPlaces *sleepingPlaces	`json:"sleepingPlaces"`
}

type sleepingPlaces struct {
	SleepingPlaces	 []sleepingPlace          `json:"sleepingPlaces"`	
}

type sleepingPlace struct {
	Description	 *string  `json:"description,omitempty"`	
	Count		*int8    `json:"count,omitempty"`
}

type apolloText struct {
	Title       *string `json:"title"`
	Headline       *string `json:"headline"`
	Description *string `json:"description"`
}

type apolloStatuses struct {
	CreatedAt    time.Time          `json:"createdAt"`
	UpdatedAt    time.Time          `json:"updatedAt"`	
}

type apolloContact struct {
	ContactEmail *string `json:"contactEmail"`
	UserUuid *string `json:"userUuid"`
	AgencyUuid *string `json:"agencyUuid"`
	Surname     *string  `json:"surname"`
	Name     *string  `json:"name"`
	Patronymic     *string  `json:"patronymic"`
	Unp     *string  `json:"unp"`
}

type apolloFacilities struct {
	BasicFacilities	[]facilityItem	`json:"basicFacilities"`
	Accessibility	[]facilityItem	`json:"accessibility"`
	Equipment		[]facilityItem	`json:"equipment"`
	ForChildren		[]facilityItem	`json:"forChildren"`
	IndoorEntertainment		[]facilityItem	`json:"indoorEntertainment"`
	NearbyInfrastructureAndLeisure		[]facilityItem	`json:"nearbyInfrastructureAndLeisure"`
	KitchenEquipment		[]facilityItem	`json:"kitchenEquipment"`
	WindowView		[]facilityItem	`json:"windowView"`
	YardEquipment		[]facilityItem	`json:"yardEquipment"`
	Bathroom *bathroom `json:"bathroom"`
}

type bathroom struct {
	CountBathroomWithToilet		*int8    `json:"countBathroomWithToilet"`
	CountBathroomWithoutToilet		*int8    `json:"countBathroomWithoutToilet"`
	CountSeparateToilet		*int8    `json:"countSeparateToilet"`
	FacilitiesBathroom		[]facilityItem	`json:"facilitiesBathroom"`
}

type facilityItem struct {
	Description     string  `json:"description,omitempty"`
}

type apolloRules struct {
	ChildrenAllowed	*bool 	`json:"childrenAllowed"`
	PetsAllowed	*bool 	`json:"petsAllowed"`
	SmokingAllowed	*bool 	`json:"smokingAllowed"`
	PartiesAllowed	*bool 	`json:"partiesAllowed"`
	ReportingDocumentsProvided	*bool 	`json:"reportingDocumentsProvided"`
	InfantsAllowed	*bool 	`json:"infantsAllowed"`
	Children2to12Allowed	*bool 	`json:"children2to12Allowed"`
	Teens13to17Allowed	*bool 	`json:"teens13to17Allowed"`
}

type apolloParking struct {
	Type     *string  `json:"type,omitempty"`
	IsCovered	*bool 	`json:"isCovered,omitempty"`
	IsFenced	*bool 	`json:"isFenced,omitempty"`
	HasCCTV	*bool 	`json:"hasCCTV,omitempty"`
	IsGuarded	*bool 	`json:"isGuarded,omitempty"`
	IsOnPremises	*bool 	`json:"isOnPremises,omitempty"`
	IsReservable	*bool 	`json:"isReservable,omitempty"`
	PriceBYN	*float64	`json:"priceBYN,omitempty"`
	BillingPeriod interface{} `json:"billingPeriod,omitempty"`
}

type apolloSeoNew struct {
	NearestMetroStations	[]MetroInfo	`json:"nearestMetroStations"`
}


type apolloImage struct {
	FileName string `json:"fileName"`
	Uuid 	string  `json:"uuid"`
}

type apolloIdentity struct {
	Uuid string	`json:"uuid"`
	Code int64 `json:"code"`
}




func parseApolloObject(state map[string]json.RawMessage) (*PropertiesObject, error) {
	var rootQuery map[string]interface{}
	
	// 1. Ищем ROOT_QUERY
	if val, ok := state["ROOT_QUERY"]; ok {
		if err := json.Unmarshal(val, &rootQuery); err != nil {
			return nil, fmt.Errorf("%w: failed to unmarshal api response: %v", outgoingport.ErrDataUnprocessable, err)
		}
	} else {
		return nil, fmt.Errorf("%w: ROOT_QUERY not found in ApolloState", outgoingport.ErrDataUnprocessable)
	}

	// 2. Ищем ключ объявления (начинается с "objectsAdvertisementView")
	var targetKey string
	for k := range rootQuery {
		if strings.HasPrefix(k, "objectsAdvertisementView") {
			targetKey = k
			break
		}
	}

	if targetKey == "" {
		return nil, fmt.Errorf("%w: advertisement object key not found", outgoingport.ErrDataUnprocessable)
	}

   
    var apolloObj objectsAdvertisementView
    
    targetRaw, err := json.Marshal(rootQuery[targetKey])
	if err != nil {
        return nil, fmt.Errorf("%w: failed to marshal apollo object: %v", outgoingport.ErrDataUnprocessable, err)
    }
    if err := json.Unmarshal(targetRaw, &apolloObj); err != nil {
        return nil, fmt.Errorf("%w: failed to unmarshal api response: %v", outgoingport.ErrDataUnprocessable, err)
    }

	// 4. Создаем и заполняем старый PropertiesObject
	result := &PropertiesObject{}

    // ID объявления (лежит по ссылке в IdentityInfo)
    if apolloObj.IdentityInfo != nil && apolloObj.IdentityInfo.Ref != "" {
        if idRaw, ok := state[apolloObj.IdentityInfo.Ref]; ok {
            var ident apolloIdentity
            if err := json.Unmarshal(idRaw, &ident); err == nil {
                result.Code = ident.Code
            }
        }
    }

	// Основные поля
	result.Category = apolloObj.Category

	if apolloObj.LocationInfo != nil {
		result.StateRegionUuid = apolloObj.LocationInfo.StateRegionUuid
		result.Address = apolloObj.LocationInfo.Address
		result.TownType = apolloObj.LocationInfo.TownType
		result.TownUuid = apolloObj.LocationInfo.TownUuid
		result.TownName = apolloObj.LocationInfo.TownName
		result.StreetUuid = apolloObj.LocationInfo.StreetUuid
		result.StreetName = apolloObj.LocationInfo.StreetName
		result.HouseNumber = apolloObj.LocationInfo.HouseNumber
		result.StateRegionName = apolloObj.LocationInfo.StateRegionName
		result.StateDistrictName = apolloObj.LocationInfo.StateDistrictName
		result.BuildingNumber = apolloObj.LocationInfo.BuildingNumber
		result.Coordinates = apolloObj.LocationInfo.Coordinates
		result.MetroStationName = apolloObj.LocationInfo.MetroStationName
		result.MetroTimeType = apolloObj.LocationInfo.MetroTimeType
		result.MetroTime = apolloObj.LocationInfo.MetroTime
		result.TownCat = apolloObj.LocationInfo.TownCat
	}

    if apolloObj.Sources != nil {
		// Обработка картинок (разрешение ссылок)
		for _, imgRef := range apolloObj.Sources.ImagesV2 {
			if imgData, ok := state[imgRef.Ref]; ok {
				var img apolloImage
				if err := json.Unmarshal(imgData, &img); err == nil && img.FileName != "" {
					fullUrl := "https://cdn.realt.by/img/47/" + img.Uuid
					result.Slides = append(result.Slides, fullUrl)
				}
			}
		}
		result.Video = apolloObj.Sources.Video
		result.Tour3d = apolloObj.Sources.Tour3d
	}
	

    if apolloObj.ObjectParams != nil {
		// Параметры квартиры
		result.RoomsAmount = apolloObj.ObjectParams.RoomsAmount
		result.PropertyType = apolloObj.ObjectParams.PropertyType
		result.TotalArea = apolloObj.ObjectParams.AreaTotal
		result.LivingSpaceArea = apolloObj.ObjectParams.AreaLiving
		result.KitchenArea = apolloObj.ObjectParams.AreaKitchen
		result.FloorNumber = apolloObj.ObjectParams.FloorNumber
		result.BuildingFloors = apolloObj.ObjectParams.BuildingFloors
		result.YearBuilt = apolloObj.ObjectParams.YearBuilt
		result.BookingObjectDescription = apolloObj.ObjectParams.BookingObjectDescription
		result.BookingObjectSubTypeDescription = apolloObj.ObjectParams.BookingObjectSubTypeDescription
		result.BookingObject = apolloObj.ObjectParams.BookingObject
		// result.BookingObjectSubType = apolloObj.ObjectParams.BookingObjectSubType
		result.MaxCapacity = apolloObj.ObjectParams.MaxCapacity
		result.Beds = apolloObj.ObjectParams.Beds
		result.IsolateRooms = apolloObj.ObjectParams.IsolateRooms
		result.Elevator = apolloObj.ObjectParams.Elevator
		result.Kitchen = apolloObj.ObjectParams.Kitchen
		result.RepairYear = apolloObj.ObjectParams.RepairYear
		result.RepairState = apolloObj.ObjectParams.RepairState

		if apolloObj.ObjectParams.SleepingPlaces != nil {
			result.SleepingPlaces = apolloObj.ObjectParams.SleepingPlaces.SleepingPlaces
		}
	}
	
	if apolloObj.TextData != nil {
		result.Title = apolloObj.TextData.Title
		result.Headline = apolloObj.TextData.Headline
		result.Description = apolloObj.TextData.Description
	}

	if apolloObj.Statuses != nil {
		result.CreatedAt = apolloObj.Statuses.CreatedAt
		result.UpdatedAt = apolloObj.Statuses.UpdatedAt
	}
	
	if apolloObj.ContactInfo != nil {
 		// Контакты
		result.ContactEmail = apolloObj.ContactInfo.ContactEmail
		if apolloObj.ContactInfo.AgencyUuid != nil {
            if result.Agency == nil {
                result.Agency = &Agency{}
            }
		    result.Agency.Uuid = apolloObj.ContactInfo.AgencyUuid
        }
		
		result.Surname = apolloObj.ContactInfo.Surname
		result.Name = apolloObj.ContactInfo.Name
		result.Patronymic = apolloObj.ContactInfo.Patronymic
		result.Unp = apolloObj.ContactInfo.Unp
	}

    if apolloObj.Facilities != nil {
		//facilities
		result.BasicFacilities = fromFacilityItemToString(apolloObj.Facilities.BasicFacilities)
		result.Accessibility = fromFacilityItemToString(apolloObj.Facilities.Accessibility)
		result.Equipment = fromFacilityItemToString(apolloObj.Facilities.Equipment)
		result.ForChildren = fromFacilityItemToString(apolloObj.Facilities.ForChildren)
		result.IndoorEntertainment = fromFacilityItemToString(apolloObj.Facilities.IndoorEntertainment)
		result.NearbyInfrastructureAndLeisure = fromFacilityItemToString(apolloObj.Facilities.NearbyInfrastructureAndLeisure)
		result.KitchenEquipment = fromFacilityItemToString(apolloObj.Facilities.KitchenEquipment)
		result.WindowView = fromFacilityItemToString(apolloObj.Facilities.WindowView)
		result.YardEquipment = fromFacilityItemToString(apolloObj.Facilities.YardEquipment) 

		if apolloObj.Facilities.Bathroom != nil {
			result.CountBathroomWithToilet = apolloObj.Facilities.Bathroom.CountBathroomWithToilet
			result.CountBathroomWithoutToilet = apolloObj.Facilities.Bathroom.CountBathroomWithoutToilet
			result.CountSeparateToilet = apolloObj.Facilities.Bathroom.CountSeparateToilet
			result.BathroomFacilities = fromFacilityItemToString(apolloObj.Facilities.Bathroom.FacilitiesBathroom)
		}
    }

    if apolloObj.Rules != nil {
		//rules
		result.ChildrenAllowed = apolloObj.Rules.ChildrenAllowed
		result.PetsAllowed = apolloObj.Rules.PetsAllowed
		result.SmokingAllowed = apolloObj.Rules.SmokingAllowed
		result.PartiesAllowed = apolloObj.Rules.PartiesAllowed
		result.ReportingDocumentsProvided = apolloObj.Rules.ReportingDocumentsProvided
		result.InfantsAllowed = apolloObj.Rules.InfantsAllowed
		result.Children2to12Allowed = apolloObj.Rules.Children2to12Allowed
		result.Teens13to17Allowed = apolloObj.Rules.Teens13to17Allowed
    }
    
	//parking
	result.Parking = apolloObj.Parking

	//metro
	if apolloObj.SeoNew != nil {
		result.NearestMetroStations = apolloObj.SeoNew.NearestMetroStations
	}
	

	return result, nil
}


func fromFacilityItemToString(items []facilityItem) []string{
	resItems := make([]string, 0, len(items))
	for _, item := range items {
		resItems = append(resItems, item.Description)
	}
	return resItems
}