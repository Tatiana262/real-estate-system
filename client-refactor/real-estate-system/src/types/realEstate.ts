
// Типы на основе валидаций Go (validate:"oneof=...")
export type CategoryType = 'apartment' | 'house' | 'room' | 'plot' | 'garage_and_parking' | 'commercial' | 'hotel' | 'new_building';
export type DealType = 'sale' | 'rent' | 'daily_rent';
export type SellerType = 'owner' | 'agency' ;
export type SortByType = 'price_asc' | 'price_desc' | 'date_desc';


export interface ApartmentFilters {
  rooms?: number[];
  floor_min?: number;
  floor_max?: number;
  building_floors_min?: number;
  building_floors_max?: number;
  year_built_min?: number;
  year_built_max?: number;

  area_total_min?: number;
  area_total_max?: number;
  area_living_min?: number;
  area_living_max?: number;
  area_kitchen_min?: number;
  area_kitchen_max?: number;

  ceiling_height_min?: number;
  ceiling_height_max?: number;

  is_new_build?: boolean;

  price_per_m2_usd_min?: number;
  price_per_m2_usd_max?: number;
  price_for_available_min_days_min?: number;
  price_for_available_min_days_max?: number;

  // Обратите внимание: названия строго по json-тегам из Go
  repair_type?: string[];
  bathroom_type?: string[];
  balcony_type?: string[];
  wall_material_type?: string[];
}


export interface HouseFilters {
  area_total_min?: number;
  area_total_max?: number;
  area_living_min?: number;
  area_living_max?: number;
  area_kitchen_min?: number;
  area_kitchen_max?: number;
  area_plot_min?: number;    // Площадь участка
  area_plot_max?: number;
  
  rooms?: number[];
  building_floors_min?: number;
  building_floors_max?: number;
  year_built_min?: number;
  year_built_max?: number;
  
  completion_percent_min?: number; // Процент готовности
  completion_percent_max?: number;
  
  has_electricity?: boolean;
  has_hot_water?: boolean;
  
  // Словари (обратите внимание, что тут множественное число в json-тегах, в отличие от квартир)
  house_types?: string[];
  wall_materials?: string[];
  roof_materials?: string[];
  water_types?: string[];
  heating_types?: string[];
  sewage_types?: string[];
  gas_types?: string[];
  land_rights?: string[];
  repair_types?: string[];
  bathroom_types?: string[];
}


export interface CommercialFilters {
  area_total_min?: number;
  area_total_max?: number;
  floor_min?: number;
  floor_max?: number;
  rooms_min?: number; 
  rooms_max?: number;
  
  provides_legal_address?: boolean;
  has_water?: boolean;
  has_heating?: boolean;
  has_electricity?: boolean;
  has_sewage?: boolean;
  
  commercial_types?: string[];
  repair_types?: string[];
}


export interface GarageFilters {
  area_total_min?: number;
  area_total_max?: number;
  
  has_electricity?: boolean;
  has_water?: boolean;
  
  garage_types?: string[];
  parking_types?: string[];
  heating_types?: string[];
}

export interface PlotFilters {
  area_plot_min?: number;
  area_plot_max?: number;
  
  has_electricity?: boolean;
  
  water_types?: string[];
  gas_types?: string[];
  sewage_types?: string[];
  land_rights?: string[];
}

export interface RoomFilters {
  area_room_min?: number;
  area_room_max?: number;
  
  rooms_offered?: number[];
  rooms_total?: number[];
  
  floor_min?: number;
  floor_max?: number;
  building_floors_min?: number;
  building_floors_max?: number;
  
  year_built_min?: number;
  year_built_max?: number;
  
  has_furniture?: boolean;

  repair_types?: string[];
  bathroom_types?: string[];
  balcony_types?: string[];
  wall_materials?: string[];
}

export interface NewBuildingFilters {
  developer_name?: string;
  is_completed?: boolean;
  deadline_year_min?: number;
  deadline_year_max?: number;
  is_share_participation?: boolean; 
  
  wall_materials?: string[];
}

export interface HotelFilters {
  rooms_count_min?: number;
  rooms_count_max?: number;
  max_capacity?: number; 
  
  has_parking?: boolean;
  has_pool?: boolean;
  has_sauna?: boolean;
  
  hotel_types?: string[];
}

export type CategorySpecificFilters = 
  | ApartmentFilters 
  | HouseFilters 
  | CommercialFilters 
  | GarageFilters
  | PlotFilters
  | RoomFilters 
  | NewBuildingFilters
  | HotelFilters
  | Record<string, any>;


// --- ОБЩИЕ ФИЛЬТРЫ ---
export interface BaseSearchFilters {
  category: CategoryType; // Обязательное поле
  deal_type?: DealType;
  seller_type?: SellerType;

