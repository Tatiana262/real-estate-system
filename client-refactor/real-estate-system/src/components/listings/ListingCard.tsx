// src/components/listings/ListingCard.tsx
import { observer } from 'mobx-react-lite';
import { Link } from 'react-router-dom';
import { useStore } from '../../stores/RootStore';
import type { SearchItem } from '../../types/realEstate';
import { Heart, Trash2, ImageOff, Clock } from 'lucide-react';
import { formatPrice } from '../../utils/priceFormatter';

interface ListingCardProps {
  item: SearchItem; // Теперь принимаем наш новый, чистый тип
  isFavoritePage?: boolean;
}

export const ListingCard = observer(({ item, isFavoritePage = false }: ListingCardProps) => {
  const { favoritesStore } = useStore();
  const { master_id, price_usd, price_byn, price_type, images, address, title, parsed_at, duplicates_count, status } = item;

  const isFavorite = favoritesStore.favoriteIds.has(master_id);
  const isArchived = status === 'archived';

  const hasImages = images?.length > 0;
  const { main: mainPrice, sub: subPrice } = formatPrice(price_usd, price_byn, price_type);

  const handleFavoriteClick = (e: React.MouseEvent) => {
    e.preventDefault(); 
    e.stopPropagation(); 
    if (isFavoritePage) {
      favoritesStore.removeFavorite(master_id);
    } else {
      favoritesStore.toggleFavorite(master_id);
    }
  };

  return (
    <div className={`relative flex flex-col bg-white rounded-xl shadow-sm border transition-all overflow-hidden group ${
      isArchived ? 'border-gray-200 opacity-70' : 'hover:shadow-md border-transparent'
    }`}>

      {/* ФОТО */}
      <Link to={`/listing/${master_id}`} className="block">
        <div className="relative h-48 overflow-hidden bg-gray-100 flex items-center justify-center">
          {hasImages ? (
            <img
              src={images[0]}
              alt="Фото объекта"
              className="w-full h-full object-cover group-hover:scale-105 transition-transform duration-300"
            />
          ) : (
            <div className="flex flex-col items-center justify-center text-gray-400 gap-1.5 select-none">
              <ImageOff size={40} strokeWidth={1.5} className="text-gray-300" />
              <span className="text-xs font-semibold tracking-wide">Нет фотографии</span>
            </div>
          )}

          {/* Плашка "В архиве" */}
          {isArchived && (
            <div className="absolute inset-0 bg-black/40 flex items-center justify-center text-white font-bold uppercase tracking-wider">
              В архиве
            </div>
          )}

          {/* Бейдж дубликатов */}
          {duplicates_count > 1 && (
            <div className="absolute top-3 left-3 bg-blue-600/90 backdrop-blur-sm text-white text-xs font-bold px-2.5 py-1 rounded-md shadow-sm">
              +{duplicates_count - 1}
            </div>
          )}
        </div>
      </Link>

      {/* ИНФОРМАЦИЯ */}
      <div className="p-4 flex flex-col flex-grow justify-between">
        <div>
          <div className="flex items-start justify-between mb-1">
            {/* Цена */}
            <Link to={`/listing/${master_id}`} className="block">
              {/* Главная цена (может быть USD или BYN или Договорная) */}
              <div className="text-xl font-extrabold text-gray-900 leading-tight">
                {mainPrice}
              </div>
              
              {/* Второстепенная цена (если есть) */}
              {subPrice && (
                <div className="text-xs text-gray-500 font-medium mt-0.5">
                  {subPrice}
                </div>
              )}
            </Link>

            <button
              onClick={handleFavoriteClick}
              className={`w-8 h-8 flex-shrink-0 flex items-center justify-center rounded-full transition-colors ${
                isFavoritePage
                  ? 'text-gray-400 hover:text-red-600 hover:bg-red-50'
                  : isFavorite
                    ? 'text-red-500 hover:bg-red-50'
                    : 'text-gray-400 hover:bg-gray-100'
              }`}
              title={isFavoritePage ? "Удалить из избранного" : (isFavorite ? "В избранном" : "Добавить в избранное")}
            >
              {isFavoritePage ? (
                <Trash2 size={18} />
              ) : (
                <Heart size={18} className={isFavorite ? "fill-current" : ""} />
              )}
            </button>
          </div>

          {/* Title (Заголовок объявления) */}
          <div 
            title={title || 'Без названия'} 
            className="text-gray-800 font-medium text-sm leading-snug mt-3 line-clamp-2 select-none"
          >
            {title || 'Без названия'}
          </div>

          {/* Address */}
          <div 
            title={address || 'Адрес не указан'} 
            className="text-gray-500 text-xs leading-snug mt-1.5 line-clamp-1 select-none"
          >
            {address || 'Адрес не указан'}
          </div>
        </div>

        {/* НИЖНИЙ БЛОК (Дата парсинга) */}
        <div className="flex items-center gap-1.5 text-[11px] text-gray-400 border-t border-gray-100 pt-3 mt-3">
          <Clock size={12} />
          {parsed_at ? (
            <span>
              Обновлено {new Date(parsed_at).toLocaleDateString('ru-RU', { day: '2-digit', month: 'short', hour: '2-digit', minute: '2-digit' })}
            </span>
          ) : (
            <span>Дата неизвестна</span>
          )}
        </div>
        
      </div>
    </div>
  );
});