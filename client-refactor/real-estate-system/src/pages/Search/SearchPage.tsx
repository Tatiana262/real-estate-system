import { useEffect, useState } from 'react';
import { observer } from 'mobx-react-lite';
import { useStore } from '../../stores/RootStore';
import { FilterBar } from '../../components/filters/FilterBar';
import { ListingCard } from '../../components/listings/ListingCard';
import { ExtendedFiltersModal } from '../../components/filters/ExtendedFiltersModal'; 
import { Pagination } from '../../components/ui/Pagination';

export const SearchPage = observer(() => {
  const { realEstateStore } = useStore();
  const [isModalOpen, setIsModalOpen] = useState(false);

  // При первой загрузке страницы СРАЗУ делаем запрос за списком объектов
  // MobX подхватит все фильтры, которые юзер выбрал на главной странице
  useEffect(() => {
    if (!realEstateStore.commonDicts) {
        realEstateStore.fetchCommonDicts();
        // realEstateStore.fetchLocations();
        // Вызываем fetchCount, чтобы кнопка сразу показала правильное число
        realEstateStore.fetchCount(); 
      }
  
      // 2. Всегда грузим список объектов, так как это основная задача страницы.
      realEstateStore.fetchListings();
  }, [realEstateStore]);

  // Функция, которая вызывается при клике на "Показать N" в FilterBar
  const handleApplyFilters = () => {
    realEstateStore.fetchListings(); // Делаем новый поисковый запрос
    setIsModalOpen(false);
  };

  return (
    <div className="min-h-screen bg-gray-100">
      
      {/* 1. Блок с фильтрами (sticky делает его прилипающим к верху при скролле) */}
      <div className="bg-white shadow-sm border-b py-6 px-4">
        <FilterBar 
          variant="horizontal"
          onSearchClick={handleApplyFilters} 
          showExtendedButton={true} // Показываем кнопку "Фильтры"
          onOpenExtended={() => setIsModalOpen(true)} // Открываем модалку
        />
      </div>

      {/* 2. Контентная часть (список объектов) */}
      <div className="container mx-auto px-4 py-8 max-w-7xl">
        
        {/* Заголовок результатов */}
        <div className="flex flex-col md:flex-row md:items-center justify-between mb-6 gap-4">
          <h2 className="text-2xl font-bold mb-6 text-gray-800">
            Найдено объектов: {realEstateStore.totalCount}
          </h2>

          <div className="flex items-center gap-3">
            <span className="text-sm text-gray-500 whitespace-nowrap">Сортировать:</span>
            <select 
              value={realEstateStore.sortBy}
              onChange={(e) => realEstateStore.setSortBy(e.target.value as any)}
              className="p-2 bg-white border border-gray-300 rounded-lg text-sm outline-none focus:border-blue-500 cursor-pointer transition-colors shadow-sm"
            >
              <option value="date_desc">Сначала новые</option>
              <option value="price_asc">Сначала дешевле</option>
              <option value="price_desc">Сначала дороже</option>
            </select>
          </div>

        </div>
        

        {/* Индикатор загрузки */}
        {realEstateStore.isSearchLoading ? (
          <div className="flex justify-center items-center h-64">
            <div className="animate-spin rounded-full h-12 w-12 border-b-2 border-blue-600"></div>
          </div>
        ) : (
          /* Сетка объектов (1 колонка на мобилках, 2 на планшетах, 3 или 4 на ПК) */
          <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-6">
            {realEstateStore.listings.map((item) => (
              <ListingCard key={item.master_id} item={item} />
            ))}
          </div>
        )}


        {/* Если ничего не найдено */}
        {!realEstateStore.isSearchLoading && realEstateStore.listings.length === 0 && (
          <div className="text-center text-gray-500 py-12">
            По вашему запросу ничего не найдено. Попробуйте изменить фильтры.
          </div>
        )}

        <Pagination store={realEstateStore}/> 
      </div>

      <ExtendedFiltersModal 
        isOpen={isModalOpen}
        onClose={() => setIsModalOpen(false)}
        onApply={handleApplyFilters}
      />
    </div>
  );
});