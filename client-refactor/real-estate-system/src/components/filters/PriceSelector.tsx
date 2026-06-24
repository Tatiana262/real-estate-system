import { useState, useRef, useEffect } from 'react';
import { observer } from 'mobx-react-lite';
import { useStore } from '../../stores/RootStore';

interface PriceSelectorProps {
  dropDirection?: 'up' | 'down';
}

export const PriceSelector = observer(({ dropDirection = 'down' }: PriceSelectorProps) => {
  const { realEstateStore } = useStore();
  const { filters } = realEstateStore;

  const [isOpen, setIsOpen] = useState(false);
  const [currency, setCurrency] = useState<'USD' | 'BYN'>('USD');
  const wrapperRef = useRef<HTMLDivElement>(null);

  // Закрытие при клике вне
  useEffect(() => {
    const handleClickOutside = (event: MouseEvent) => {
      if (wrapperRef.current && !wrapperRef.current.contains(event.target as Node)) {
        setIsOpen(false);
      }
    };
    document.addEventListener('mousedown', handleClickOutside);
    return () => document.removeEventListener('mousedown', handleClickOutside);
  }, []);

  // --- ЛОГИКА ДАННЫХ ---
  const currentMin = currency === 'USD' ? filters.min_price_usd : filters.min_price_byn;
  const currentMax = currency === 'USD' ? filters.max_price_usd : filters.max_price_byn;

  const isError = currentMin !== undefined && currentMax !== undefined && currentMin > currentMax;

  const handlePriceChange = (type: 'min' | 'max', value: string) => {
    const num = value === '' ? undefined : parseFloat(value);
    if (num !== undefined && num < 0) return; // Защита от минуса

    if (currency === 'USD') {
      realEstateStore.setFilter(type === 'min' ? 'min_price_usd' : 'max_price_usd', num);
      // При вводе в USD очищаем старые значения BYN
      realEstateStore.setFilter(type === 'min' ? 'min_price_byn' : 'max_price_byn', undefined);
    } else {
      realEstateStore.setFilter(type === 'min' ? 'min_price_byn' : 'max_price_byn', num);
      // При вводе в BYN очищаем старые значения USD
      realEstateStore.setFilter(type === 'min' ? 'min_price_usd' : 'max_price_usd', undefined);
    }
  };

  const handleCurrencyChange = (newCurr: 'USD' | 'BYN') => {
    setCurrency(newCurr);
    // При смене валюты сбрасываем всё, чтобы не было путаницы
    realEstateStore.setFilter('min_price_usd', undefined);
    realEstateStore.setFilter('max_price_usd', undefined);
    realEstateStore.setFilter('min_price_byn', undefined);
    realEstateStore.setFilter('max_price_byn', undefined);
  };

  // Текст на кнопке
  const label = currentMin || currentMax
    ? `${currentMin || 0} — ${currentMax || '∞'} ${currency === 'USD' ? '$' : 'р.'}`
    : 'Цена';

  return (
    <div className="relative" ref={wrapperRef}>
      {/* Кнопка-триггер */}
      <button
        onClick={() => setIsOpen(!isOpen)}
        className={`p-2 px-4 border rounded-md transition-all flex items-center justify-between min-w-[150px] ${
          isOpen ? 'border-blue-500 bg-white' : 'bg-gray-50 hover:bg-gray-100'
        } ${isError ? 'border-red-500 text-red-600' : 'text-gray-700'}`}
      >
        <span className="truncate">{label}</span>
        <svg className={`w-4 h-4 ml-2 transition-transform ${isOpen ? 'rotate-180' : ''}`} fill="none" stroke="currentColor" viewBox="0 0 24 24">
          <path strokeLinecap="round" strokeLinejoin="round" strokeWidth="2" d="M19 9l-7 7-7-7" />
        </svg>
      </button>

      {/* Выпадающее меню */}
      {isOpen && (
        <div className={`absolute left-0 z-50 p-4 bg-white border rounded-xl shadow-xl w-[320px] ${
          dropDirection === 'down' ? 'top-full mt-2' : 'bottom-full mb-2'
        }`}>
          <div className="flex items-center gap-2">
            <div className="flex flex-col flex-1">
              <input
                type="number"
                placeholder="от"
                min="0"
                onKeyDown={(e) => ['-', '+', 'e', 'E'].includes(e.key) && e.preventDefault()}
                value={currentMin ?? ''}
                onChange={(e) => handlePriceChange('min', e.target.value)}
                className={`w-full p-2 border rounded outline-none ${isError ? 'border-red-500 bg-red-50' : 'focus:border-blue-500'}`}
              />
            </div>
            <span className="text-gray-400">—</span>
            <div className="flex flex-col flex-1">
              <input
                type="number"
                placeholder="до"
                min="0"
                onKeyDown={(e) => ['-', '+', 'e', 'E'].includes(e.key) && e.preventDefault()}
                value={currentMax ?? ''}
                onChange={(e) => handlePriceChange('max', e.target.value)}
                className={`w-full p-2 border rounded outline-none ${isError ? 'border-red-500 bg-red-50' : 'focus:border-blue-500'}`}
              />
            </div>
            <select
              value={currency}
              onChange={(e) => handleCurrencyChange(e.target.value as any)}
              className="p-2 bg-gray-50 border rounded outline-none cursor-pointer hover:bg-gray-100"
            >
              <option value="USD">$</option>
              <option value="BYN">Br</option>
            </select>
          </div>
          {isError && (
            <p className="text-[10px] text-red-500 mt-2">Минимальная цена выше максимальной</p>
          )}
        </div>
      )}
    </div>
  );
});