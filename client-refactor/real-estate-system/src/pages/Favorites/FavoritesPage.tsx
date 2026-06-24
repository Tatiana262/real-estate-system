import { useEffect } from 'react';
import { observer } from 'mobx-react-lite';
import { useStore } from '../../stores/RootStore';
import { ListingCard } from '../../components/listings/ListingCard';
import { Link } from 'react-router-dom';
import { SEARCH_ROUTE } from '../../utils/consts';
import { Pagination } from '../../components/ui/Pagination';

export const FavoritesPage = observer(() => {
  const { favoritesStore, authStore } = useStore();

  // useEffect(() => {
  //   // Загружаем полные данные только при заходе на эту страницу
  //   favoritesStore.fetchFavoriteItems();
  // }, [favoritesStore]);

  useEffect(() => {
    favoritesStore.setPage(1);
  }, []);

  if (!authStore.isAuth) {
    return <div className="p-10 text-center">Пожалуйста, войдите, чтобы просматривать избранное.</div>
  }

  if (favoritesStore.isLoading) {
    return <div className="p-10 text-center">Загрузка избранного...</div>
  }

  return (
    <div className="min-h-screen bg-gray-100">
      <div className="container mx-auto px-4 py-4">
        <Link to="/search" className="text-blue-600 hover:underline flex items-center gap-1">
          &larr; Вернуться к поиску
        </Link>
      </div>

      <div className="container mx-auto px-4 py-8 max-w-7xl">
        <h1 className="text-3xl font-bold mb-8">
          Избранные объявления ({favoritesStore.totalFavorites})
        </h1>
        
        {favoritesStore.totalFavorites === 0 && !favoritesStore.isLoading ? (
          <div className="text-center text-gray-500 py-10">
            <p>Вы еще не добавили ни одного объявления в избранное.</p>
            <Link to={SEARCH_ROUTE} className="text-blue-600 font-bold mt-4 inline-block">Перейти к поиску</Link>
          </div>
        ) : (
            <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-6">
            {favoritesStore.favoriteItems.map(item => (
              <ListingCard 
                key={item.master_id} 
                item={item} 
                isFavoritePage={true} // <-- Вот наша магия
              />
            ))}
          </div>
        )}

        {/* Пагинация */}
        {favoritesStore.totalPages > 1 && (
          // Оборачиваем компонент Pagination, чтобы передать ему нужный стор
          <div className="mt-12">
            <Pagination store={favoritesStore} />
          </div>
        )}
      </div>
    </div>
  );
});