import { observer } from 'mobx-react-lite';
import { useStore } from '../../stores/RootStore';
import { AutocompleteInput } from '../ui/AutocompleteInput';
import { ApartmentSpecificFilters } from './specific/ApartmentSpecificFilters';
import { HouseSpecificFilters } from './specific/HouseSpecificFilters'; 
import type { CategoryType, SellerType } from '../../types/realEstate'; 
import { Search } from 'lucide-react';
import { CommercialSpecificFilters } from './specific/CommercialSpecificFilters';
import { GarageSpecificFilters } from './specific/GarageSpecificFilters';
import { PlotSpecificFilters } from './specific/PlotSpecificFilters';
import { RoomSpecificFilters } from './specific/RoomSpecificFilters';
import { NewBuildingSpecificFilters } from './specific/NewBuildingSpecificFilters';
import { HotelSpecificFilters } from './specific/HotelSpecificFilters';

interface Props {
  isOpen: boolean;
  onClose: () => void;
  onApply: () => void;
}

type FilterComponentMap = {
  [key in CategoryType]?: React.FC; // Говорим, что ключ - это любая категория, а значение - React-компонент (опционально)
};

// Теперь `categoryFilterComponents` строго типизирован
const categoryFilterComponents: FilterComponentMap = {
  apartment: ApartmentSpecificFilters,
  house: HouseSpecificFilters,
  commercial: CommercialSpecificFilters,
  garage_and_parking: GarageSpecificFilters,
  plot: PlotSpecificFilters,
  room: RoomSpecificFilters,
  new_building: NewBuildingSpecificFilters,
  hotel: HotelSpecificFilters,
};

// Вспомогательный компонент, чтобы не дублировать код
const FilterSection: React.FC<{ title: string; children: React.ReactNode }> = ({ title, children }) => (
  <div className="mb-6">
    <h3 className="text-lg font-semibold mb-3 text-gray-800 border-b pb-2">{title}</h3>
    {children}
  </div>
);

export const ExtendedFiltersModal = observer(({ isOpen, onClose, onApply }: Props) => {
  const { realEstateStore } = useStore();
  const { filters, locationsDicts, isLocationsLoading, totalCount, isCountLoading, isFiltersValid, commonDicts } = realEstateStore;

  const isSubdistrictDisabled = !filters.locality && !filters.district;

  // Динамически выбираем компонент на основе текущей категории
  const SpecificFiltersComponent = categoryFilterComponents[filters.category];

  if (!isOpen) return null;

  return (
    // Темный фон, при клике на который модалка закрывается
    <div className="fixed inset-0 bg-black/60 z-50 flex justify-end" onClick={onClose}>
      
      {/* Сама панель модалки */}
      <div 
        className="bg-white w-full max-w-lg h-full shadow-2xl flex flex-col"
        onClick={(e) => e.stopPropagation()} // Предотвращает закрытие при клике внутри панели
      >
        {/* Шапка модалки */}
        <div className="p-6 border-b">
          <div className="flex justify-between items-center">
            <h2 className="text-2xl font-bold text-gray-900">Расширенные фильтры</h2>
            <button onClick={onClose} className="text-3xl text-gray-400 hover:text-gray-800 transition-colors">&times;</button>
          </div>
        </div>

        {/* Прокручиваемый контент с фильтрами */}
        <div className="flex-grow p-6 overflow-y-auto">
          {/* Общие детальные фильтры (локация) */}
          <FilterSection title="Уточнение локации">
            <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
              <AutocompleteInput 
                placeholder="Район города" 
                value={filters.subdistrict || ''} 
                onChange={(val) => realEstateStore.setFilter('subdistrict', val || undefined)} 
                options={locationsDicts.subdistricts} 
                isLoading={isLocationsLoading} 
                disabled={isSubdistrictDisabled}
              />
              <AutocompleteInput 
                placeholder="Деревня/микрорайон" 
                value={filters.microdistrict || ''} 
                onChange={(val) => realEstateStore.setFilter('microdistrict', val || undefined)} 
                options={locationsDicts.microdistricts} 
                isLoading={isLocationsLoading} 
                disabled={isSubdistrictDisabled}
              />
            </div>
          </FilterSection>

          {/* Динамическая вставка специфичных фильтров */}
          {SpecificFiltersComponent && <SpecificFiltersComponent />}


          <FilterSection title="Представитель">
            <div className="flex flex-wrap p-1 bg-gray-100 rounded-xl gap-1">
              
              {/* Кнопка "Любой" (Сброс фильтра) */}
              <button
                onClick={() => realEstateStore.setFilter('seller_type', undefined)}
                className={`flex-1 min-w-[80px] py-2 px-3 text-sm font-medium rounded-lg transition-all duration-200 ${
                  !filters.seller_type
                    ? 'bg-white text-gray-900 shadow-sm' 
                    : 'text-gray-500 hover:text-gray-700 hover:bg-gray-200/50'
                }`}
              >
                Любой
              </button>

              {/* Динамические кнопки из справочника */}
              {commonDicts?.seller_types?.map((type) => {
                const isActive = filters.seller_type === type.sys_name;
                return (
                  <button
                    key={type.sys_name}
                    onClick={() => realEstateStore.setFilter('seller_type', type.sys_name as SellerType)}
                    className={`flex-1 min-w-[80px] py-2 px-3 text-sm font-medium rounded-lg transition-all duration-200 ${
                      isActive 
                        ? 'bg-white text-gray-900 shadow-sm' 
                        : 'text-gray-500 hover:text-gray-700 hover:bg-gray-200/50'
                    }`}
                  >
                    {type.title_ru}
                  </button>
                );
              })}
            </div>
          </FilterSection>

          <FilterSection title="Поиск по описанию">
            <div className="relative">
              <div className="absolute inset-y-0 left-0 pl-3 flex items-center pointer-events-none">
                <Search size={18} className="text-gray-400" />
              </div>
              <input
                type="text"
                placeholder="Например: рядом метро, вид на парк..."
                value={filters.search_query || ''}
                // Используем setFilter, так как search_query - это общий фильтр (находится в корне SearchRequest)
                onChange={(e) => realEstateStore.setFilter('search_query', e.target.value || undefined)}
                className="w-full pl-10 p-2.5 border border-gray-300 rounded-lg outline-none focus:border-blue-500 focus:ring-1 focus:ring-blue-500 bg-gray-50 focus:bg-white transition-all"
              />
            </div>
            <p className="text-[11px] text-gray-400 mt-1.5 ml-1">
              Ищет совпадения в заголовке, описании и характеристиках объявления
            </p>
          </FilterSection>
        </div>
        
        {/* Футер модалки с кнопками (прилипает к низу) */}
        <div className="p-4 bg-white border-t flex justify-between items-center">
          <button 
            onClick={() => realEstateStore.resetCategorySpecificFilters()}
            className="text-gray-600 hover:text-red-500 font-medium px-4 py-2 rounded-lg hover:bg-gray-100 transition-colors"
          >
            Сбросить
          </button>

          <button 
            onClick={onApply}
            disabled={isCountLoading || !isFiltersValid}
            className={`p-3 px-8 rounded-lg font-semibold transition-all min-w-[180px] ${
                !isFiltersValid || isCountLoading
                  ? 'bg-gray-300 text-gray-500 cursor-not-allowed' 
                  : 'bg-blue-600 text-white hover:bg-blue-700'
              }`}
          >
            { !isFiltersValid ? 'Применить' : isCountLoading ? 'Подсчет...' : `Применить (${totalCount})`}
          </button>
        </div>
      </div>
    </div>
  );
});