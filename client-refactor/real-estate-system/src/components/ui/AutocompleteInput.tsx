// src/components/ui/AutocompleteInput.tsx
import { useState, useRef, useEffect, useMemo } from 'react';

interface AutocompleteInputProps {
  value: string; // Выбранное значение из Store
  onChange: (value: string) => void; // Функция сохранения в Store
  options: string[]; // Массив вариантов с бэкенда
  placeholder: string;
  isLoading?: boolean;
  disabled?: boolean;
}

export const AutocompleteInput = ({ value, onChange, options, placeholder, isLoading, disabled }: AutocompleteInputProps) => {
  const [isOpen, setIsOpen] = useState(false);
  
  // Локальный стейт для того, что юзер ПЕЧАТАЕТ (пока не выбрал)
  const [inputValue, setInputValue] = useState(value);
  
  const wrapperRef = useRef<HTMLDivElement>(null);

  // Синхронизируем локальный инпут, если значение сбросили снаружи (например, поменяли регион)
  useEffect(() => {
    setInputValue(value || '');
  }, [value]);

  // Закрытие при клике вне
  useEffect(() => {
    const handleClickOutside = (event: MouseEvent) => {
      if (wrapperRef.current && !wrapperRef.current.contains(event.target as Node)) {
        setIsOpen(false);
        // Если юзер что-то напечатал, но не выбрал из списка, возвращаем старое значение
        setInputValue(value || ''); 
      }
    };
    document.addEventListener('mousedown', handleClickOutside);
    return () => document.removeEventListener('mousedown', handleClickOutside);
  }, [value]);

  // ФИЛЬТРАЦИЯ НА ФРОНТЕ: Ищем совпадения без учета регистра
  const filteredOptions = useMemo(() => {
    if (!Array.isArray(options)) return [];

    if (!inputValue) return options; //|| inputValue === value

    const lowerInput = String(inputValue).toLowerCase();

    return options.filter(opt => opt.toLowerCase().includes(lowerInput));
  }, [inputValue, value, options]);

  // Обработка выбора элемента из списка
  const handleSelect = (option: string) => {
    setInputValue(option); // Пишем в инпут
    onChange(option);      // Отправляем в Store (чтобы сработал каскад на бэкенд)
    setIsOpen(false);      // Закрываем список
  };

  // Очистка поля
  const handleClear = (e: React.MouseEvent)  => {
    e.stopPropagation();
    setInputValue('');
    onChange('');
    // setIsOpen(true);
  };

  return (
    <div className="relative w-full min-w-[150px]" ref={wrapperRef}>
      <div className="relative">
        <input
          type="text"
          placeholder={placeholder}
          disabled={disabled}
          className={`w-full p-2 pr-8 border rounded-md outline-none transition-colors ${
            disabled ? 'bg-gray-100 text-gray-400 cursor-not-allowed border-gray-200' : 'bg-gray-50 focus:border-blue-500'
          }`}
          value={inputValue}
          onChange={(e) => {
            setInputValue(e.target.value);
            setIsOpen(true);
          }}
          onFocus={() => { if (!disabled) setIsOpen(true) }}
        />
        
        {/* Кнопка "крестик" для очистки поля */}
        {!disabled && inputValue && (
          <button 
            onClick={handleClear}
            className="absolute right-2 top-1/2 -translate-y-1/2 text-gray-400 hover:text-gray-600"
          >
            ✕
          </button>
        )}
      </div>

      {isLoading && (
        <div className="absolute right-8 top-3 w-4 h-4 border-2 border-blue-500 border-t-transparent rounded-full animate-spin"></div>
      )}

      {isOpen && (
        <ul className="absolute top-full left-0 mt-1 w-full max-h-50 overflow-y-auto bg-white border shadow-lg rounded-md z-50">
          {filteredOptions.length > 0 ? (
            filteredOptions.map((option) => (
              <li
                key={option}
                className="p-2 hover:bg-blue-50 cursor-pointer text-sm"
                onClick={() => handleSelect(option)}
              >
                {/* Подсветка совпадения (опционально, но красиво) */}
                {option}
              </li>
            ))
          ) : (
            <li className="p-2 text-sm text-gray-500">Ничего не найдено</li>
          )}
        </ul>
      )}
    </div>
  );
};