import { useEffect, useState } from 'react';
import { useParams, Link } from 'react-router-dom';
import { observer } from 'mobx-react-lite';
import { useStore } from '../../stores/RootStore';
import { PriceHistoryModal } from '../../components/listings/PriceHistoryModal';
import { FEATURE_NAMES, formatAttributeValue } from '../../utils/attributeMap';
import { Heart, History, CheckCircle2, Clock, RefreshCw, ImageOff } from 'lucide-react';
import { ProgressBar } from '../../components/ui/ProgressBar';
import { formatPrice } from '../../utils/priceFormatter';


export const ListingDetailsPage = observer(() => {
  const { id } = useParams<{ id: string }>();
  const { realEstateStore, favoritesStore, taskStore } = useStore();
  const { currentDetails, isDetailsLoading } = realEstateStore;

  // Стейты для новых фич
  const [currentImageIndex, setCurrentImageIndex] = useState(0);
  const [isDescExpanded, setIsDescExpanded] = useState(false);

  const [isHistoryModalOpen, setIsHistoryModalOpen] = useState(false);

  const [activeTaskId, setActiveTaskId] = useState<string | null>(null);
  const task = activeTaskId ? taskStore.tasks.get(activeTaskId) : null;
  const isActualizing = activeTaskId !== null && (!task || task.status === 'PENDING' || task.status === 'RUNNING');



  useEffect(() => {
    if (id) realEstateStore.fetchDetails(id);
    window.scrollTo(0, 0);
  }, [id, realEstateStore]);

  useEffect(() => {
    // Если задача перешла в COMPLETED или FAILED
    if (task && (task.status === 'COMPLETED' || task.status === 'FAILED') && task.id === activeTaskId) {

      if (task.status === 'COMPLETED' && id) {
        console.log("✅ Успешно завершено, обновляем данные...");
        realEstateStore.fetchDetails(id);
      }

      // Через 10 секунд убираем панель отслеживания
      const timer = setTimeout(() => {
        setActiveTaskId(null);
      }, 10000);

      return () => clearTimeout(timer);
    }
  }, [task, id, activeTaskId, realEstateStore]);

  // useEffect(() => {
  //   if (!activeTaskId || !isActualizing) return;

  //   const interval = setInterval(() => {
  //     console.log('🔄 Фоновая проверка статуса...');
  //     taskStore.fetchTaskStatus(activeTaskId);
  //   }, 10000); // Раз в 10 секунд

  //   return () => clearInterval(interval);
  // }, [activeTaskId, isActualizing, taskStore]);

  useEffect(() => {
    const handleFocus = () => {
      if (activeTaskId && isActualizing) {
        console.log('👀 Вы вернулись в браузер, проверяем статус...');
        taskStore.fetchTaskStatus(activeTaskId);
      }
    };

    window.addEventListener('focus', handleFocus);
    return () => window.removeEventListener('focus', handleFocus);
  }, [activeTaskId, isActualizing, taskStore]);


  const handleActualize = async () => {
    if (!currentDetails) return;
    const taskId = await taskStore.startSingleActualization(currentDetails.master_id);
    if (taskId) {
      setActiveTaskId(taskId);
    }
  };


  if (isDetailsLoading || !currentDetails) {
    return (
      <div className="min-h-screen flex justify-center items-center bg-gray-50">
        <div className="animate-spin rounded-full h-12 w-12 border-b-2 border-blue-600"></div>
      </div>
    );
  }

  const { best_item, duplicates } = currentDetails;
  const { payload } = best_item; // Теперь это Нормализованный Payload!
  const isArchived = best_item.status === 'archived';
  const isFavorite = favoritesStore.favoriteIds.has(best_item.master_id);
  const { main: mainPrice, sub: subPrice } = formatPrice(best_item.price_usd, best_item.price_byn, best_item.price_type);


  // --- ФУНКЦИИ СЛАЙДЕРА ---
  const nextImage = () => setCurrentImageIndex((prev) => (prev === payload.images.length - 1 ? 0 : prev + 1));
  const prevImage = () => setCurrentImageIndex((prev) => (prev === 0 ? payload.images.length - 1 : prev - 1));

  return (
    <div className="min-h-screen bg-gray-50 pb-20">

      {/* Хлебные крошки */}
      <div className="container mx-auto px-4 py-4">
        <Link to="/search" className="text-blue-600 hover:underline flex items-center gap-1 font-medium">
          &larr; Вернуться к поиску
        </Link>
      </div>

      {/* --- ГЛАВНЫЙ ЗАГОЛОВОК И АДРЕС --- */}
      <div className="container mx-auto px-4 max-w-6xl mb-6">
        <h1 className="text-2xl md:text-3xl font-bold text-gray-900 leading-tight">
          {payload.title || payload.headline || 'Объект недвижимости'}
        </h1>
        <p className="text-gray-500 mt-2 text-lg">{payload.address}</p>

        {/* --- БЛОК МЕТРО --- */}
        {payload.metro_stations && payload.metro_stations.length > 0 && (
          <div className="flex flex-wrap gap-x-3 gap-y-2 mt-4">
            {payload.metro_stations.map((metro, idx) => {
              const colorClass =
                metro.color_theme === 'blue' ? 'bg-blue-600' :
                  metro.color_theme === 'red' ? 'bg-red-500' :
                    metro.color_theme === 'green' ? 'bg-green-500' : 'bg-gray-400';

              return (
                <div key={idx} className="flex items-center gap-2 text-sm font-medium text-gray-700 bg-white border border-gray-200 px-3 py-1.5 rounded-full shadow-sm">
                  <span className={`w-2.5 h-2.5 rounded-full flex-shrink-0 ${colorClass}`}></span>
                  <span className="font-bold text-gray-900">м. {metro.name}</span>
                  {metro.distance_text && <span className="text-gray-500 text-xs font-normal">• {metro.distance_text}</span>}
                </div>
              );
            })}
          </div>
        )}
      </div>

      <div className="container mx-auto px-4 max-w-6xl grid grid-cols-1 lg:grid-cols-3 gap-8">

        {/* === ЛЕВАЯ КОЛОНКА (Контент) === */}
        <div className="lg:col-span-2 space-y-8">

          {/* --- СЛАЙДЕР ИЗОБРАЖЕНИЙ --- */}
          <div className="bg-white rounded-2xl p-2 shadow-sm border border-gray-200 select-none">
            {payload.images && payload.images.length > 0 ? (
              <div className="relative group">
                <div className="relative h-[300px] md:h-[450px] overflow-hidden rounded-xl bg-gray-100">
                  <img
                    src={payload.images[currentImageIndex]}
                    alt={`Фото ${currentImageIndex + 1}`}
                    className="w-full h-full object-contain"
                  />
                  {payload.images.length > 1 && (
                    <>
                      <button onClick={prevImage} className="absolute left-2 top-1/2 -translate-y-1/2 w-10 h-10 bg-white/80 hover:bg-white rounded-full flex items-center justify-center shadow-md opacity-0 group-hover:opacity-100 transition-opacity z-10 text-gray-700">
                        <svg className="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path strokeLinecap="round" strokeLinejoin="round" strokeWidth="2" d="M15 19l-7-7 7-7" /></svg>
                      </button>
                      <button onClick={nextImage} className="absolute right-2 top-1/2 -translate-y-1/2 w-10 h-10 bg-white/80 hover:bg-white rounded-full flex items-center justify-center shadow-md opacity-0 group-hover:opacity-100 transition-opacity z-10 text-gray-700">
                        <svg className="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path strokeLinecap="round" strokeLinejoin="round" strokeWidth="2" d="M9 5l7 7-7 7" /></svg>
                      </button>
                    </>
                  )}
                  <div className="absolute bottom-3 right-3 bg-black/60 text-white text-xs font-medium px-2.5 py-1 rounded-md z-10">
                    {currentImageIndex + 1} / {payload.images.length}
                  </div>
                </div>

                <div className="flex gap-2 overflow-x-auto mt-2 pb-2 custom-scrollbar">
                  {payload.images.map((img, idx) => (
                    <img
                      key={idx}
                      src={img}
                      onClick={() => setCurrentImageIndex(idx)}
                      className={`h-20 w-28 object-cover rounded-lg cursor-pointer transition-all border-2 flex-shrink-0 ${currentImageIndex === idx ? 'border-blue-500 opacity-100' : 'border-transparent opacity-60 hover:opacity-100'
                        }`}
                    />
                  ))}
                </div>
              </div>
            ) : (
              <div className="w-full h-[400px] bg-gray-100 rounded-xl flex flex-col items-center justify-center text-gray-400 gap-2">
                <ImageOff size={48} strokeWidth={1.5} className="text-gray-300" />
                <span className="font-semibold text-sm">Фотографии отсутствуют</span>
              </div>
            )}
          </div>

          {/* --- ГРУППИРОВАННЫЕ ХАРАКТЕРИСТИКИ --- */}
          {payload.features && payload.features.length > 0 && (
            <div className="bg-white rounded-2xl p-6 shadow-sm border border-gray-200">
              <h2 className="text-xl font-bold text-gray-900 mb-6">Характеристики</h2>

              <div className="space-y-7"> {/* Большой отступ между группами */}

                {/* Перебираем массив объектов напрямую */}
                {payload.features.map((group, groupIdx) => {

                  // Защита: если внутри группы почему-то нет атрибутов, пропускаем её
                  if (!group.attributes || Object.keys(group.attributes).length === 0) return null;

                  return (
                    <div key={groupIdx}>
                      {/* Название группы */}
                      <h3 className="text-xs font-bold text-gray-400 uppercase tracking-widest mb-3">
                        {group.group_name}
                      </h3>

                      {/* Список характеристик в одну колонку */}
                      <div className="flex flex-col space-y-2.5">

                        {/* Здесь оставляем Object.entries, так как attributes - это словарь (объект) */}
                        {Object.entries(group.attributes).map(([key, value]) => (
                          <div key={key} className="flex justify-between items-baseline border-b border-gray-100 pb-1.5 border-dotted">

                            {/* Название характеристики (переводим ключ в русский текст) */}
                            <span className="text-gray-500 min-w-[40%] pr-4 text-sm">
                              {FEATURE_NAMES[key] || key}
                            </span>

                            {/* Значение характеристики */}
                            <span className="font-medium text-gray-900 text-right break-words max-w-[60%] leading-snug text-sm">
                              {formatAttributeValue(value)}
                            </span>

                          </div>
                        ))}

                      </div>
                    </div>
                  );
                })}
              </div>
            </div>
          )}

          {/* --- ОПИСАНИЕ --- */}
          <div className="bg-white rounded-2xl p-6 shadow-sm border border-gray-200">
            <h2 className="text-xl font-bold text-gray-900 mb-4">Описание</h2>
            <div className="relative">
              <div className={`transition-all duration-300 ${!isDescExpanded ? 'max-h-[250px] overflow-hidden' : ''}`}>
                {payload.description ? (
                  <>
                    <div className="text-gray-700 leading-relaxed space-y-3 text-sm md:text-base" dangerouslySetInnerHTML={{ __html: payload.description }} />
                    {payload.headline && (
                      <div className="mt-6 p-4 bg-yellow-50 border border-yellow-100 rounded-xl text-sm text-gray-700 italic">
                        <strong className="font-bold mr-1">Примечание:</strong> {payload.headline}
                      </div>
                    )}
                  </>
                ) : payload.headline ? (
                  <div className="text-gray-700 leading-relaxed text-base font-medium">{payload.headline}</div>
                ) : (
                  <div className="text-gray-400 italic">Описание отсутствует</div>
                )}
              </div>
              {!isDescExpanded && (
                <div className="absolute bottom-0 left-0 w-full h-24 bg-gradient-to-t from-white to-transparent pointer-events-none"></div>
              )}
            </div>
            <button
              onClick={() => setIsDescExpanded(!isDescExpanded)}
              className="mt-4 text-blue-600 font-medium hover:underline flex items-center gap-1"
            >
              {isDescExpanded ? 'Свернуть описание' : 'Читать полностью'}
              <svg className={`w-4 h-4 transition-transform ${isDescExpanded ? 'rotate-180' : ''}`} fill="none" stroke="currentColor" viewBox="0 0 24 24"><path strokeLinecap="round" strokeLinejoin="round" strokeWidth="2" d="M19 9l-7 7-7-7" /></svg>
            </button>
          </div>
        </div>

        {/* === ПРАВАЯ КОЛОНКА (Сайдбар) === */}
        <div className="relative">
          <div className="top-24 bg-white rounded-2xl p-6 shadow-xl border border-gray-100">

            {/* Статус и Источник */}
            {isArchived && (
              <div className="bg-red-50 text-red-600 border border-red-100 p-3 rounded-xl mb-5 text-center font-bold text-sm">
                Объявление снято с публикации
              </div>
            )}
            <div className="flex justify-between items-center mb-5 text-xs font-medium">
              <span className={`px-2.5 py-1 rounded-md text-white uppercase tracking-wider font-bold ${best_item.source === 'kufar' ? 'bg-green-500' : 'bg-yellow-600'}`}>
                {best_item.source}
              </span>
              <span className="text-gray-400 flex items-center gap-1.5" title="Время обновления данных в нашей системе">
                <Clock size={14} />
                {new Date(best_item.parsed_at).toLocaleDateString('ru-RU', {
                  day: '2-digit', month: '2-digit', year: 'numeric',
                  hour: '2-digit', minute: '2-digit'
                })}

              </span>
            </div>

            {/* Цена */}
            <div className="mb-6 pb-6 border-b border-gray-100">
              <div className="text-4xl font-extrabold text-gray-900 mb-1 tracking-tight">
                {mainPrice}
              </div>

              {/* Блок второстепенных цен */}
              <div className="text-gray-500 flex justify-between text-sm mt-2 font-medium">
                {subPrice && <span>{subPrice}</span>}

                {/* Отдельно выводим справочную цену за метр из payload, если она есть и основная цена не за метр */}
                {payload.price_per_square_meter && best_item.price_type !== 'per_m2' && (
                  <span>~ ${payload.price_per_square_meter} / м²</span>
                )}
              </div>
            </div>

            {/* Карточка продавца */}
            {payload.seller && (
              <div className="bg-slate-50 border border-slate-200 p-5 rounded-xl mb-6">
                {payload.seller.type !== 'unknown' && (
                  <div className="inline-block px-2.5 py-0.5 mb-3 rounded text-[10px] font-bold uppercase tracking-wider bg-slate-200 text-slate-700">
                    {payload.seller.type === 'agency' ? 'Агентство' :
                      payload.seller.type === 'owner' ? 'Собственник' : 'Застройщик'}
                  </div>
                )}

                <p className="text-lg font-bold text-gray-900 mb-3 leading-tight">
                  {payload.seller.name || 'Продавец не указан'}
                </p>

                {payload.seller.phones && payload.seller.phones.length > 0 && (
                  <div className="flex flex-col gap-1 mb-4">
                    {payload.seller.phones.map((phone, idx) => (
                      <a key={idx} href={`tel:${phone}`} className="text-lg font-bold text-gray-800 hover:text-blue-600 transition-colors w-fit">
                        {phone}
                      </a>
                    ))}
                  </div>
                )}

                {payload.seller.contacts && payload.seller.contacts.length > 0 && (
                  <div className="flex flex-col gap-2 mt-3 mb-2">
                    {payload.seller.contacts.map((contact, idx) => (
                      <div key={idx} className="flex items-start gap-2 text-sm">
                        <span className="text-gray-400 shrink-0">{contact.label}:</span>
                        {contact.label.includes('Email') || contact.label.includes('Сайт') ? (
                          <a href={contact.label.includes('Email') ? `mailto:${contact.value}` : contact.value} target="_blank" rel="noreferrer" className="text-blue-600 font-medium hover:underline break-all">
                            {contact.value}
                          </a>
                        ) : (
                          <span className="text-gray-700 font-medium">{contact.value}</span>
                        )}
                      </div>
                    ))}
                  </div>
                )}

                {payload.seller.legal_info && payload.seller.legal_info.length > 0 && (
                  <div className="mt-4 pt-4 border-t border-slate-200/60 text-xs text-gray-500 space-y-1.5">
                    {payload.seller.legal_info.map((info, idx) => (
                      <div key={idx} className="flex gap-2">
                        <span className="shrink-0">{info.label}:</span>
                        <span className="text-gray-700 font-medium break-words">{info.value}</span>
                      </div>
                    ))}
                  </div>
                )}
              </div>
            )}

            {/* Кнопки действий */}
            <div className="space-y-3">
              <a href={best_item.ad_link} target="_blank" rel="noreferrer" className="flex items-center justify-center gap-2 w-full py-3 bg-green-500 hover:bg-green-600 text-white font-bold rounded-xl transition-colors shadow-sm">
                Смотреть на {best_item.source}
              </a>

              {mainPrice !== 'Договорная' && (
                <button
                  onClick={() => setIsHistoryModalOpen(true)}
                  className="flex items-center justify-center gap-2 w-full py-3 bg-blue-50 hover:bg-blue-100 text-blue-700 font-bold rounded-xl transition-colors"
                >
                  <History size={18} />
                  История цен
                </button>
              )}

              <button
                onClick={() => favoritesStore.toggleFavorite(best_item.master_id)}
                className={`flex items-center justify-center gap-2 w-full py-3 font-bold rounded-xl transition-colors border ${isFavorite ? 'bg-red-50 hover:bg-red-100 text-red-600 border-red-200' : 'bg-white hover:bg-gray-50 text-gray-700 border-gray-300'
                  }`}
              >
                <Heart size={18} className={isFavorite ? "fill-current" : ""} />
                {isFavorite ? 'В избранном' : 'В избранное'}
              </button>

              <button
                onClick={handleActualize}
                disabled={isActualizing}
                className="flex items-center justify-center gap-2 w-full py-3 bg-slate-800 hover:bg-slate-900 text-white font-bold rounded-xl transition-colors disabled:bg-slate-400 mt-2 shadow-sm"
              >
                <RefreshCw size={18} className={isActualizing ? 'animate-spin' : ''} />
                {isActualizing ? 'Актуализируем...' : 'Актуализировать объект'}
              </button>

              {activeTaskId && task?.status !== 'FAILED' && (
                <div className="p-4 bg-slate-50 border border-slate-200 rounded-xl mt-3 shadow-inner">
                  <ProgressBar taskId={activeTaskId} />
                  {task?.status === 'COMPLETED' && (
                    <div className="flex items-center justify-center gap-1.5 text-green-600 font-bold mt-3 text-sm bg-green-50 py-1.5 rounded-lg border border-green-100">
                      <CheckCircle2 size={16} />
                      Данные актуальны
                    </div>
                  )}
                </div>
              )}
            </div>
          </div>
        </div>

      </div>

      {/* === БЛОК ДУБЛИКАТОВ === */}
      {duplicates && duplicates.length > 0 && (
        <div className="container mx-auto px-4 max-w-6xl mt-16 border-t border-gray-200 pt-10">
          <div className="flex items-center gap-3 mb-6">
            <h2 className="text-2xl font-bold text-gray-900">Похожие объявления</h2>
            <span className="bg-gray-100 text-gray-600 font-bold px-3 py-1 rounded-full text-sm">
              {duplicates.length}
            </span>
          </div>

          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-5">
            {duplicates.map((dup) => {
              // Работаем с новым DTO SearchItem
              const isDupArchived = dup.status === 'archived';
              // У нас нет поля "источник" в SearchItem, но мы можем попытаться "угадать" его из ссылки, если бэкенд его не прислал

              // const dupImage = dup.images && dup.images.length > 0 ? dup.images[0] : 'https://via.placeholder.com/150?text=Нет+фото';
              const hasImages = dup.images && dup.images.length > 0;

              const { main: dupMainPrice } = formatPrice(dup.price_usd, dup.price_byn, dup.price_type);

              return (
                <a
                  key={dup.master_id}
                  href={dup.ad_link}
                  target="_blank"
                  rel="noreferrer"
                  className={`flex items-stretch gap-4 p-4 rounded-xl border transition-all hover:shadow-lg group ${isDupArchived ? 'bg-gray-50 border-gray-200 opacity-60' : 'bg-white border-gray-200 hover:border-blue-300'
                    }`}
                >
                  <div className="w-24 h-24 flex-shrink-0 rounded-lg overflow-hidden relative bg-gray-100">
                    {hasImages ? (
                      <img
                        src={dup.images[0]}
                        alt="Фото объекта"
                        className="w-full h-full object-cover group-hover:scale-105 transition-transform duration-300"
                      />
                    ) : (
                      // заглушка
                      <div className="flex flex-col items-center justify-center text-gray-400 gap-1.5 select-none">
                        <ImageOff size={15} strokeWidth={1.5} className="text-gray-300" />
                        <span className="text-xs font-semibold tracking-wide">Нет фотографии</span>
                      </div>
                    )}

                    <div className={`absolute bottom-0 left-0 w-full text-center text-[9px] font-extrabold text-white uppercase tracking-widest py-1 shadow-sm ${dup.source === 'kufar' ? 'bg-green-500' : 'bg-yellow-600'
                      }`}>
                      {dup.source}
                    </div>
                  </div>

                  <div className="flex flex-col justify-between flex-grow overflow-hidden py-0.5">
                    <div>
                      <div>
                        {/* Выводим цену дубликата */}
                        <div className="font-extrabold text-gray-900 text-lg leading-tight mb-1.5 group-hover:text-blue-600 transition-colors">
                          {dupMainPrice}
                        </div>
                        <div className="text-xs font-medium text-gray-600 line-clamp-2 leading-snug">
                          {dup.title || dup.address}
                        </div>
                      </div>
                    </div>

                    <div className="mt-2 flex items-center justify-between">
                      {isDupArchived ? (
                        <span className="text-[10px] text-red-600 font-bold uppercase tracking-wider bg-red-50 px-2 py-0.5 rounded border border-red-100">В архиве</span>
                      ) : (
                        <span className="text-xs text-blue-600 font-bold group-hover:underline flex items-center gap-1">
                          Перейти <svg className="w-3 h-3" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path strokeLinecap="round" strokeLinejoin="round" strokeWidth="2" d="M10 6H6a2 2 0 00-2 2v10a2 2 0 002 2h10a2 2 0 002-2v-4M14 4h6m0 0v6m0-6L10 14" /></svg>
                        </span>
                      )}
                    </div>
                  </div>
                </a>
              );
            })}
          </div>
        </div>
      )}

      {/* Модалка истории */}
      <PriceHistoryModal
        isOpen={isHistoryModalOpen}
        onClose={() => setIsHistoryModalOpen(false)}
        masterId={currentDetails.master_id}
      />
    </div>
  );
});