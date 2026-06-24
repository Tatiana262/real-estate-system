import { observer } from 'mobx-react-lite';

export const Pagination = observer(({ store }: { store: any }) => {
  
  const { currentPage, totalPages, setPage } = store;

  if (totalPages <= 1) return null;

  // Логика генерации массива страниц (например: 1, 2, 3, ..., 159)
  const getPages = () => {
    const pages: (number | string)[] = [];
    const range = 2; // Сколько страниц показывать по бокам от текущей

    for (let i = 1; i <= totalPages; i++) {
      if (
        i === 1 || // Всегда первая
        i === totalPages || // Всегда последняя
        (i >= currentPage - range && i <= currentPage + range) // Окрестность текущей
      ) {
        pages.push(i);
      } else if (pages[pages.length - 1] !== '...') {
        pages.push('...');
      }
    }
    return pages;
  };

  return (
    <div className="flex items-center justify-center gap-2 mt-12 pb-12 text-gray-600 font-medium">
      {/* Кнопка Назад */}
      <button
        onClick={() => setPage(currentPage - 1)}
        disabled={currentPage === 1}
        className="flex items-center gap-1 px-3 py-2 hover:text-blue-600 disabled:text-gray-300 disabled:cursor-not-allowed transition-colors"
      >
        <svg className="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path strokeLinecap="round" strokeLinejoin="round" strokeWidth="2" d="M15 19l-7-7 7-7"/></svg>
        Назад
      </button>

      {/* Цифры */}
      <div className="flex items-center gap-1">
        {getPages().map((page, index) => (
          <button
            key={index}
            onClick={() => typeof page === 'number' && setPage(page)}
            disabled={page === '...'}
            className={`min-w-[40px] h-10 flex items-center justify-center rounded-lg transition-all ${
              page === currentPage
                ? 'bg-slate-600 text-white shadow-md' // Цвет как на вашем скрине
                : page === '...' 
                ? 'cursor-default' 
                : 'hover:bg-gray-200'
            }`}
          >
            {page}
          </button>
        ))}
      </div>

      {/* Кнопка Далее */}
      <button
        onClick={() => setPage(currentPage + 1)}
        disabled={currentPage === totalPages}
        className="flex items-center gap-1 px-3 py-2 hover:text-blue-600 disabled:text-gray-300 disabled:cursor-not-allowed transition-colors"
      >
        Далее
        <svg className="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path strokeLinecap="round" strokeLinejoin="round" strokeWidth="2" d="M9 5l7 7-7 7"/></svg>
      </button>
    </div>
  );
});