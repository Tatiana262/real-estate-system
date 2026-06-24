import { observer } from 'mobx-react-lite';
import { useStore } from '../../../stores/RootStore';
import type { GarageFilters } from '../../../types/realEstate';
import { RangeInput } from '../../ui/RangeInput';
import { sortDictWithOtherLast } from '../../../utils/formatters'; 

const FilterSection: React.FC<{ title: string; children: React.ReactNode }> = ({ title, children }) => (
  <div className="mb-6">
    <h3 className="text-lg font-semibold mb-3 text-gray-800 border-b pb-2">{title}</h3>
    {children}
  </div>
);

export const GarageSpecificFilters = observer(() => {
  const { realEstateStore } = useStore();
  const { categoryDicts, filters } = realEstateStore;
  const gf = (filters.category_specific_filters || {}) as GarageFilters;

  const handleMultiSelect = (key: keyof GarageFilters, value: string | number) => {
    const currentValues = (gf[key] as any[]) || [];
    const newValues = currentValues.includes(value)
      ? currentValues.filter((v) => v !== value)
      : [...currentValues, value];
    realEstateStore.setGarageFilter(key, newValues.length > 0 ? newValues : undefined);
  };

  return (
    <>
      {/* 1. ГЛАВНОЕ: ТИП ГАРАЖА ИЛИ ПАРКОВКИ */}
      <FilterSection title="Тип объекта">
        <div className="flex flex-col gap-5">
          
          {/* Тип гаража */}
          {categoryDicts?.garage_types && categoryDicts.garage_types.length > 0 && (
            <div>
              <h4 className="font-semibold text-xs text-gray-400 uppercase mb-2 tracking-wider">Тип гаража</h4>
              <div className="flex flex-wrap gap-2">
                {sortDictWithOtherLast(categoryDicts.garage_types).map(item => (
                  <button 
                    key={item.sys_name}
                    onClick={() => handleMultiSelect('garage_types', item.sys_name)}
                    className={`px-4 py-2 border rounded-full text-sm font-medium transition-colors ${
                      gf.garage_types?.includes(item.sys_name)
                        ? 'bg-blue-600 text-white border-blue-600'
                        : 'bg-white text-gray-700 hover:bg-gray-100'
                    }`}
                  >
                    {item.title_ru}
                  </button>
                ))}
              </div>
            </div>
          )}

          {/* Тип машиноместа */}
          {categoryDicts?.parking_types && categoryDicts.parking_types.length > 0 && (
            <div>
              <h4 className="font-semibold text-xs text-gray-400 uppercase mb-2 tracking-wider">Тип машиноместа</h4>
              <div className="flex flex-wrap gap-2">
                {sortDictWithOtherLast(categoryDicts.parking_types).map(item => (
                  <button 
                    key={item.sys_name}
                    onClick={() => handleMultiSelect('parking_types', item.sys_name)}
                    className={`px-4 py-2 border rounded-full text-sm font-medium transition-colors ${
                      gf.parking_types?.includes(item.sys_name)
                        ? 'bg-blue-600 text-white border-blue-600'
                        : 'bg-white text-gray-700 hover:bg-gray-100'
                    }`}
                  >
                    {item.title_ru}
                  </button>
                ))}
              </div>
            </div>
          )}
        </div>
      </FilterSection>

      {/* 2. ПЛОЩАДЬ */}
      <FilterSection title="Площадь">
        <div className="md:w-1/2 md:pr-3">
          <RangeInput 
            label="Общая площадь, м²"
            minValue={gf.area_total_min} maxValue={gf.area_total_max}
            onMinChange={(val) => realEstateStore.setGarageFilter('area_total_min', val)}
            onMaxChange={(val) => realEstateStore.setGarageFilter('area_total_max', val)}
          />
        </div>
      </FilterSection>

      {/* 3. КОММУНИКАЦИИ */}
      <FilterSection title="Удобства и коммуникации">
        
        {/* Чекбоксы: Электричество и Вода */}
        <div className="flex flex-wrap gap-4 mb-5">
          <label className="flex items-center gap-2 cursor-pointer p-2 bg-blue-50 rounded-lg border border-blue-100 hover:bg-blue-100/50 transition-colors">
            <input 
              type="checkbox" 
              className="h-5 w-5 text-blue-600 rounded"
              checked={!!gf.has_electricity}
              onChange={(e) => realEstateStore.setGarageFilter('has_electricity', e.target.checked || undefined)}
            />
            <span className="font-medium text-blue-900 text-sm">Есть электричество</span>
          </label>
          
          <label className="flex items-center gap-2 cursor-pointer p-2 bg-blue-50 rounded-lg border border-blue-100 hover:bg-blue-100/50 transition-colors">
            <input 
              type="checkbox" 
              className="h-5 w-5 text-blue-600 rounded"
              checked={!!gf.has_water}
              onChange={(e) => realEstateStore.setGarageFilter('has_water', e.target.checked || undefined)}
            />
            <span className="font-medium text-blue-900 text-sm">Есть вода</span>
          </label>
        </div>

        {/* Словари: Отопление */}
        {categoryDicts?.heating_types && categoryDicts.heating_types.length > 0 && (
          <div className="grid grid-cols-1 gap-y-6">
            <div>
              <h4 className="font-semibold text-xs text-gray-400 uppercase mb-3 tracking-wider">
                Отопление
              </h4>
              <div className="flex flex-col gap-y-2.5">
                {sortDictWithOtherLast(categoryDicts.heating_types).map(item => (
                  <label key={item.sys_name} className="flex items-center gap-3 cursor-pointer text-sm hover:text-blue-600 transition-colors w-fit">
                    <input 
                      type="checkbox" 
                      className="h-4 w-4 rounded border-gray-300 text-blue-600 focus:ring-blue-500"
                      checked={gf.heating_types?.includes(item.sys_name)} 
                      onChange={() => handleMultiSelect('heating_types', item.sys_name)} 
                    /> 
                    {item.title_ru}
                  </label>
                ))}
              </div>
            </div>
          </div>
        )}
        
      </FilterSection>
    </>
  );
});