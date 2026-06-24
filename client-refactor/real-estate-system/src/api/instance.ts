import axios from 'axios';

const api = axios.create({
  baseURL: import.meta.env.VITE_API_URL || 'http://localhost:8080', 
  withCredentials: true,
});

let isRefreshing = false; // Сигнализирует, идет ли сейчас процесс обновления
let failedQueue: any[] = []; // Очередь из упавших запросов, которые ждут новый токен

// Функция для обработки накопившейся очереди
const processQueue = (error: any, token: string | null = null) => {
  failedQueue.forEach((prom) => {
    if (error) {
      prom.reject(error);
    } else {
      prom.resolve(token);
    }
  });
  failedQueue = [];
};

// Перехватчик ответов
api.interceptors.response.use(
  (response) => response,
  async (error) => {
    const originalRequest = error.config;

    // Если сервер ответил 401 (Устарел Access Token) и мы еще не пробовали его обновить
    if (error.response?.status === 401 && originalRequest && !originalRequest._isRetry) {
      
      // Защита от бесконечного цикла: если 401 пришел от самих эндпоинтов авторизации - прерываем
      if (originalRequest.url?.includes('/auth/refresh') || originalRequest.url?.includes('/auth/login')) {
        return Promise.reject(error);
      }

      originalRequest._isRetry = true; // Помечаем, что это повторный запрос

      if (isRefreshing) {
        // Мы возвращаем Promise, который разрешится только тогда,
        // когда первый запрос получит новый токен.
        return new Promise((resolve, reject) => {
          failedQueue.push({ resolve, reject });
        })
          .then((token) => {
            originalRequest.headers['Authorization'] = `Bearer ${token}`;
            return api.request(originalRequest); // Повторяем запрос со свежим токеном
          })
          .catch((err) => {
            return Promise.reject(err);
          });
      }

      isRefreshing = true;

      try {
        // Делаем фоновый запрос на обновление токена (кука refresh_token отправится сама)
        // Важно: используем чистый axios, а не наш api, чтобы не зациклить перехватчики
        const response = await axios.post(`${api.defaults.baseURL}/auth/refresh`, {}, {
          withCredentials: true 
        });

        // Достаем новый токен
        const newToken = response.data.access_token;

        // Устанавливаем новый токен в дефолтные заголовки нашего инстанса для будущих запросов
        api.defaults.headers.common['Authorization'] = `Bearer ${newToken}`;
        // Прикрепляем новый токен к текущему упавшему запросу и повторяем его
        originalRequest.headers['Authorization'] = `Bearer ${newToken}`;
        
        // Отправляем новый токен в Store, чтобы он сохранился в оперативной памяти
        window.dispatchEvent(new CustomEvent('auth:update_token', { detail: newToken }));

        // Разрешаем всю очередь накопившихся запросов, передавая им новый токен
        processQueue(null, newToken); 

        return api.request(originalRequest); // Повторяем запрос, который упал

      } catch (refreshError) {
        processQueue(refreshError, null);

        // Если рефреш не удался (например, кука тоже протухла)
        delete api.defaults.headers.common['Authorization'];
        // Генерируем событие, чтобы AuthStore разлогинил пользователя
        window.dispatchEvent(new Event('auth:logout'));
        return Promise.reject(refreshError);
      } finally {
        isRefreshing = false; // Сбрасываем флаг
      }
    }

    return Promise.reject(error);
  }
);

export default api;