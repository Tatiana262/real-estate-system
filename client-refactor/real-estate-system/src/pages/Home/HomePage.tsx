import { useNavigate } from 'react-router-dom';
import { FilterBar } from '../../components/filters/FilterBar';
import { useEffect } from 'react';
import { useStore } from '../../stores/RootStore';

export const HomePage = () => {
  const navigate = useNavigate();
  const { realEstateStore } = useStore();

  const handleSearchClick = () => {
    console.log('Переходим к результатам поиска...');
    navigate('/search'); // Просто перекидываем юзера на страницу поиска
  };

  useEffect(() => {
    // Загружаем словари только если их еще нет (чтобы не дергать бэкенд лишний раз)
    if (!realEstateStore.commonDicts) {
        realEstateStore.fetchCommonDicts();
        // realEstateStore.fetchLocations(); 
        realEstateStore.fetchCount(); 
    }
  }, [realEstateStore]);

  return (
    // 1. Главный контейнер с фоновой картинкой (замените URL на свою картинку)
    <div 
      className="relative min-h-[calc(100vh-64px)] flex flex-col items-center justify-center bg-cover bg-center"
      style={{ backgroundImage: 'url("/back5.jpg")'}}
    >
      
      {/* 2. Темный оверлей поверх картинки (bg-black/50 делает черный цвет полупрозрачным на 50%) */}
      <div className="absolute inset-0 bg-black/50 z-0"></div>

      {/* 3. Контент, который лежит поверх картинки и оверлея (z-10) */}
      <div className="relative z-10 w-full px-4 flex flex-col items-center">
        
        {/* Заголовок */}
        <h1 className="text-4xl md:text-5xl lg:text-6xl text-white font-bold mb-4 text-center drop-shadow-lg">
          Недвижимость в Беларуси
        </h1>
        
        {/* Подзаголовок (опционально) */}
        <p className="text-lg md:text-xl text-gray-200 mb-10 text-center drop-shadow-md">
          Найдите идеальное место для жизни или бизнеса
        </p>

        {/* Наш компонент FilterBar */}
        <FilterBar onSearchClick={handleSearchClick} />

      </div>

    </div>
  );
};
