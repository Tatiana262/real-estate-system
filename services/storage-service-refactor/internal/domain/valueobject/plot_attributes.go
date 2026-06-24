package valueobject

import "storage-service-refactor/internal/domain/errorsx"

const (
	areaPlotThresholdPercent = 0.1

	minAreaPlotDifference = 0.5
	maxAreaPlotDifference = 10
)

type PlotAttributes struct {
	AreaPlot       *float64
	HasElectricity *bool
	WaterTypeKey   *string
	GasTypeKey     *string
	SewageTypeKey  *string
	LandRightsKey  *string
}

func NewPlotAttributes(
	areaPlot *float64,
	hasElectricity *bool,
	water, gas, sewage, landRights *string,
) (PlotAttributes, error) {
	// Площадь участка не может быть отрицательной или нулевой
	if areaPlot != nil && *areaPlot <= 0 {
		return PlotAttributes{}, errorsx.ErrInvalidArea
	}

	return PlotAttributes{
		AreaPlot:       areaPlot,
		HasElectricity: hasElectricity,
		WaterTypeKey:   water,
		GasTypeKey:     gas,
		SewageTypeKey:  sewage,
		LandRightsKey:  landRights,
	}, nil
}

func (a PlotAttributes) IsStrictMatchWith(other CategoryAttributes) bool {
	otherPlot, ok := other.(PlotAttributes)
	if !ok {
		return false
	}

	if !isAreaSimilar(a.AreaPlot, otherPlot.AreaPlot, areaPlotThresholdPercent, minAreaPlotDifference, maxAreaPlotDifference) {
		return false
	}

	if a.LandRightsKey != nil && otherPlot.LandRightsKey != nil && *a.LandRightsKey != *otherPlot.LandRightsKey {
		return false
	}

	return true
}
