import { observer } from 'mobx-react-lite';
import { useStore } from '../../../stores/RootStore';
import type { PlotFilters } from '../../../types/realEstate';
import { RangeInput } from '../../ui/RangeInput';
import { sortDictWithOtherLast } from '../../../utils/formatters';

const FilterSection: React.FC<{ title: string; children: React.ReactNode }> = ({ title, children }) => (
  <div className="mb-6">
    <h3 className="text-lg font-semibold mb-3 text-gray-800 border-b pb-2">{title}</h3>
    {children}
  </div>
);

export const PlotSpecificFilters = observer(() => {
  const { realEstateStore } = useStore();
  const { categoryDicts, filters } = realEstateStore;
  const pf = (filters.category_specific_filters || {}) as PlotFilters;

  const handleMultiSelect = (key: keyof PlotFilters, value: string | number) => {
    const currentValues = (pf[key] as any[]) || [];
    const newValues = currentValues.includes(value)
      ? currentValues.filter((v) => v !== value)
      : [...currentValues, value];
    realEstateStore.setPlotFilter(key, newValues.length > 0 ? newValues : undefined);
  };

  return (
    <>
      {/* 1. ПЛОЩАДЬ */}
      <FilterSection title="Площадь">
        <div className="md:w-1/2 md:pr-3">
          <RangeInput 
            label="Площадь участка, соток"
            minValue={pf.area_plot_min} maxValue={pf.area_plot_max}
            onMinChange={(val) => realEstateStore.setPlotFilter('area_plot_min', val)}
            onMaxChange={(val) => realEstateStore.setPlotFilter('area_plot_max', val)}
          />
        </div>
      </FilterSection>

      {/* 2. ПРАВО СОБСТВЕННОСТИ */}
      {categoryDicts?.land_rights && categoryDicts.land_rights.length > 0 && (
        <FilterSection title="Юридические аспекты">
          <div>
            <h4 className="font-semibold text-xs text-gray-400 uppercase mb-3 tracking-wider">
              Право на землю
            </h4>
            <div className="flex flex-col gap-y-2.5">
              {sortDictWithOtherLast(categoryDicts.land_rights).map(item => (
                <label key={item.sys_name} className="flex items-center gap-3 cursor-pointer text-sm hover:text-blue-600 transition-colors w-fit">
                  <input 
                    type="checkbox" 
                    className="h-4 w-4 rounded border-gray-300 text-blue-600 focus:ring-blue-500"
                    checked={pf.land_rights?.includes(item.sys_name)} 
                    onChange={() => handleMultiSelect('land_rights', item.sys_name)} 
                  /> 
                  {item.title_ru}
                </label>
              ))}
            </div>
          </div>
        </FilterSection>
      )}

      {/* 3. КОММУНИКАЦИИ */}
      <FilterSection title="Коммуникации на участке">
        
        {/* Чекбокс: Электричество */}
        <div className="flex flex-wrap gap-4 mb-6">
          <label className="flex items-center gap-2 cursor-pointer p-2 bg-blue-50 rounded-lg border border-blue-100 hover:bg-blue-100/50 transition-colors">
            <input 
              type="checkbox" 
              className="h-5 w-5 text-blue-600 rounded"
              checked={!!pf.has_electricity}
              onChange={(e) => realEstateStore.setPlotFilter('has_electricity', e.target.checked || undefined)}
            />
            <span className="font-medium text-blue-900 text-sm">Есть электричество</span>
          </label>
        </div>

        {/* Словари: Вода, Газ, Канализация */}
        <div className="grid grid-cols-1 md:grid-cols-3 gap-x-6 gap-y-6">
          {[
            { label: 'Водоснабжение', key: 'water_types', dict: categoryDicts?.water_types },
            { label: 'Газ', key: 'gas_types', dict: categoryDicts?.gas_types },
            { label: 'Канализация', key: 'sewage_types', dict: categoryDicts?.sewage_types },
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
                      checked={(pf[section.key as keyof PlotFilters] as string[])?.includes(item.sys_name)} 
                      onChange={() => handleMultiSelect(section.key as keyof PlotFilters, item.sys_name)} 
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