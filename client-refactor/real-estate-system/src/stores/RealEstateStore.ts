// src/stores/RealEstateStore.ts
import { makeAutoObservable, runInAction, computed } from 'mobx';
import api from '../api/instance';
import { RootStore } from './RootStore';
import type {
  BaseSearchFilters,
  ApartmentFilters,
  SearchRequestPayload,

  CommonDictsResponse,
  CategoryDictsResponse,
  LocationsDictsResponse,

  ListingDetailsResponse,
  ListingItem,
  PriceHistoryResponse,
  SearchResponse,
  HouseFilters,
  CommercialFilters,
  GarageFilters,
  PlotFilters,
  RoomFilters,
  NewBuildingFilters,
  HotelFilters
} from '../types/realEstate';

export class RealEstateStore {
  rootStore: RootStore;

  // Данные словарей
  commonDicts: CommonDictsResponse | null = null;
  categoryDicts: CategoryDictsResponse | null = null;
  locationsDicts: LocationsDictsResponse = {
    districts: [], localities: [], subdistricts: [], microdistricts: []
  };

  // Текущие фильтры пользователя
  filters: BaseSearchFilters = {
    category: 'apartment',
    deal_type: 'sale'
  };

  //   // Стейт списка объявлений
  listings: ListingItem[] = [];
  //   totalCount: number = 0; // Для кнопки "Показать N объявлений"

  // Пагинация
  limit: number = 20;
  offset: number = 0;
  sortBy: SearchRequestPayload['sort_by'] = 'date_desc';

  totalCount: number = 0;
  currentPage: number = 1;

  private countTimeout: ReturnType<typeof setTimeout> | null = null;

  //   // Стейт деталки
  currentDetails: ListingDetailsResponse | null = null;
  currentHistory: PriceHistoryResponse | null = null;

  // Флаги загрузки
  isCountLoading = false;

  isCommonDictsLoading = false;
  isCategoryDictsLoading = false;
  isLocationsLoading = false;

  isSearchLoading: boolean = false;
  isDetailsLoading: boolean = false;
  isHistoryLoading: boolean = false;


  constructor(rootStore: RootStore) {
    makeAutoObservable(this, {
      rootStore: false,
      activeFiltersCount: computed,
      isFiltersValid: computed,
      totalPages: computed,
    });
    this.rootStore = rootStore;
  }

  get totalPages(): number {
    return Math.ceil(this.totalCount / this.limit);
  }

  setSortBy(value: SearchRequestPayload['sort_by']) {
    this.sortBy = value;
    this.currentPage = 1; // Всегда сбрасываем на 1 страницу при смене порядка
    this.fetchListings(); // Сразу запрашиваем обновленный список
  }
  
  setPage = (page: number) => {
    if (page < 1 || page > this.totalPages) return;
    this.currentPage = page;
    this.fetchListings(); // Загружаем данные для этой страницы

    // Скроллим страницу вверх при переключении
    window.scrollTo({ top: 0, behavior: 'smooth' });
  }

  getDictTitle(sysName: string | undefined, type: 'categories' | 'regions'): string {
    if (!sysName) return '';
    if (!this.commonDicts) return sysName;

    const list = this.commonDicts[type];
    
    // Проверяем, что это действительно массив объектов с title_ru
    if (Array.isArray(list)) {
      const found = (list as any[]).find(item => item.sys_name === sysName);
      return found?.title_ru || sysName;
    }

    return sysName;
  }

  get isFiltersValid(): boolean {
    const af = (this.filters.category_specific_filters || {}) as any;

    // Вспомогательная функция для проверки пары "от и до"
    const checkRange = (min: any, max: any) => {
      if (min !== undefined && max !== undefined) {
        return min <= max;
      }
      return true;
    };

    const checks = [
      // Базовые фильтры (цены)
      checkRange(this.filters.min_price_usd, this.filters.max_price_usd),
      checkRange(this.filters.min_price_byn, this.filters.max_price_byn),
      checkRange(this.filters.price_per_m2_usd_min, this.filters.price_per_m2_usd_max),
      
      // Квартиры
      checkRange(af.floor_min, af.floor_max),
      checkRange(af.ceiling_height_min, af.ceiling_height_max),
      checkRange(af.price_for_available_min_days_min, af.price_for_available_min_days_max),

      // Дома (и пересекающиеся с квартирами)
      checkRange(af.area_total_min, af.area_total_max),
      checkRange(af.area_living_min, af.area_living_max),
      checkRange(af.area_kitchen_min, af.area_kitchen_max),
      checkRange(af.year_built_min, af.year_built_max),
      checkRange(af.building_floors_min, af.building_floors_max),

      // Специфичные только для домов
      checkRange(af.area_plot_min, af.area_plot_max),
      checkRange(af.completion_percent_min, af.completion_percent_max),

      checkRange(af.rooms_min, af.rooms_max),

      checkRange(af.area_room_min, af.area_room_max),

      checkRange(af.deadline_year_min, af.deadline_year_max),
      
      checkRange(af.rooms_count_min, af.rooms_count_max),
    ];

    // Дополнительная валидация (необязательно, но полезно):
    // Проверяем, чтобы процент готовности не выходил за рамки 0-100
    if (af.completion_percent_min !== undefined && (af.completion_percent_min < 0 || af.completion_percent_min > 100)) return false;
    if (af.completion_percent_max !== undefined && (af.completion_percent_max < 0 || af.completion_percent_max > 100)) return false;

    // Если хотя бы одна проверка вернула false — все фильтры невалидны
    return checks.every(result => result === true);
  }

