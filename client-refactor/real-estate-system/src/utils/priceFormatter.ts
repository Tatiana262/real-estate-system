// src/utils/priceFormatter.ts

export const formatPrice = (
    priceUsd: number | undefined, 
    priceByn: number | undefined, 
    priceType: 'total' | 'per_m2' | 'per_person' | undefined
  ) => {
    const isNegotiable = (!priceUsd || priceUsd === 0) && (!priceByn || priceByn === 0);
    
    if (isNegotiable) {
      return {
        main: 'Договорная',
        sub: null
      };
    }
  
    // Определяем приписку (суффикс) на основе типа цены
    const suffix = priceType === 'per_m2' ? ' / м²' : priceType === 'per_person' ? ' / чел.' : '';
  
    // Если USD есть (и больше 0), он всегда главный
    if (priceUsd && priceUsd > 0) {
      return {
        main: `$${priceUsd.toLocaleString()}${suffix}`,
        sub: priceByn && priceByn > 0 ? `${priceByn.toLocaleString()} BYN${suffix}` : null
      };
    }
  
    // Если USD нет, но есть BYN, делаем BYN главным
    if (priceByn && priceByn > 0) {
      return {
        main: `${priceByn.toLocaleString()} BYN${suffix}`,
        sub: null // Доп. цены нет, так как USD отсутствует
      };
    }
  
    // Фолбэк (на всякий случай)
    return { main: 'Договорная', sub: null };
  };