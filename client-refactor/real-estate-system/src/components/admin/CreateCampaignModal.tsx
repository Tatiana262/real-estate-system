import { useState } from 'react';
import { observer } from 'mobx-react-lite';
import { useStore } from '../../stores/RootStore';
import type { CampaignStrategy } from '../../types/admin';

interface Props {
  isOpen: boolean;
  onClose: () => void;
}

export const CreateCampaignModal = observer(({ isOpen, onClose }: Props) => {
  const { adminStore, realEstateStore } = useStore();
  const { commonDicts } = realEstateStore;

  // Локальный стейт формы
  const [source, setSource] = useState('realt'); // Значение по умолчанию
  const [strategy, setStrategy] = useState<CampaignStrategy>('ACTUALIZE_ACTIVE');
  const [category, setCategory] = useState('apartment');
  const [location, setLocation] = useState('Minsk');
  
  // Для числовых полей
  const [intervalValue, setIntervalValue] = useState(2); // Например, число 2
  const [intervalUnit, setIntervalUnit] = useState<'min' | 'hour' | 'day'>('hour'); // Единица измерения

  const [batchStr, setBatchStr] = useState('500');
  const [isSubmitting, setIsSubmitting] = useState(false);

  const calculateMinutes = () => {
    const val = Number(intervalValue);
    if (intervalUnit === 'day') return val * 1440;
    if (intervalUnit === 'hour') return val * 60;
    return val;
  };


  // Пока словари не загрузились, не даем создавать (хотя они обычно уже есть)
  if (!commonDicts) {
    return <div className="fixed inset-0 bg-black/50 z-50 flex items-center justify-center text-white">Загрузка справочников...</div>;
  }

  // Обработчик отправки формы
  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setIsSubmitting(true);

    const totalMinutes = calculateMinutes(); // Получаем итоговое число для бэкенда
    const batch_size = parseInt(batchStr, 10);

    if (totalMinutes <= 0) {
        alert('Интервал должен быть больше нуля');
        setIsSubmitting(false);
        return;
    }

    const success = await adminStore.createCampaign({
      source,
      category,
      location,
      strategy,
      interval_minutes: totalMinutes,
      batch_size: strategy === 'SEARCH_NEW' ? 0 : batch_size
    });

    setIsSubmitting(false);
    
    // Если создание прошло успешно — закрываем модалку
    if (success) {
      onClose();
    }
  };

  if (!isOpen) return null;

  return (
    <div className="fixed inset-0 bg-black/60 z-[100] flex justify-center items-center p-4">
      {/* Останавливаем закрытие при клике на саму модалку, но разрешаем по клику на фон */}
      <div 
        className="bg-white w-full max-w-xl rounded-2xl shadow-2xl overflow-hidden flex flex-col"
        onClick={(e) => e.stopPropagation()}
      >
        {/* ШАПКА */}
        <div className="p-6 border-b bg-gray-50 flex justify-between items-center">
          <div>
            <h2 className="text-xl font-bold text-gray-900">Создать кампанию</h2>
            <p className="text-sm text-gray-500 mt-1">Настройте параметры парсинга</p>
          </div>
          <button onClick={onClose} className="text-3xl text-gray-400 hover:text-gray-600">&times;</button>
        </div>

        {/* ФОРМА */}
        <form onSubmit={handleSubmit} className="p-6 flex flex-col gap-5">
          
          <div className="grid grid-cols-2 gap-4">
            {/* 1. ИСТОЧНИК (Пока хардкодим, так как в бэкенде их 2) */}
            <div>
              <label className="block text-sm font-semibold text-gray-700 mb-1">Источник</label>
              <select 
                value={source} 
                onChange={(e) => setSource(e.target.value)}
                className="w-full p-2.5 border border-gray-300 rounded-lg outline-none focus:border-blue-500 bg-white"
              >
                <option value="realt">realt.by</option>
                <option value="kufar">kufar.by</option>
              </select>
            </div>

            {/* 2. СТРАТЕГИЯ */}
            <div>
              <label className="block text-sm font-semibold text-gray-700 mb-1">Стратегия</label>
              <select 
                value={strategy} 
                onChange={(e) => setStrategy(e.target.value as CampaignStrategy)}
                className="w-full p-2.5 border border-gray-300 rounded-lg outline-none focus:border-blue-500 bg-white font-medium"
              >
                <option value="SEARCH_NEW">Поиск новых объектов</option>
                <option value="ACTUALIZE_ACTIVE">Актуализация активных</option>
                <option value="ACTUALIZE_ARCHIVED">Обновление архива</option>
              </select>
            </div>
          </div>

          <div className="grid grid-cols-2 gap-4">
            {/* 3. КАТЕГОРИЯ (Из словарей) */}
            <div>
              <label className="block text-sm font-semibold text-gray-700 mb-1">Категория</label>
              <select 
                value={category} 
                onChange={(e) => setCategory(e.target.value)}
                className="w-full p-2.5 border border-gray-300 rounded-lg outline-none focus:border-blue-500 bg-white"
              >
                {commonDicts.categories.map(c => (
                  <option key={c.sys_name} value={c.sys_name}>{c.title_ru}</option>
                ))}
              </select>
            </div>

            {/* 4. ЛОКАЦИЯ / РЕГИОН (Из словарей) */}
            <div>
              <label className="block text-sm font-semibold text-gray-700 mb-1">Регион поиска</label>
              <select 
                value={location} 
                onChange={(e) => setLocation(e.target.value)}
                className="w-full p-2.5 border border-gray-300 rounded-lg outline-none focus:border-blue-500 bg-white"
              >
                {commonDicts.regions.map(r => (
                  <option key={r.sys_name} value={r.sys_name}>{r.title_ru}</option>
                ))}
              </select>
            </div>
          </div>

          <hr className="my-2 border-gray-100" />

          {/* 5. ИНТЕРВАЛ И ЛИМИТ */}
          <div className="bg-gray-50 p-4 rounded-xl border border-gray-200">
            <h3 className="font-semibold text-gray-800 mb-3 text-sm uppercase tracking-wider">Технические настройки</h3>
            
            <div className="grid grid-cols-2 gap-6">
            <div>
                <label className="block text-sm font-medium text-gray-700 mb-1 text-blue-600">Интервал запуска</label>
                <div className="flex gap-1">
                  <input 
                    type="number"
                    min="1"
                    required
                    value={intervalValue}
                    onChange={(e) => setIntervalValue(Number(e.target.value))}
                    className="w-1/2 p-2.5 border border-gray-300 rounded-l-lg outline-none focus:border-blue-500 bg-white"
                  />
                  <select 
                    value={intervalUnit}
                    onChange={(e) => setIntervalUnit(e.target.value as any)}
                    className="w-1/2 p-2.5 border border-l-0 border-gray-300 rounded-r-lg outline-none bg-gray-100 focus:bg-white focus:border-blue-500 cursor-pointer"
                  >
                    <option value="min">Минуты</option>
                    <option value="hour">Часы</option>
                    <option value="day">Дни</option>
                  </select>
                </div>
                {/* Маленькая подсказка для проверки */}
                {/* <p className="text-[10px] text-gray-400 mt-1 font-medium italic">
                  Будет сохранено как: {calculateMinutes()} мин.
                </p> */}
              </div>

              <div>
                <label className="block text-sm font-medium text-gray-700 mb-1">
                  Лимит
                </label>
                <input 
                  type="number"
                  min="0"
                  disabled={strategy === 'SEARCH_NEW'}
                  value={strategy === 'SEARCH_NEW' ? '0' : batchStr}
                  onChange={(e) => setBatchStr(e.target.value)}
                  className="w-full p-2.5 border border-gray-300 rounded-lg outline-none focus:border-blue-500 bg-white disabled:bg-gray-100 disabled:text-gray-400"
                  placeholder="Например: 500"
                />
                <p className="text-xs text-gray-400 mt-1">
                  {strategy === 'SEARCH_NEW' && 'Игнорируется при поиске'}
                </p>
              </div>
            </div>
          </div>

          {/* ФУТЕР С КНОПКАМИ */}
          <div className="mt-4 flex justify-end gap-3">
            <button 
              type="button" 
              onClick={onClose}
              className="px-6 py-2.5 bg-white border border-gray-300 text-gray-700 rounded-lg hover:bg-gray-50 font-medium transition-colors"
            >
              Отмена
            </button>
            <button 
              type="submit"
              disabled={isSubmitting}
              className="px-6 py-2.5 bg-blue-600 text-white rounded-lg hover:bg-blue-700 font-bold transition-colors disabled:bg-blue-400 flex items-center justify-center min-w-[140px]"
            >
              {isSubmitting ? (
                 <div className="w-5 h-5 border-2 border-white border-t-transparent rounded-full animate-spin"></div>
              ) : 'Создать'}
            </button>
          </div>

        </form>
      </div>
    </div>
  );
});