  get activeFiltersCount(): number {
    let count = 0;
    const { subdistrict, microdistrict, category_specific_filters } = this.filters;

    // Сначала считаем общие детальные фильтры
    if (subdistrict) count++;
    if (microdistrict) count++;

    // Теперь считаем специфичные фильтры, ИСПРАВЛЕННЫЙ СПОСОБ
    if (category_specific_filters) {
      // Object.values() возвращает массив всех значений объекта. Это безопасно для TypeScript.
      for (const value of Object.values(category_specific_filters)) {

        // Правило: считаем фильтр активным, если он не пустой
        if (Array.isArray(value) && value.length > 0) {
          // Для массивов (комнаты, ремонт) - если в нем есть хоть один элемент
          count++;
        } else if (!Array.isArray(value) && value != null && value !== '') {
          // Для чисел и строк - если они не null, не undefined и не пустая строка
          // (0 будет считаться, что правильно для фильтра "этаж от 0")
          count++;
        }
      }
    }
    return count;
  }

  // 1. Изменение общих фильтров (цена, город)
  setFilter<K extends keyof BaseSearchFilters>(key: K, value: BaseSearchFilters[K]) {
    this.filters[key] = value;

    if (key === 'category') {
      this.filters.category_specific_filters = {};
      this.fetchCategoryDicts(value as string);
    }

    if (['region', 'district', 'locality', 'subdistrict'].includes(key)) {

      if (key === 'region') {
        this.filters.district = undefined;
        this.filters.locality = undefined;
        this.filters.subdistrict = undefined;
        this.filters.microdistrict = undefined;

        this.locationsDicts = { districts: [], localities: [], subdistricts: [], microdistricts: [] };
      } else if (key === 'district') {
        this.filters.locality = undefined;
        this.filters.subdistrict = undefined;
        this.filters.microdistrict = undefined;
      } else if (key === 'locality') {
        this.filters.subdistrict = undefined;
        this.filters.microdistrict = undefined;
      } else if (key === 'subdistrict') {
        this.filters.microdistrict = undefined;
      }
      
      if (this.filters.region) {
        this.fetchLocations(); 
      }
    }

    this.currentPage = 1;

    this.fetchCountDebounced();
  }

  // 2. Изменение специфичных фильтров (квартиры: комнаты, этаж, ремонт)
  setApartmentFilter<K extends keyof ApartmentFilters>(key: K, value: ApartmentFilters[K]) {
    // Убеждаемся, что объект существует
    if (!this.filters.category_specific_filters) {
      this.filters.category_specific_filters = {};
    }

    // Мутируем конкретное поле внутри специфичных фильтров
    (this.filters.category_specific_filters as ApartmentFilters)[key] = value;

    this.currentPage = 1;
    this.fetchCountDebounced();
  }

  setHouseFilter<K extends keyof HouseFilters>(key: K, value: HouseFilters[K]) {
    if (!this.filters.category_specific_filters) {
      this.filters.category_specific_filters = {};
    }
    (this.filters.category_specific_filters as HouseFilters)[key] = value;
    
    this.currentPage = 1;
    this.fetchCountDebounced();
  }


  setCommercialFilter<K extends keyof CommercialFilters>(key: K, value: CommercialFilters[K]) {
    if (!this.filters.category_specific_filters) {
      this.filters.category_specific_filters = {};
    }
    (this.filters.category_specific_filters as CommercialFilters)[key] = value;
    
    this.currentPage = 1;
    this.fetchCountDebounced();
  }

  setGarageFilter<K extends keyof GarageFilters>(key: K, value: GarageFilters[K]) {
    if (!this.filters.category_specific_filters) {
      this.filters.category_specific_filters = {};
    }
    (this.filters.category_specific_filters as GarageFilters)[key] = value;
    
    this.currentPage = 1;
    this.fetchCountDebounced();
  }

  setPlotFilter<K extends keyof PlotFilters>(key: K, value: PlotFilters[K]) {
    if (!this.filters.category_specific_filters) {
      this.filters.category_specific_filters = {};
    }
    (this.filters.category_specific_filters as PlotFilters)[key] = value;
    
    this.currentPage = 1;
    this.fetchCountDebounced();
  }

  setRoomFilter<K extends keyof RoomFilters>(key: K, value: RoomFilters[K]) {
    if (!this.filters.category_specific_filters) {
      this.filters.category_specific_filters = {};
    }
    (this.filters.category_specific_filters as RoomFilters)[key] = value;
    
    this.currentPage = 1;
    this.fetchCountDebounced();
  }

