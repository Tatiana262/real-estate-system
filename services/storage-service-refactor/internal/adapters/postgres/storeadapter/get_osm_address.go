package storeadapter

import (
	"context"
	"fmt"

	"storage-service-refactor/internal/contextkeys"
	"storage-service-refactor/internal/domain/valueobject"
	"storage-service-refactor/internal/service/outgoingport"
)

var osmRegionToSysName = map[string]string{
	"Минск":               "Minsk",
	"Минская область":     "Minsk_region",
	"Брестская область":   "Brest_region",
	"Гродненская область": "Grodno_region",
	"Витебская область":   "Vitebsk_region",
	"Гомельская область":  "Gomel_region",
	"Могилёвская область": "Mogilev_region",
}

func (p *StoreAdapter) GetAddressByCoordinates(ctx context.Context, coords valueobject.Coordinate) (valueobject.OSMAddress, error) {
	ctx, cancel := context.WithTimeout(ctx, dbTimeout)
	defer cancel()
	
	logger := contextkeys.LoggerFromContext(ctx).WithFields(outgoingport.Fields{
		"adapter": "PostgresAdapter",
		"method":  "GetAddressByCoordinates",
		"lon":     coords.Longitude,
		"lat":     coords.Latitude,
	})

	query := `
		SELECT name, admin_level
		FROM spatial_boundaries
		WHERE ST_Intersects(
			geometry, 
			ST_SetSRID(ST_Point($1, $2), 4326)
		)
		ORDER BY admin_level
	`

	rows, err := p.pool.Query(ctx, query, coords.Longitude, coords.Latitude)
	if err != nil {
		logger.Error(ctx, "Failed to query spatial boundaries", err, nil)
		return valueobject.OSMAddress{}, fmt.Errorf("%w: failed to query spatial boundaries: %v", outgoingport.ErrDatabaseAccess, err)
	}
	defer rows.Close()

	// Временные переменные для сборки адреса
	var district, locality, subdistrict, microdistrict *string
	var regionSysName *valueobject.Region

	for rows.Next() {
		var name string
		var adminLevel int

		if err := rows.Scan(&name, &adminLevel); err != nil {
			logger.Error(ctx, "Failed to scan spatial boundary row", err, nil)
			return valueobject.OSMAddress{}, fmt.Errorf("%w: failed to scan spatial boundary row: %v", outgoingport.ErrDataUnprocessable, err)
		}

		switch adminLevel {
		case 4: // Область
			if sysName, ok := osmRegionToSysName[name]; ok {
				region, err := valueobject.NewRegion(sysName)
				if err != nil {
					logger.Error(ctx, "Failed to create Region", err, nil)
					return valueobject.OSMAddress{}, err
				}
				
				regionSysName = &region
			}

		case 6: // Район области или город областного подчинения
			district = &name

		case 8: // Город районного подчинения
			locality = &name

		case 9: // Район города
			subdistrict = &name // "Московский район"

		case 10: // Микрорайон, деревня
			microdistrict = &name 
		}
	}

	if err := rows.Err(); err != nil {
		return valueobject.OSMAddress{}, fmt.Errorf("%w: rows iteration error on spatial boundaries: %v", outgoingport.ErrDatabaseAccess, err)
	}

	if regionSysName == nil {
        return valueobject.OSMAddress{}, fmt.Errorf("region not found for coordinates [%f, %f]", coords.Longitude, coords.Latitude)
    }

	// Собираем итоговый Value Object
	return valueobject.NewOSMAddress(*regionSysName, district, locality, subdistrict, microdistrict), nil
}
