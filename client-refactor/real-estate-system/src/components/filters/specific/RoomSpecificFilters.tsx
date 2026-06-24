import { observer } from 'mobx-react-lite';
import { useStore } from '../../../stores/RootStore';
import type { RoomFilters } from '../../../types/realEstate';
import { RangeInput } from '../../ui/RangeInput';
import { sortDictWithOtherLast } from '../../../utils/formatters';

const FilterSection: React.FC<{ title: string; children: React.ReactNode }> = ({ title, children }) => (
  <div className="mb-6">
    <h3 className="text-lg font-semibold mb-3 text-gray-800 border-b pb-2">{title}</h3>
    {children}
  </div>
);

export const RoomSpecificFilters = observer(() => {
  const { realEstateStore } = useStore();
  const { categoryDicts, filters } = realEstateStore;
  const rf = (filters.category_specific_filters || {}) as RoomFilters;

  const handleMultiSelect = (key: keyof RoomFilters, value: string | number) => {
    const currentValues = (rf[key] as any[]) || [];
    const newValues = currentValues.includes(value)
      ? currentValues.filter((v) => v !== value)
      : [...currentValues, value];
    realEstateStore.setRoomFilter(key, newValues.length > 0 ? newValues : undefined);
  };

  return (
    <>
      {/* 1. КОМНАТЫ */}
      <FilterSection title="Комнаты">
        <div className="flex flex-col gap-5">
          
          <div>
            <h4 className="font-semibold text-xs text-gray-400 uppercase mb-2 tracking-wider">Сдается / Продается комнат</h4>
            <div className="flex flex-wrap gap-2">
              {[1, 2, 3, 4, '5+'].map(num => (
                <button 
                  key={num}
                  onClick={() => handleMultiSelect('rooms_offered', parseInt(num.toString()))}
                  className={`px-4 py-2 border rounded-full text-sm font-medium transition-colors ${
                    rf.rooms_offered?.includes(parseInt(num.toString()))
                      ? 'bg-blue-600 text-white border-blue-600'
                      : 'bg-white text-gray-700 hover:bg-gray-100'
                  }`}
                >
                  {num}
                </button>
              ))}
            </div>
          </div>

          <div>
            <h4 className="font-semibold text-xs text-gray-400 uppercase mb-2 tracking-wider">Всего комнат в квартире</h4>
            <div className="flex flex-wrap gap-2">
              {[1, 2, 3, 4, '5+'].map(num => (
                <button 
                  key={num}
                  onClick={() => handleMultiSelect('rooms_total', parseInt(num.toString()))}
                  className={`px-4 py-2 border rounded-full text-sm font-medium transition-colors ${
                    rf.rooms_total?.includes(parseInt(num.toString()))
                      ? 'bg-blue-600 text-white border-blue-600'
                      : 'bg-white text-gray-700 hover:bg-gray-100'
                  }`}
                >
                  {num}
                </button>
              ))}
            </div>
          </div>

        </div>
      </FilterSection>

      {/* 2. ПЛОЩАДЬ КОМНАТЫ */}
      <FilterSection title="Площадь">
        <div className="md:w-1/2 md:pr-3">
          <RangeInput 
            label="Площадь комнаты, м²"
            minValue={rf.area_room_min} maxValue={rf.area_room_max}
            onMinChange={(val) => realEstateStore.setRoomFilter('area_room_min', val)}
            onMaxChange={(val) => realEstateStore.setRoomFilter('area_room_max', val)}
          />
        </div>
      </FilterSection>

      {/* 3. ДОМ И ЭТАЖ */}
      <FilterSection title="Дом и этаж">
        <div className="grid grid-cols-1 md:grid-cols-2 gap-x-6 gap-y-4">
          <RangeInput 
            label="Этаж"
            minValue={rf.floor_min} maxValue={rf.floor_max}
            onMinChange={(val) => realEstateStore.setRoomFilter('floor_min', val)}
            onMaxChange={(val) => realEstateStore.setRoomFilter('floor_max', val)}
          />
          <RangeInput 
            label="Этажность дома"
            minValue={rf.building_floors_min} maxValue={rf.building_floors_max}
            onMinChange={(val) => realEstateStore.setRoomFilter('building_floors_min', val)}
            onMaxChange={(val) => realEstateStore.setRoomFilter('building_floors_max', val)}
          />
          <RangeInput 
            label="Год постройки"
            minValue={rf.year_built_min} maxValue={rf.year_built_max}
            onMinChange={(val) => realEstateStore.setRoomFilter('year_built_min', val)}
            onMaxChange={(val) => realEstateStore.setRoomFilter('year_built_max', val)}
          />
        </div>
      </FilterSection>

      {/* 4. ОСОБЕННОСТИ И МАТЕРИАЛЫ */}
      <FilterSection title="Особенности квартиры">
        
        {/* Чекбокс Мебель */}
        <div className="mb-6">
          <label className="flex items-center gap-2 cursor-pointer p-2 bg-blue-50 rounded-lg border border-blue-100 hover:bg-blue-100/50 transition-colors w-fit">
            <input 
              type="checkbox" 
              className="h-5 w-5 text-blue-600 rounded"
              checked={!!rf.has_furniture}
              onChange={(e) => realEstateStore.setRoomFilter('has_furniture', e.target.checked || undefined)}
            />
            <span className="font-medium text-blue-900 text-sm">Есть мебель</span>
          </label>
        </div>

        <div className="grid grid-cols-1 md:grid-cols-2 gap-x-8 gap-y-6">
          {[
            { label: 'Материал стен', key: 'wall_materials', dict: categoryDicts?.wall_materials },
            { label: 'Санузел', key: 'bathroom_types', dict: categoryDicts?.bathroom_types },
            { label: 'Ремонт', key: 'repair_types', dict: categoryDicts?.repair_types },
            { label: 'Балкон', key: 'balcony_types', dict: categoryDicts?.balcony_types },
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
                      checked={(rf[section.key as keyof RoomFilters] as string[])?.includes(item.sys_name)} 
                      onChange={() => handleMultiSelect(section.key as keyof RoomFilters, item.sys_name)} 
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