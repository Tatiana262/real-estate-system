import { observer } from 'mobx-react-lite';
import { useStore } from '../../../stores/RootStore';
import type { CommercialFilters } from '../../../types/realEstate';
import { RangeInput } from '../../ui/RangeInput';
import { sortDictWithOtherLast } from '../../../utils/formatters'; 

const FilterSection: React.FC<{ title: string; children: React.ReactNode }> = ({ title, children }) => (
  <div className="mb-6">
    <h3 className="text-lg font-semibold mb-3 text-gray-800 border-b pb-2">{title}</h3>
    {children}
  </div>
);

export const CommercialSpecificFilters = observer(() => {
  const { realEstateStore } = useStore();
  const { categoryDicts, filters } = realEstateStore;
  const cf = (filters.category_specific_filters || {}) as CommercialFilters;

  const handleMultiSelect = (key: keyof CommercialFilters, value: string | number) => {
    const currentValues = (cf[key] as any[]) || [];
    const newValues = currentValues.includes(value)
      ? currentValues.filter((v) => v !== value)
      : [...currentValues, value];
    realEstateStore.setCommercialFilter(key, newValues.length > 0 ? newValues : undefined);
  };

  return (
    <>
      {/* 1. ГЛАВНОЕ: ТИП КОММЕРЧЕСКОЙ НЕДВИЖИМОСТИ */}
      {categoryDicts?.commercial_types && (
        <FilterSection title="Назначение помещения">
          <div className="flex flex-wrap gap-2">
            {categoryDicts.commercial_types.map(item => (
              <button 
                key={item.sys_name}
                onClick={() => handleMultiSelect('commercial_types', item.sys_name)}
                className={`px-4 py-2 border rounded-full text-sm font-medium transition-colors ${
                  cf.commercial_types?.includes(item.sys_name)
                    ? 'bg-blue-600 text-white border-blue-600'
                    : 'bg-white text-gray-700 hover:bg-gray-100'
                }`}
              >
                {item.title_ru}
              </button>
            ))}
          </div>
        </FilterSection>
      )}

      {/* 2. ПЛОЩАДЬ, ЭТАЖ И КОМНАТЫ */}
      <FilterSection title="Параметры помещения">
        <div className="flex flex-col gap-y-4">
          {/* Первая строка: Площадь и Этаж */}
          <div className="grid grid-cols-1 md:grid-cols-2 gap-x-6 gap-y-4">
            <RangeInput 
              label="Общая площадь, м²"
              minValue={cf.area_total_min} maxValue={cf.area_total_max}
              onMinChange={(val) => realEstateStore.setCommercialFilter('area_total_min', val)}
              onMaxChange={(val) => realEstateStore.setCommercialFilter('area_total_max', val)}
            />
            <RangeInput 
              label="Этаж"
              minValue={cf.floor_min} maxValue={cf.floor_max}
              onMinChange={(val) => realEstateStore.setCommercialFilter('floor_min', val)}
              onMaxChange={(val) => realEstateStore.setCommercialFilter('floor_max', val)}
            />
          </div>

          {/* Вторая строка: Комнаты (ограничим ширину, чтобы не растягивалась на весь экран) */}
          <div className="md:w-1/2 md:pr-3">
            <RangeInput 
              label="Количество помещений"
              minValue={cf.rooms_min} maxValue={cf.rooms_max}
              onMinChange={(val) => realEstateStore.setCommercialFilter('rooms_min', val)}
              onMaxChange={(val) => realEstateStore.setCommercialFilter('rooms_max', val)}
            />
          </div>
        </div>
      </FilterSection>

      {/* 3. ЮРИДИЧЕСКИЕ И ТЕХНИЧЕСКИЕ ОСОБЕННОСТИ */}
      <FilterSection title="Удобства и коммуникации">
        
        {/* Чекбоксы (Boolean поля) */}
        <div className="flex flex-wrap gap-4 mb-5">
          <label className="flex items-center gap-2 cursor-pointer p-2 bg-blue-50 rounded-lg border border-blue-100">
            <input 
              type="checkbox" 
              className="h-5 w-5 text-blue-600 rounded"
              checked={!!cf.provides_legal_address}
              onChange={(e) => realEstateStore.setCommercialFilter('provides_legal_address', e.target.checked || undefined)}
            />
            <span className="font-medium text-blue-900 text-sm">Юридический адрес</span>
          </label>
          <label className="flex items-center gap-2 cursor-pointer p-2 bg-gray-50 rounded-lg border border-gray-200 hover:bg-gray-100 transition-colors">
            <input 
              type="checkbox" 
              className="h-5 w-5 text-blue-600 rounded"
              checked={!!cf.has_electricity}
              onChange={(e) => realEstateStore.setCommercialFilter('has_electricity', e.target.checked || undefined)}
            />
            <span className="font-medium text-gray-700 text-sm">Электричество</span>
          </label>
          <label className="flex items-center gap-2 cursor-pointer p-2 bg-gray-50 rounded-lg border border-gray-200 hover:bg-gray-100 transition-colors">
            <input 
              type="checkbox" 
              className="h-5 w-5 text-blue-600 rounded"
              checked={!!cf.has_water}
              onChange={(e) => realEstateStore.setCommercialFilter('has_water', e.target.checked || undefined)}
            />
            <span className="font-medium text-gray-700 text-sm">Водоснабжение</span>
          </label>
          <label className="flex items-center gap-2 cursor-pointer p-2 bg-gray-50 rounded-lg border border-gray-200 hover:bg-gray-100 transition-colors">
            <input 
              type="checkbox" 
              className="h-5 w-5 text-blue-600 rounded"
              checked={!!cf.has_heating}
              onChange={(e) => realEstateStore.setCommercialFilter('has_heating', e.target.checked || undefined)}
            />
            <span className="font-medium text-gray-700 text-sm">Отопление</span>
          </label>
          <label className="flex items-center gap-2 cursor-pointer p-2 bg-gray-50 rounded-lg border border-gray-200 hover:bg-gray-100 transition-colors">
            <input 
              type="checkbox" 
              className="h-5 w-5 text-blue-600 rounded"
              checked={!!cf.has_sewage}
              onChange={(e) => realEstateStore.setCommercialFilter('has_sewage', e.target.checked || undefined)}
            />
            <span className="font-medium text-gray-700 text-sm">Канализация</span>
          </label>
        </div>

        {/* Словари (массивы) */}
        <div className="grid grid-cols-1 gap-y-6">
          {[
            { label: 'Ремонт', key: 'repair_types', dict: categoryDicts?.repair_types },
          ].map(section => (
            <div key={section.key}>
              <h4 className="font-semibold text-xs text-gray-400 uppercase mb-3 tracking-wider">
                {section.label}
              </h4>
              <div className="flex flex-col gap-y-2.5">
                {sortDictWithOtherLast(section.dict).map(item => (
                  <label key={item.sys_name} className="flex items-center gap-3 cursor-pointer text-sm hover:text-blue-600 transition-colors w-fit">
                    <input 
                      type="checkbox" 
                      className="h-4 w-4 rounded border-gray-300 text-blue-600 focus:ring-blue-500"
                      checked={(cf[section.key as keyof CommercialFilters] as string[])?.includes(item.sys_name)} 
                      onChange={() => handleMultiSelect(section.key as keyof CommercialFilters, item.sys_name)} 
                    /> 
                    {item.title_ru}
                  </label>
                ))}
              </div>
            </div>
          ))}
        </div>
      </FilterSection>
    </>
  );
});