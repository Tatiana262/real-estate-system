import { observer } from 'mobx-react-lite';
import { useStore } from '../../../stores/RootStore';
import type { NewBuildingFilters } from '../../../types/realEstate';
import { RangeInput } from '../../ui/RangeInput';
import { sortDictWithOtherLast } from '../../../utils/formatters';
import { Search } from 'lucide-react';

const FilterSection: React.FC<{ title: string; children: React.ReactNode }> = ({ title, children }) => (
  <div className="mb-6">
    <h3 className="text-lg font-semibold mb-3 text-gray-800 border-b pb-2">{title}</h3>
    {children}
  </div>
);

export const NewBuildingSpecificFilters = observer(() => {
  const { realEstateStore } = useStore();
  const { categoryDicts, filters } = realEstateStore;
  const nbf = (filters.category_specific_filters || {}) as NewBuildingFilters;

  const handleMultiSelect = (key: keyof NewBuildingFilters, value: string | number) => {
    const currentValues = (nbf[key] as any[]) || [];
    const newValues = currentValues.includes(value)
      ? currentValues.filter((v) => v !== value)
      : [...currentValues, value];
    realEstateStore.setNewBuildingFilter(key, newValues.length > 0 ? newValues : undefined);
  };

  return (
    <>
      {/* 1. ЗАСТРОЙЩИК И СРОК СДАЧИ */}
      <FilterSection title="О проекте">
        <div className="flex flex-col gap-6">
          
          {/* Поиск по застройщику */}
          <div>
            <label className="block text-xs font-bold text-gray-400 uppercase mb-2 tracking-wider">
              Застройщик
            </label>
            <div className="relative md:w-1/2">
              <div className="absolute inset-y-0 left-0 pl-3 flex items-center pointer-events-none">
                <Search size={16} className="text-gray-400" />
              </div>
              <input
                type="text"
                placeholder="Введите название..."
                value={nbf.developer_name || ''}
                onChange={(e) => realEstateStore.setNewBuildingFilter('developer_name', e.target.value || undefined)}
                className="w-full pl-9 p-2.5 border border-gray-300 rounded-lg outline-none focus:border-blue-500 focus:ring-1 focus:ring-blue-500 transition-all text-sm"
              />
            </div>
          </div>

          {/* Год сдачи */}
          <div className="md:w-1/2">
            <RangeInput 
              label="Год сдачи"
              minValue={nbf.deadline_year_min} maxValue={nbf.deadline_year_max}
              onMinChange={(val) => realEstateStore.setNewBuildingFilter('deadline_year_min', val)}
              onMaxChange={(val) => realEstateStore.setNewBuildingFilter('deadline_year_max', val)}
            />
          </div>

        </div>
      </FilterSection>

      {/* 2. УСЛОВИЯ СДЕЛКИ И СТАТУС */}
      <FilterSection title="Условия и статус">
        <div className="flex flex-wrap gap-4">
          
          <label className="flex items-center gap-2 cursor-pointer p-2 bg-blue-50 rounded-lg border border-blue-100 hover:bg-blue-100/50 transition-colors">
            <input 
              type="checkbox" 
              className="h-5 w-5 text-blue-600 rounded"
              checked={!!nbf.is_completed}
              onChange={(e) => realEstateStore.setNewBuildingFilter('is_completed', e.target.checked || undefined)}
            />
            <span className="font-medium text-blue-900 text-sm">Дом сдан</span>
          </label>

          <label className="flex items-center gap-2 cursor-pointer p-2 bg-gray-50 rounded-lg border border-gray-200 hover:bg-gray-100 transition-colors">
            <input 
              type="checkbox" 
              className="h-5 w-5 text-blue-600 rounded"
              checked={!!nbf.is_share_participation}
              onChange={(e) => realEstateStore.setNewBuildingFilter('is_share_participation', e.target.checked || undefined)}
            />
            <span className="font-medium text-gray-700 text-sm">Долевое строительство</span>
          </label>

        </div>
      </FilterSection>

      {/* 3. МАТЕРИАЛЫ */}
      {categoryDicts?.wall_materials && categoryDicts.wall_materials.length > 0 && (
        <FilterSection title="Характеристики здания">
          <div>
            <h4 className="font-semibold text-xs text-gray-400 uppercase mb-3 tracking-wider">
              Материал стен
            </h4>
            <div className="grid grid-cols-1 md:grid-cols-2 gap-y-2.5">
              {sortDictWithOtherLast(categoryDicts.wall_materials).map(item => (
                <label key={item.sys_name} className="flex items-center gap-3 cursor-pointer text-sm hover:text-blue-600 transition-colors w-fit">
                  <input 
                    type="checkbox" 
                    className="h-4 w-4 rounded border-gray-300 text-blue-600 focus:ring-blue-500"
                    checked={nbf.wall_materials?.includes(item.sys_name)} 
                    onChange={() => handleMultiSelect('wall_materials', item.sys_name)} 
                  /> 
                  {item.title_ru}
                </label>
              ))}
            </div>
          </div>
        </FilterSection>
      )}
    </>
  );
});