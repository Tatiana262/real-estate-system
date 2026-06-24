import { observer } from 'mobx-react-lite';
import { useStore } from '../../../stores/RootStore';
import type { HouseFilters } from '../../../types/realEstate';
import { RangeInput } from '../../ui/RangeInput';
import { sortDictWithOtherLast } from '../../../utils/formatters'; 

const FilterSection: React.FC<{ title: string; children: React.ReactNode }> = ({ title, children }) => (
  <div className="mb-6">
    <h3 className="text-lg font-semibold mb-3 text-gray-800 border-b pb-2">{title}</h3>
    {children}
  </div>
);

export const HouseSpecificFilters = observer(() => {
  const { realEstateStore } = useStore();
  const { categoryDicts, filters } = realEstateStore;
  const hf = (filters.category_specific_filters || {}) as HouseFilters;

  const handleMultiSelect = (key: keyof HouseFilters, value: string | number) => {
    const currentValues = (hf[key] as any[]) || [];
    const newValues = currentValues.includes(value)
      ? currentValues.filter((v) => v !== value)
      : [...currentValues, value];
    realEstateStore.setHouseFilter(key, newValues.length > 0 ? newValues : undefined);
  };

  return (
    <>
      {/* 1. ГЛАВНОЕ: ТИП ДОМА */}
      {categoryDicts?.house_types && (
        <FilterSection title="Тип объекта">
          <div className="flex flex-wrap gap-2">
            {sortDictWithOtherLast(categoryDicts.house_types).map(item => (
              <button 
                key={item.sys_name}
                onClick={() => handleMultiSelect('house_types', item.sys_name)}
                className={`px-4 py-2 border rounded-full text-sm font-medium transition-colors ${
                  hf.house_types?.includes(item.sys_name)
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

      {/* 2. КОМНАТЫ */}
      <FilterSection title="Количество комнат">
        <div className="flex flex-wrap gap-2">
          {[1, 2, 3, 4, '5+'].map(num => (
            <button 
              key={num}
              onClick={() => handleMultiSelect('rooms', parseInt(num.toString()))}
              className={`px-4 py-2 border rounded-full text-sm font-medium transition-colors ${
                hf.rooms?.includes(parseInt(num.toString()))
                  ? 'bg-blue-600 text-white border-blue-600'
                  : 'bg-white text-gray-700 hover:bg-gray-100'
              }`}
            >
              {num}
            </button>
          ))}
        </div>
      </FilterSection>

      {/* 3. ПЛОЩАДЬ */}
      <FilterSection title="Площадь">
        <div className="grid grid-cols-1 md:grid-cols-2 gap-x-6 gap-y-4">
          <RangeInput 
            label="Площадь участка, соток"
            minValue={hf.area_plot_min} maxValue={hf.area_plot_max}
            onMinChange={(val) => realEstateStore.setHouseFilter('area_plot_min', val)}
            onMaxChange={(val) => realEstateStore.setHouseFilter('area_plot_max', val)}
          />
          <RangeInput 
            label="Общая площадь, м²"
            minValue={hf.area_total_min} maxValue={hf.area_total_max}
            onMinChange={(val) => realEstateStore.setHouseFilter('area_total_min', val)}
            onMaxChange={(val) => realEstateStore.setHouseFilter('area_total_max', val)}
          />
          <RangeInput 
            label="Жилая площадь, м²"
            minValue={hf.area_living_min} maxValue={hf.area_living_max}
            onMinChange={(val) => realEstateStore.setHouseFilter('area_living_min', val)}
            onMaxChange={(val) => realEstateStore.setHouseFilter('area_living_max', val)}
          />
          <RangeInput 
            label="Площадь кухни, м²"
            minValue={hf.area_kitchen_min} maxValue={hf.area_kitchen_max}
            onMinChange={(val) => realEstateStore.setHouseFilter('area_kitchen_min', val)}
            onMaxChange={(val) => realEstateStore.setHouseFilter('area_kitchen_max', val)}
          />
        </div>
      </FilterSection>

      {/* 4. О ДОМЕ */}
      <FilterSection title="О доме">
        <div className="grid grid-cols-1 md:grid-cols-2 gap-x-6 gap-y-4">
          <RangeInput 
            label="Этажность дома"
            minValue={hf.building_floors_min} maxValue={hf.building_floors_max}
            onMinChange={(val) => realEstateStore.setHouseFilter('building_floors_min', val)}
            onMaxChange={(val) => realEstateStore.setHouseFilter('building_floors_max', val)}
          />
          <RangeInput 
            label="Год постройки"
            minValue={hf.year_built_min} maxValue={hf.year_built_max}
            onMinChange={(val) => realEstateStore.setHouseFilter('year_built_min', val)}
            onMaxChange={(val) => realEstateStore.setHouseFilter('year_built_max', val)}
          />
          <RangeInput 
            label="Готовность, %"
            minValue={hf.completion_percent_min} maxValue={hf.completion_percent_max}
            minPlaceholder="0" maxPlaceholder="100"
            onMinChange={(val) => realEstateStore.setHouseFilter('completion_percent_min', val)}
            onMaxChange={(val) => realEstateStore.setHouseFilter('completion_percent_max', val)}
          />
        </div>
      </FilterSection>

      {/* 5. МАТЕРИАЛЫ И КОММУНИКАЦИИ */}
      <FilterSection title="Особенности и коммуникации">
        
        {/* Чекбоксы: Электричество и Вода (Они в Go имеют тип *bool) */}
        <div className="flex gap-4 mb-5">
          <label className="flex items-center gap-2 cursor-pointer p-2 bg-blue-50 rounded-lg border border-blue-100">
            <input 
              type="checkbox" 
              className="h-5 w-5 text-blue-600 rounded"
              checked={!!hf.has_electricity}
              onChange={(e) => realEstateStore.setHouseFilter('has_electricity', e.target.checked || undefined)}
            />
            <span className="font-medium text-blue-900 text-sm">Есть электричество</span>
          </label>
          
          <label className="flex items-center gap-2 cursor-pointer p-2 bg-blue-50 rounded-lg border border-blue-100">
            <input 
              type="checkbox" 
              className="h-5 w-5 text-blue-600 rounded"
              checked={!!hf.has_hot_water}
              onChange={(e) => realEstateStore.setHouseFilter('has_hot_water', e.target.checked || undefined)}
            />
            <span className="font-medium text-blue-900 text-sm">Горячая вода</span>
          </label>
        </div>

        {/* Словари (массивы) */}
        <div className="grid grid-cols-2 md:grid-cols-3 gap-x-6 gap-y-6">
          {[
            { label: 'Материал стен', key: 'wall_materials', dict: categoryDicts?.wall_materials },
            { label: 'Материал крыши', key: 'roof_materials', dict: categoryDicts?.roof_materials },
            { label: 'Водопровод', key: 'water_types', dict: categoryDicts?.water_types },
            { label: 'Отопление', key: 'heating_types', dict: categoryDicts?.heating_types },
            { label: 'Канализация', key: 'sewage_types', dict: categoryDicts?.sewage_types },
            { label: 'Газ', key: 'gas_types', dict: categoryDicts?.gas_types },
            { label: 'Ремонт', key: 'repair_types', dict: categoryDicts?.repair_types },
            { label: 'Санузел', key: 'bathroom_types', dict: categoryDicts?.bathroom_types },
            { label: 'Право на землю', key: 'land_rights', dict: categoryDicts?.land_rights },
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
                    checked={(hf[section.key as keyof HouseFilters] as string[])?.includes(item.sys_name)} 
                    onChange={() => handleMultiSelect(section.key as keyof HouseFilters, item.sys_name)} 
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