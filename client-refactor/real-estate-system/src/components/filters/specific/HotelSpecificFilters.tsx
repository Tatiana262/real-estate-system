import { observer } from 'mobx-react-lite';
import { useStore } from '../../../stores/RootStore';
import type { HotelFilters } from '../../../types/realEstate';
import { RangeInput } from '../../ui/RangeInput';
import { sortDictWithOtherLast } from '../../../utils/formatters';

const FilterSection: React.FC<{ title: string; children: React.ReactNode }> = ({ title, children }) => (
  <div className="mb-6">
    <h3 className="text-lg font-semibold mb-3 text-gray-800 border-b pb-2">{title}</h3>
    {children}
  </div>
);

export const HotelSpecificFilters = observer(() => {
  const { realEstateStore } = useStore();
  const { categoryDicts, filters } = realEstateStore;
  const htf = (filters.category_specific_filters || {}) as HotelFilters;

  const handleMultiSelect = (key: keyof HotelFilters, value: string | number) => {
    const currentValues = (htf[key] as any[]) || [];
    const newValues = currentValues.includes(value)
      ? currentValues.filter((v) => v !== value)
      : [...currentValues, value];
    realEstateStore.setHotelFilter(key, newValues.length > 0 ? newValues : undefined);
  };

  return (
    <>
      {/* 1. ТИП ОБЪЕКТА */}
      {categoryDicts?.hotel_types && categoryDicts.hotel_types.length > 0 && (
        <FilterSection title="Тип размещения">
          <div className="flex flex-wrap gap-2">
            {sortDictWithOtherLast(categoryDicts.hotel_types).map(item => (
              <button 
                key={item.sys_name}
                onClick={() => handleMultiSelect('hotel_types', item.sys_name)}
                className={`px-4 py-2 border rounded-full text-sm font-medium transition-colors ${
                  htf.hotel_types?.includes(item.sys_name)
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

      {/* 2. ПАРАМЕТРЫ РАЗМЕЩЕНИЯ */}
      <FilterSection title="Параметры и вместимость">
        <div className="grid grid-cols-1 md:grid-cols-2 gap-x-6 gap-y-4">
          
          <RangeInput 
            label="Количество номеров (комнат)"
            minValue={htf.rooms_count_min} maxValue={htf.rooms_count_max}
            onMinChange={(val) => realEstateStore.setHotelFilter('rooms_count_min', val)}
            onMaxChange={(val) => realEstateStore.setHotelFilter('rooms_count_max', val)}
          />

          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">
              Вместимость (человек)
            </label>
            <input 
              type="number"
              min="1"
              placeholder="Сколько гостей?"
              value={htf.max_capacity || ''}
              onChange={(e) => realEstateStore.setHotelFilter('max_capacity', e.target.value ? Number(e.target.value) : undefined)}
              className="w-full p-2 border border-gray-300 rounded outline-none focus:border-blue-500 transition-colors"
            />
          </div>

        </div>
      </FilterSection>

      {/* 3. УДОБСТВА */}
      <FilterSection title="Удобства и инфраструктура">
        <div className="flex flex-col gap-3">
          
          <label className="flex items-center gap-2 cursor-pointer p-3 bg-gray-50 rounded-xl border border-gray-200 hover:bg-gray-100 transition-colors w-full sm:w-1/2">
            <input 
              type="checkbox" 
              className="h-5 w-5 text-blue-600 rounded"
              checked={!!htf.has_parking}
              onChange={(e) => realEstateStore.setHotelFilter('has_parking', e.target.checked || undefined)}
            />
            <span className="font-medium text-gray-800 text-sm">Собственная парковка</span>
          </label>

          <label className="flex items-center gap-2 cursor-pointer p-3 bg-gray-50 rounded-xl border border-gray-200 hover:bg-gray-100 transition-colors w-full sm:w-1/2">
            <input 
              type="checkbox" 
              className="h-5 w-5 text-blue-600 rounded"
              checked={!!htf.has_pool}
              onChange={(e) => realEstateStore.setHotelFilter('has_pool', e.target.checked || undefined)}
            />
            <span className="font-medium text-gray-800 text-sm">Бассейн</span>
          </label>

          <label className="flex items-center gap-2 cursor-pointer p-3 bg-gray-50 rounded-xl border border-gray-200 hover:bg-gray-100 transition-colors w-full sm:w-1/2">
            <input 
              type="checkbox" 
              className="h-5 w-5 text-blue-600 rounded"
              checked={!!htf.has_sauna}
              onChange={(e) => realEstateStore.setHotelFilter('has_sauna', e.target.checked || undefined)}
            />
            <span className="font-medium text-gray-800 text-sm">Сауна / Баня</span>
          </label>

        </div>
      </FilterSection>

    </>
  );
});