  setNewBuildingFilter<K extends keyof NewBuildingFilters>(key: K, value: NewBuildingFilters[K]) {
    if (!this.filters.category_specific_filters) {
      this.filters.category_specific_filters = {};
    }
    (this.filters.category_specific_filters as NewBuildingFilters)[key] = value;
    
    this.currentPage = 1;
    this.fetchCountDebounced();
  }

  setHotelFilter<K extends keyof HotelFilters>(key: K, value: HotelFilters[K]) {
    if (!this.filters.category_specific_filters) {
      this.filters.category_specific_filters = {};
    }
    (this.filters.category_specific_filters as HotelFilters)[key] = value;
    
    this.currentPage = 1;
    this.fetchCountDebounced();
  }

  // Очистка всех фильтров
  resetFilters() {
    this.filters = { category: 'apartment' };
    this.fetchCountDebounced();
  }

  resetCategorySpecificFilters() {
    this.filters.category_specific_filters = {};
    this.filters.search_query = undefined
    this.fetchCount();
  }

  // --- 1.1 СЛОВАРИ ---
  async fetchCommonDicts() {
    this.isCommonDictsLoading = true;
    try {
      const { data } = await api.get<CommonDictsResponse>('/dicts/common');
      runInAction(() => { this.commonDicts = data; });
    } finally {
      runInAction(() => { this.isCommonDictsLoading = false; });
    }
  }

  async fetchCategoryDicts(category: string) {
    this.isCategoryDictsLoading = true;
    try {
      const { data } = await api.get<CategoryDictsResponse>(`/dicts/category/${category}`);
      runInAction(() => { this.categoryDicts = data; });
    } finally {
      runInAction(() => { this.isCategoryDictsLoading = false; });
    }
  }


  async fetchLocations() {
    this.isLocationsLoading = true;
    try {
      // Собираем только те параметры, которые заполнены
      const params: Record<string, string> = {};
      if (this.filters.region) params.region = this.filters.region;
      if (this.filters.district) params.district = this.filters.district;
      if (this.filters.locality) params.locality = this.filters.locality;
      if (this.filters.subdistrict) params.subdistrict = this.filters.subdistrict;

      const { data } = await api.get<LocationsDictsResponse>('/dicts/locations', { params });
      runInAction(() => { this.locationsDicts = data; });
    } finally {
      runInAction(() => { this.isLocationsLoading = false; });
    }
  }



  // Задержка запроса, чтобы не спамить сервер при движении ползунка цены
  private fetchCountDebounced() {
    if (this.countTimeout) clearTimeout(this.countTimeout);
    this.countTimeout = setTimeout(() => {
      this.fetchCount();
    }, 500); // Ждем полсекунды после последнего изменения
  }

  async fetchCount() {
    this.isCountLoading = true;
    try {
      const { data } = await api.post<{ total: number }>('/listings/count', this.filters);
      runInAction(() => {
        this.totalCount = data.total;
      });
    } catch (e) {
      console.error('Error getting count', e);
    } finally {
      runInAction(() => { this.isCountLoading = false; });
    }
  }

  // --- 1.3 ПОИСК И ЛЕНТА ---
  // loadMore = true, когда скроллим вниз. false = когда нажали "Найти"
  async fetchListings() {

    runInAction(() => { this.isSearchLoading = true; }); // Включаем сразу

    const currentOffset = (this.currentPage - 1) * this.limit;

    try {
      const payload = {
        ...this.filters,
        limit: this.limit,
        offset: currentOffset,
        sort_by: this.sortBy || 'date_desc'
      };

      const { data } = await api.post<SearchResponse>('/listings', payload);

      runInAction(() => {
        this.listings = data.items || []; // Если бэкенд прислал null, ставим пустой массив
        this.totalCount = data.total_count;
        this.isSearchLoading = false; // ВЫКЛЮЧАЕМ ВНУТРИ
      });
    } catch (e) {
      runInAction(() => { this.isSearchLoading = false; });
      console.error(e);
    }
  }

  // --- 1.4 ДЕТАЛЬНАЯ СТРАНИЦА ---
  async fetchDetails(masterId: string) {
    this.isDetailsLoading = true;
    this.currentDetails = null; // Очищаем старые данные перед загрузкой новых
    try {
      const { data } = await api.get<ListingDetailsResponse>(`/listings/${masterId}`);
      runInAction(() => {
        this.currentDetails = data;
      });
    } catch (e) {
      console.error('Ошибка загрузки деталей', e);
    } finally {
      runInAction(() => {
        this.isDetailsLoading = false;
      });
    }
  }


  // --- 1.5 ИСТОРИЯ ЦЕН ---
  async fetchHistory(masterId: string) {
    this.isHistoryLoading = true;
    try {
      const { data } = await api.get<PriceHistoryResponse>(`/listings/${masterId}/history`);
      runInAction(() => {
        this.currentHistory = data;
      });
    } catch (e) {
      console.error('Ошибка загрузки истории цен', e);
    } finally {
      runInAction(() => {
        this.isHistoryLoading = false;
      });
    }
  }
}