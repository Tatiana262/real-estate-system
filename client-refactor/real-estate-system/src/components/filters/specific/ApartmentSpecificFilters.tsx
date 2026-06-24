import { observer } from 'mobx-react-lite';
import { useStore } from '../../../stores/RootStore';
import type { ApartmentFilters } from '../../../types/realEstate';
import { RangeInput } from '../../ui/RangeInput';
import { useEffect } from 'react';
import { sortDictWithOtherLast } from '../../../utils/formatters'; 

// Вспомогательный компонент для секций, чтобы не дублировать код
const FilterSection: React.FC<{ title: string; children: React.ReactNode }> = ({ title, children }) => (
  <div className="mb-6">
    <h3 className="text-lg font-semibold mb-3 text-gray-800 border-b pb-2">{title}</h3>
    {children}
  </div>
);

export const ApartmentSpecificFilters = observer(() => {
  const { realEstateStore } = useStore();
  const { categoryDicts } = realEstateStore;
  const af = (realEstateStore.filters.category_specific_filters || {}) as ApartmentFilters;

  useEffect(() => {
    // Загружаем словари только если их еще нет (чтобы не дергать бэкенд лишний раз)
    if (!realEstateStore.categoryDicts) {
        realEstateStore.fetchCategoryDicts('apartment')
        realEstateStore.fetchCount(); 
    }
  }, [realEstateStore]);

  // Универсальный обработчик для полей с множественным выбором (массивы)
  const handleMultiSelect = (key: keyof ApartmentFilters, value: string | number) => {
    const currentValues = (af[key] as any[]) || [];
    const newValues = currentValues.includes(value)
      ? currentValues.filter((v) => v !== value)
      : [...currentValues, value];
    
    // Если массив пуст, отправляем undefined, чтобы бэкенд не видел пустое поле
    realEstateStore.setApartmentFilter(key, newValues.length > 0 ? newValues : undefined);
  };

  return (
    <>
      {/* --- КОМНАТЫ --- */}
      <FilterSection title="Количество комнат">
        <div className="flex flex-wrap gap-2">
          {[1, 2, 3, 4, '5+'].map(num => (
            <button 
              key={num}
              onClick={() => handleMultiSelect('rooms', parseInt(num.toString()))}
              className={`px-4 py-2 border rounded-full text-sm font-medium transition-colors ${
                af.rooms?.includes(parseInt(num.toString()))
                  ? 'bg-blue-600 text-white border-blue-600'
                  : 'bg-white text-gray-700 hover:bg-gray-100'
              }`}
            >
              {num}
            </button>
          ))}
        </div>
      </FilterSection>

      {/* --- ПЛОЩАДЬ, м² --- */}
      <FilterSection title="Площадь, м²">
      <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
          <RangeInput 
            label="Общая"
            minValue={af.area_total_min}
            maxValue={af.area_total_max}
            onMinChange={(val) => realEstateStore.setApartmentFilter('area_total_min', val)}
            onMaxChange={(val) => realEstateStore.setApartmentFilter('area_total_max', val)}
          />
          <RangeInput 
            label="Жилая"
            minValue={af.area_living_min}
            maxValue={af.area_living_max}
            onMinChange={(val) => realEstateStore.setApartmentFilter('area_living_min', val)}
            onMaxChange={(val) => realEstateStore.setApartmentFilter('area_living_max', val)}
          />
          <RangeInput 
            label="Кухня"
            minValue={af.area_kitchen_min}
            maxValue={af.area_kitchen_max}
            onMinChange={(val) => realEstateStore.setApartmentFilter('area_kitchen_min', val)}
            onMaxChange={(val) => realEstateStore.setApartmentFilter('area_kitchen_max', val)}
          />
        </div>
      </FilterSection>

      {/* --- ЭТАЖ --- */}
      <FilterSection title="Дом и этаж">
        <div className="grid grid-cols-1 md:grid-cols-2 gap-4 text-sm">

            <RangeInput 
                label="Этаж"
                minValue={af.floor_min}
                maxValue={af.floor_max}
                onMinChange={(val) => realEstateStore.setApartmentFilter('floor_min', val)}
                onMaxChange={(val) => realEstateStore.setApartmentFilter('floor_max', val)}
            />
            <RangeInput 
                label="Этажность дома"
                minValue={af.building_floors_min}
                maxValue={af.building_floors_max}
                onMinChange={(val) => realEstateStore.setApartmentFilter('building_floors_min', val)}
                onMaxChange={(val) => realEstateStore.setApartmentFilter('building_floors_max', val)}
            />

            <RangeInput 
                label="Год постройки"
                minValue={af.year_built_min} maxValue={af.year_built_max}
                onMinChange={(val) => realEstateStore.setApartmentFilter('year_built_min', val)}
                onMaxChange={(val) => realEstateStore.setApartmentFilter('year_built_max', val)}
            />
            <RangeInput 
                label="Высота потолков, м"
                minValue={af.ceiling_height_min} maxValue={af.ceiling_height_max}
                onMinChange={(val) => realEstateStore.setApartmentFilter('ceiling_height_min', val)}
                onMaxChange={(val) => realEstateStore.setApartmentFilter('ceiling_height_max', val)}
            />    
          
        </div>
      </FilterSection>

     

      <FilterSection title="Дополнительные условия цены">
        <div className="grid grid-cols-1 md:grid-cols-2 gap-6 items-end">
          {/* Цена за м2 (внутри ApartmentFilters) */}
          <RangeInput 
            label="Цена за м², $"
            minValue={af.price_per_m2_usd_min} 
            maxValue={af.price_per_m2_usd_max}
            onMinChange={(val) => realEstateStore.setApartmentFilter('price_per_m2_usd_min', val)}
            onMaxChange={(val) => realEstateStore.setApartmentFilter('price_per_m2_usd_max', val)}
          />          
         
        </div>
      </FilterSection>
      
      {/* --- ОСОБЕННОСТИ (Чекбоксы) --- */}
      <FilterSection title="Особенности">
      <div className="mb-4">
            <label className="flex items-center gap-2 cursor-pointer w-fit">
                <input 
                    type="checkbox" 
                    className="h-5 w-5 text-blue-600 rounded"
                    checked={!!af.is_new_build}
                    onChange={(e) => realEstateStore.setApartmentFilter('is_new_build', e.target.checked || undefined)}
                />
                <span className="font-medium text-gray-700 text-sm">Только новостройки</span>
            </label>
        </div>

        <div className="grid grid-cols-2 gap-x-8 gap-y-6">
          {/* Динамические чекбоксы из справочников */}
          {[
            { label: 'Материал стен', key: 'wall_material_type', dict: categoryDicts?.wall_materials },
            { label: 'Санузел', key: 'bathroom_type', dict: categoryDicts?.bathroom_types },
            { label: 'Ремонт', key: 'repair_type', dict: categoryDicts?.repair_types },
            { label: 'Балкон', key: 'balcony_type', dict: categoryDicts?.balcony_types },
          ].map(section => (
            <div key={section.key}>
              <h4 className="font-semibold text-xs text-gray-400 uppercase mb-2 tracking-wider">
                {section.label}
              </h4>
              {sortDictWithOtherLast(section.dict).map(item => (
                <label key={item.sys_name} className="flex items-center gap-2 cursor-pointer text-sm mb-1.5 hover:text-blue-600 transition-colors">
                  <input 
                    type="checkbox" 
                    className="rounded border-gray-300"
                    checked={(af[section.key as keyof ApartmentFilters] as string[])?.includes(item.sys_name)} 
                    onChange={() => handleMultiSelect(section.key as keyof ApartmentFilters, item.sys_name)} 
                  /> 
                  {item.title_ru}
                </label>
              ))}
            </div>
          ))}
        </div>
        
      </FilterSection>
    </>
  );
});