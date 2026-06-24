package valueobject

type OSMAddress struct {
	RegionSysName Region // 4 уровень
	District      *string // 6 уровень (район)
	Locality      *string // 6 или 8 уровень (город/деревня)
	Subdistrict   *string // 9 уровень (район города)
	Microdistrict *string // 10 уровень
}

// Конструктор может быть очень простым
func NewOSMAddress(region Region, district, locality, subdistrict, microdistrict *string) OSMAddress {
	return OSMAddress{
		RegionSysName: region,
		District:      district,
		Locality:      locality,
		Subdistrict:   subdistrict,
		Microdistrict: microdistrict,
	}
}

// func (a *OSMAddress) GetRegion() string {
// 	if a.Region == nil {
// 		return ""
// 	}
// 	return *a.Region
// }

// func (a *OSMAddress) GetDistrict() string {
// 	if a.District == nil {
// 		return ""
// 	}
// 	return *a.District
// }

// func (a *OSMAddress) GetLocality() string {
// 	if a.Locality == nil {
// 		return ""
// 	}
// 	return *a.Locality
// }

// func (a *OSMAddress) GetSubdistrict() string {
// 	if a.Subdistrict == nil {
// 		return ""
// 	}
// 	return *a.Subdistrict
// }

// func (a *OSMAddress) GetMicrodistrict() string {
// 	if a.Microdistrict == nil {
// 		return ""
// 	}
// 	return *a.Microdistrict
// }
