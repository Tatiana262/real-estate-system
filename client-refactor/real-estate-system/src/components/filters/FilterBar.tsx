// src/components/filters/FilterBar.tsx
import { observer } from 'mobx-react-lite';
import { useStore } from '../../stores/RootStore';
import { AutocompleteInput } from '../ui/AutocompleteInput';
import { PriceSelector } from './PriceSelector';
import type { CategoryType, DealType } from '../../types/realEstate';

interface FilterBarProps {
  onSearchClick: () => void;
  showExtendedButton?: boolean;
  onOpenExtended?: () => void;
  variant?: 'vertical' | 'horizontal';
}

export const FilterBar = observer(({ 
    onSearchClick, 
    showExtendedButton, 
    onOpenExtended,
    variant = 'vertical'
 }: FilterBarProps) => {
  const { realEstateStore } = useStore();
  const { activeFiltersCount, filters, commonDicts,locationsDicts, totalCount, isCountLoading, isLocationsLoading, isFiltersValid } = realEstateStore;

  const isDistrictLocalityDisabled = !filters.region;
  const isSubdistrictDisabled = !filters.locality && !filters.district;

    if (!commonDicts) return <div className="h-16 bg-gray-200 animate-pulse rounded-lg"></div>;

    if (variant === 'horizontal') {
        return (
          <div className="flex flex-wrap items-center gap-3 p-3 bg-white rounded-lg shadow-sm border border-gray-200">
            <select 
              className="p-2 border rounded-md outline-none bg-gray-50 focus:border-blue-500 w-[140px]"
              value={filters.category} 
              onChange={(e) => realEstateStore.setFilter('category', e.target.value as any)}
            >
              {commonDicts.categories.map(c => <option key={c.sys_name} value={c.sys_name}>{c.title_ru}</option>)}
            </select>
    
            <select 
              className="p-2 border rounded-md outline-none bg-gray-50 focus:border-blue-500 w-[140px]"
              value={filters.deal_type || ''} 
              onChange={(e) => realEstateStore.setFilter('deal_type', e.target.value as any)}
            >
              {commonDicts.deal_types.map(d => <option key={d.sys_name} value={d.sys_name}>{d.title_ru}</option>)}
            </select>
    
            <select 
              className="p-2 border rounded-md outline-none bg-gray-50 focus:border-blue-500 w-[180px]"
              value={filters.region || ''} 
              onChange={(e) => realEstateStore.setFilter('region', e.target.value || undefined)}
            >
              <option value="">Вся Беларусь</option>
              {commonDicts.regions.map(r => <option key={r.sys_name} value={r.sys_name}>{r.title_ru}</option>)}
            </select>
            
            <div className="w-[230px]">
                <AutocompleteInput
                    placeholder="Район/областной город"
                    value={filters.district || ''}
                    onChange={(val) => realEstateStore.setFilter('district', val || undefined)}
                    options={locationsDicts.districts}
                    isLoading={isLocationsLoading}
                    disabled={isDistrictLocalityDisabled}
                />
            </div>

            <div className="w-[230px]">
              <AutocompleteInput
                    placeholder="Районный город"
                    value={filters.locality || ''}
                    onChange={(val) => realEstateStore.setFilter('locality', val || undefined)}
                    options={locationsDicts.localities}
                    isLoading={isLocationsLoading}
                    disabled={isDistrictLocalityDisabled}
                />
            </div>

            <PriceSelector dropDirection="down" />
    
            {/* Распорка, чтобы оттолкнуть кнопки вправо */}
            <div className="flex-grow"></div>
    
            {/* Кнопка "Фильтры" */}
            {showExtendedButton && (
            <button 
                onClick={onOpenExtended} 
                className="relative p-2 px-4 text-blue-600 border border-blue-600 rounded-md hover:bg-blue-50 transition-colors"
            >
                Фильтры
                {/* Вот и сам бейдж! Показываем его, только если есть активные фильтры */}
                {activeFiltersCount > 0 && (
                <span 
                    className="absolute -top-2 -right-2 bg-blue-600 text-white text-xs font-bold rounded-full h-5 w-5 flex items-center justify-center border-2 border-white"
                >
                    {activeFiltersCount}
                </span>
                )}
            </button>
            )}
    
            {/* Кнопка "Найти" */}
            <button 
                onClick={onSearchClick} 
                disabled={isCountLoading || !isFiltersValid}
                className={`p-3 px-8 rounded-lg font-semibold transition-all min-w-[180px] ${
                    !isFiltersValid || isCountLoading
                      ? 'bg-gray-300 text-gray-500 cursor-not-allowed' 
                      : 'bg-blue-600 text-white hover:bg-blue-700'
                  }`}
            >
              {isCountLoading ? 'Считаем...' : `Показать ${totalCount}`}
            </button>
          </div>
        );
    }

  return (
    <div className="w-full max-w-3xl mx-auto p-6 bg-white rounded-2xl shadow-xl flex flex-col gap-4">
      
      {/* --- Категория и Тип сделки --- */}
      <div className="grid grid-cols-2 gap-4 z-50">
        <select 
          className="w-full p-3 border rounded-lg outline-none bg-gray-50 focus:border-blue-500 focus:bg-white transition-colors cursor-pointer"
          value={filters.category} 
          onChange={(e) => realEstateStore.setFilter('category', e.target.value as CategoryType)}
        >
          {commonDicts.categories.map(c => (
            <option key={c.sys_name} value={c.sys_name}>{c.title_ru}</option>
          ))}
        </select>

        <select 
          className="w-full p-3 border rounded-lg outline-none bg-gray-50 focus:border-blue-500 focus:bg-white transition-colors cursor-pointer"
          value={filters.deal_type || ''} 
          onChange={(e) => realEstateStore.setFilter('deal_type', e.target.value as DealType)}
        >
          {commonDicts.deal_types.map(d => (
            <option key={d.sys_name} value={d.sys_name}>{d.title_ru}</option>
          ))}
        </select>
      </div>


      {/* --- Область и Район/Город --- */}
      <div className="grid grid-cols-2 gap-4 z-40">
        <select 
          className="w-full p-3 border rounded-lg outline-none bg-gray-50 focus:border-blue-500 focus:bg-white transition-colors cursor-pointer"
          value={filters.region || ''} 
          onChange={(e) => realEstateStore.setFilter('region', e.target.value || undefined)}
        >
          <option value="">Вся Беларусь</option>
          {commonDicts.regions.map(r => (
            <option key={r.sys_name} value={r.sys_name}>{r.title_ru}</option>
          ))}
        </select>

        
      </div>


     {/* --- СТРОКА 3: Населенный пункт, Район города, Микрорайон --- */}
     <div className="grid grid-cols-2 gap-4 z-30">

     <AutocompleteInput
          placeholder="Район/областной город"
          value={filters.district || ''}
          onChange={(val) => realEstateStore.setFilter('district', val || undefined)}
          options={locationsDicts.districts}
          isLoading={isLocationsLoading}
          disabled={isDistrictLocalityDisabled}
        />

        <AutocompleteInput
          placeholder="Районный город"
          value={filters.locality || ''}
          onChange={(val) => realEstateStore.setFilter('locality', val || undefined)}
          options={locationsDicts.localities}
          isLoading={isLocationsLoading}
          disabled={isDistrictLocalityDisabled}
        />
      </div>

      <div className="grid grid-cols-2 gap-4 relative z-20">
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


      
      {/* --- СТРОКА 4: Цена, (Детали) и Кнопка "Найти" --- */}
      {/* justify-between расталкивает элементы по краям */}
      <div className="flex justify-between items-center pt-2 mt-2 border-t border-gray-100 z-10">
        
        <PriceSelector dropDirection="down" />

        {/* Правый блок с кнопками (Детали + Показать) */}
        <div className="flex items-center gap-3">
          <button 
            onClick={onSearchClick}
            className="p-3 px-8 bg-blue-600 text-white rounded-lg hover:bg-blue-700 active:scale-95 transition-all font-semibold shadow-md min-w-[180px]"
            disabled={isCountLoading}
          >
            {isCountLoading ? 'Считаем...' : `Показать ${totalCount}`}
          </button>
        </div>

      </div>

    </div>
  );
});