  // Цены
  min_price_byn?: number;
  max_price_byn?: number;
  min_price_usd?: number;
  max_price_usd?: number;
  price_per_m2_usd_min?: number;
  price_per_m2_usd_max?: number;

  // Локация
  region?: string;
  district?: string;
  locality?: string;
  subdistrict?: string;
  microdistrict?: string;

  // Прочее
  search_query?: string;

  // Вложенный объект
  category_specific_filters?: CategorySpecificFilters;
}

// Полный payload для запроса поиска (с пагинацией)
export interface SearchRequestPayload extends BaseSearchFilters {
  limit?: number; // uint64
  offset?: number; // uint64
  sort_by?: SortByType;
}

// 1.1 Словари
export interface DictItem {
  sys_name: string;
  title_ru: string;
}

export interface CommonDictsResponse {
  categories: DictItem[];
  deal_types: DictItem[];
  regions: DictItem[];
  seller_types: DictItem[];
}

export interface CategoryDictsResponse {
  repair_types?: DictItem[];
  bathroom_types?: DictItem[];
  balcony_types?: DictItem[];
  wall_materials?: DictItem[];
  
  house_types?: DictItem[];
  roof_materials?: DictItem[];
  water_types?: DictItem[];
  heating_types?: DictItem[];
  sewage_types?: DictItem[];
  gas_types?: DictItem[];
  land_rights?: DictItem[];

  commercial_types?: DictItem[];

  garage_types?: DictItem[];
  parking_types?: DictItem[];

  hotel_types?: DictItem[]; 
}

export interface LocationsDictsResponse {
  districts: string[];
  localities: string[];
  subdistricts: string[];
  microdistricts: string[];
}


export interface SearchItem {
  master_id: string;
  duplicates_count: number;
  price_usd: number;
  price_byn: number;
  price_type?: 'total' | 'per_m2' | 'per_person'; 
  images: string[];
  address: string;
  title: string;
  parsed_at: string;
  status?: 'active' | 'archived'; // Опционально для Избранного
}

export interface SellerProfile {
  type: string;
  name: string | null;
  phones: string[];
  contacts: { label: string; value: string }[];
  legal_info: { label: string; value: string }[];
}

export interface MetroStation {
  name: string;
  line?: string; // может не быть у Kufar
  color_theme: 'blue' | 'red' | 'green' | 'gray';
  distance_text: string;
}

export interface FeatureGroup {
  group_name: string;
  attributes: Record<string, any>;
}

export interface NormalizedPayload {
  title?: string;
  description?: string;
  headline?: string;
  address?: string;
  images: string[];
  price_per_square_meter?: number;
  seller: SellerProfile;
  metro_stations: MetroStation[];
  // Группированные характеристики. Ключ - название группы ("Площади и этажность"), Значение - объект с полями
  features: FeatureGroup[];  
  [key: string]: any; // На случай других полей
}


export interface DetailedItem {
  master_id: string;
  status: 'active' | 'archived';
  source: string;
  ad_link: string;
  price_usd: number;
  price_byn: number;
  price_type?: 'total' | 'per_m2' | 'per_person'; 
  currency: string;
  parsed_at: string;
  archived_at?: string;
  payload: NormalizedPayload; // Теперь payload строго нормализован!
}


export interface DuplicateItem {
  master_id: string;
  source: string;
  ad_link: string;
  price_usd: number;
  price_byn: number;
  price_type?: 'total' | 'per_m2' | 'per_person'; 
  images: string[];
  address: string;
  title: string;
  parsed_at: string;
  status?: 'active' | 'archived'; // Опционально для Избранного
}


export interface ListingDetailsResponse {
  master_id: string;
  best_item: DetailedItem;
  duplicates: DuplicateItem[];
}


// 1.3 Лента
export interface ListingPayload {
  price_usd?: number;
  price_byn?: number;
  images?: string[];
  address?: string;
  rooms?: number;
  // Допускаем любые другие поля из сырого JSON
  [key: string]: any;
}


export interface ListingItem {
  master_id: string;
  duplicates_count: number;
  payload: ListingPayload;
}

export interface SearchResponse {
  total_count: number;
  items: ListingItem[];
}

// 1.4 Деталка
export interface ListingDetailsItem extends ListingItem {
  status: 'active' | 'archived';
}

// export interface ListingDetailsResponse {
//   master_id: string;
//   best_item: ListingDetailsItem;
//   duplicates: ListingDetailsItem[];
// }

// 1.5 История цен
export interface PriceHistoryItem {
  day: string; // ISO Date
  price_usd: number;
  price_byn: number;
}

export interface PriceHistoryResponse {
  master_id: string;
  history: PriceHistoryItem[];
}


export interface FavoritesResponse {
  data: ListingDetailsItem[];
  total: number;
  // page: number;
  // per_page: number;
}