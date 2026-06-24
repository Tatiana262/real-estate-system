import React from 'react';

interface RangeInputProps {
  label: string;
  minPlaceholder?: string;
  maxPlaceholder?: string;
  minValue: number | undefined;
  maxValue: number | undefined;
  onMinChange: (val: number | undefined) => void;
  onMaxChange: (val: number | undefined) => void;
}

export const RangeInput: React.FC<RangeInputProps> = ({
  label,
  minPlaceholder = "от",
  maxPlaceholder = "до",
  minValue,
  maxValue,
  onMinChange,
  onMaxChange
}) => {
  
  // 1. Основная валидация: Логическая ошибка (мин > макс)
  const isRangeError = minValue !== undefined && maxValue !== undefined && minValue > maxValue;
  
  // 2. Валидация на отрицательные числа (на случай, если они как-то просочились)
  const isNegativeError = (minValue !== undefined && minValue < 0) || (maxValue !== undefined && maxValue < 0);

  // Универсальный обработчик ввода
  const handleInputChange = (value: string, callback: (v: number | undefined) => void) => {
    // Если поле пустое — сбрасываем в undefined
    if (value === '') {
      callback(undefined);
      return;
    }

    // Преобразуем в число
    const num = parseFloat(value);

    // Защита: не даем вводить отрицательные числа
    // Если число меньше 0, мы его просто игнорируем или ставим 0
    if (num < 0) return;

    // Защита: проверка на "не число" (NaN)
    if (isNaN(num)) return;

    // Лимит для "безумных" чисел (например, площадь не может быть больше 1 млн м2)
    if (num > 1000000000) return;

    callback(num);
  };

  return (
    <div className="flex flex-col w-full">
      <label className={`text-sm font-medium mb-1 transition-colors ${
        isRangeError || isNegativeError ? 'text-red-600' : 'text-gray-700'
      }`}>
        {label}
      </label>
      
      <div className="flex gap-1 items-center">
        <input 
          type="number" 
          min="0" // HTML5 защита от стрелочек "вниз"
          placeholder={minPlaceholder}
          value={minValue ?? ''}
          // Запрещаем ввод символов '-', '+', 'e' (научная нотация), так как они валидны для type="number"
          onKeyDown={(e) => ['-', '+', 'e', 'E'].includes(e.key) && e.preventDefault()}
          onChange={(e) => handleInputChange(e.target.value, onMinChange)}
          className={`w-full p-2 border rounded outline-none transition-all ${
            isRangeError || isNegativeError 
              ? 'border-red-500 bg-red-50 focus:border-red-600' 
              : 'border-gray-300 focus:border-blue-500'
          }`}
        />
        
        <span className={isRangeError || isNegativeError ? 'text-red-500' : 'text-gray-400'}>—</span>
        
        <input 
          type="number" 
          min="0"
          placeholder={maxPlaceholder}
          value={maxValue ?? ''}
          onKeyDown={(e) => ['-', '+', 'e', 'E'].includes(e.key) && e.preventDefault()}
          onChange={(e) => handleInputChange(e.target.value, onMaxChange)}
          className={`w-full p-2 border rounded outline-none transition-all ${
            isRangeError || isNegativeError 
              ? 'border-red-500 bg-red-50 focus:border-red-600' 
              : 'border-gray-300 focus:border-blue-500'
          }`}
        />
      </div>

      {/* Вывод текста ошибки */}
      <div className="h-3 mt-1"> {/* Фиксированная высота, чтобы верстка не прыгала */}
        {isNegativeError && (
          <span className="text-[10px] text-red-500 leading-none">
            Число должно быть положительным
          </span>
        )}
        {!isNegativeError && isRangeError && (
          <span className="text-[10px] text-red-500 leading-none">
            Неверный диапазон
          </span>
        )}
      </div>
    </div>
  );
};