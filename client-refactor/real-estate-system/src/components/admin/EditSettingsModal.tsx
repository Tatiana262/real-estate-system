import { useState, useEffect } from 'react';
import { observer } from 'mobx-react-lite';
import { useStore } from '../../stores/RootStore';
import type { Campaign } from '../../types/admin';
import { STRATEGY_NAMES } from '../../utils/strategies';

interface Props {
  campaign: Campaign | null;
  onClose: () => void;
}

type IntervalUnit = 'min' | 'hour' | 'day';

export const EditSettingsModal = observer(({ campaign, onClose }: Props) => {
  const { adminStore, realEstateStore } = useStore();

  // Локальный стейт полей
  const [intervalValue, setIntervalValue] = useState(0);
  const [intervalUnit, setIntervalUnit] = useState<IntervalUnit>('min');
  const [batchSize, setBatchSize] = useState(0);
  const [isSaving, setIsSubmitting] = useState(false);

  // Эффект для инициализации данных при открытии модалки
  useEffect(() => {
    if (campaign) {
      const mins = campaign.interval_minutes;
      
      // Логика перевода минут в удобные единицы для UI
      if (mins >= 1440 && mins % 1440 === 0) {
        setIntervalValue(mins / 1440);
        setIntervalUnit('day');
      } else if (mins >= 60 && mins % 60 === 0) {
        setIntervalValue(mins / 60);
        setIntervalUnit('hour');
      } else {
        setIntervalValue(mins);
        setIntervalUnit('min');
      }

      setBatchSize(campaign.batch_size);
    }
  }, [campaign]);

  if (!campaign) return null;

  const isSearchNew = campaign.strategy === 'SEARCH_NEW';

  const handleSave = async (e: React.FormEvent) => {
    e.preventDefault();
    setIsSubmitting(true);

    // Считаем итоговые минуты
    let totalMinutes = intervalValue;
    if (intervalUnit === 'day') totalMinutes *= 1440;
    if (intervalUnit === 'hour') totalMinutes *= 60;

    const success = await adminStore.updateCampaignSettings(
      campaign.id, 
      totalMinutes, 
      isSearchNew ? 0 : batchSize
    );

    setIsSubmitting(false);
    if (success) {
      adminStore.fetchCampaignsBackground()
      onClose();
    }
  };

  return (
    <div className="fixed inset-0 bg-black/60 z-[110] flex justify-center items-center p-4">
      <div 
        className="bg-white w-full max-w-md rounded-2xl shadow-2xl overflow-hidden"
        onClick={(e) => e.stopPropagation()}
      >
        <div className="p-6 border-b bg-gray-50 flex justify-between items-start">
          <div className="flex flex-col gap-1.5">
            <h2 className="text-xl font-bold text-gray-900">Настройки кампании</h2>
            
            {/* Первая строка: Источник и Стратегия */}
            <div className="flex items-center gap-2">
              <span className={`px-2 py-0.5 rounded text-[10px] font-extrabold uppercase tracking-wider text-white shadow-sm flex-shrink-0 ${
                campaign.source === 'kufar' ? 'bg-green-500' : 'bg-yellow-600'
              }`}>
                {campaign.source}
              </span>
              <span className="text-xs font-bold text-gray-700">
                {STRATEGY_NAMES[campaign.strategy] || campaign.strategy}
              </span>
            </div>

            {/* Вторая строка: Категория и Локация на русском */}
            <div className="text-[11px] text-gray-500 font-medium uppercase tracking-tight">
              {realEstateStore.getDictTitle(campaign.category, 'categories')}
              <span className="mx-1.5 text-gray-300">•</span>
              {realEstateStore.getDictTitle(campaign.location, 'regions')}
            </div>
          </div>
          
          <button 
            onClick={onClose} 
            className="w-8 h-8 flex items-center justify-center rounded-full hover:bg-gray-200 text-gray-400 hover:text-gray-600 transition-colors"
          >
            &times;
          </button>
        </div>

        <form onSubmit={handleSave} className="p-6 space-y-6">
          
          {/* ИНТЕРВАЛ (Доступен всегда) */}
          <div>
            <label className="block text-sm font-bold text-gray-700 mb-2">Интервал</label>
            <div className="flex gap-2">
              <input 
                type="number"
                min="1"
                required
                className="w-1/2 p-2.5 border rounded-lg outline-none focus:border-blue-500"
                value={intervalValue}
                onChange={(e) => setIntervalValue(Number(e.target.value))}
              />
              <select 
                className="w-1/2 p-2.5 border rounded-lg bg-gray-50 outline-none focus:border-blue-500 cursor-pointer"
                value={intervalUnit}
                onChange={(e) => setIntervalUnit(e.target.value as IntervalUnit)}
              >
                <option value="min">Минуты</option>
                <option value="hour">Часы</option>
                <option value="day">Дни</option>
              </select>
            </div>
          </div>

          {/* ЛИМИТ ОБЪЕКТОВ (Скрыт для SEARCH_NEW) */}
          {!isSearchNew && (
            <div>
              <label className="block text-sm font-bold text-gray-700 mb-2">
                Лимит
              </label>
              <input 
                type="number"
                min="0"
                className="w-full p-2.5 border rounded-lg outline-none focus:border-blue-500"
                value={batchSize}
                onChange={(e) => setBatchSize(Number(e.target.value))}
              />
            </div>
          )}

          {/* Инфо-плашка */}
          {/* <div className="p-3 bg-blue-50 text-blue-700 rounded-lg text-xs leading-relaxed">
            <strong>Стратегия:</strong> {campaign.strategy}<br/>
            Параметры источника и категории изменить нельзя - для этого создайте новую кампанию.
          </div> */}

          <div className="flex justify-end gap-3 pt-4">
            <button 
              type="button" 
              onClick={onClose}
              className="px-5 py-2 text-gray-600 hover:bg-gray-100 rounded-lg font-medium transition-colors"
            >
              Отмена
            </button>
            <button 
              type="submit"
              disabled={isSaving}
              className="px-8 py-2 bg-blue-600 text-white rounded-lg font-bold hover:bg-blue-700 shadow-md transition-all disabled:bg-blue-300 flex items-center gap-2"
            >
              {isSaving && <div className="w-4 h-4 border-2 border-white border-t-transparent rounded-full animate-spin"></div>}
              Сохранить
            </button>
          </div>
        </form>
      </div>
    </div>
  );
});