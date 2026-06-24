import { computed, makeAutoObservable, runInAction } from 'mobx';
import { RootStore } from './RootStore';
import api from '../api/instance';
import type { FavoritesResponse, ListingDetailsItem } from '../types/realEstate';
import type { AxiosError } from 'axios';
import toast from 'react-hot-toast';

export class FavoritesStore {
  rootStore: RootStore;
  
  // Здесь храним ID избранных (для быстрой проверки на карточках)
  favoriteIds = new Set<string>();
  
  // Здесь храним полные данные для страницы "Избранное"
  favoriteItems: ListingDetailsItem[] = [];
  
  isLoading: boolean = false;

  totalFavorites: number = 0;
  currentPage: number = 1;
  limit: number = 20;

  constructor(rootStore: RootStore) {
    makeAutoObservable(this, { 
        rootStore: false,
        totalPages: computed, 
    });
    this.rootStore = rootStore;
  }

  get totalPages(): number {
    return Math.ceil(this.totalFavorites / this.limit);
  }

  setPage = (page: number) => {
    if (page < 1 || page > this.totalPages) return;
    this.currentPage = page;
    this.fetchFavoriteItems();
    window.scrollTo({ top: 0, behavior: 'smooth' });
  }

  // --- ЗАГРУЗКА ДАННЫХ ---

  async fetchInitialFavoritesData() {
    if (!this.rootStore.authStore.isAuth) return;

    try {
      // Выполняем два легких запроса параллельно для скорости
      const { data } = await api.get<string[]>('/favorites/ids');

      runInAction(() => {
        this.favoriteIds = new Set(data);
        this.totalFavorites = data.length;
      });
    } catch (e) {
      console.error('Ошибка загрузки данных избранного', e);
    }
  }

  // Получаем только ID (вызывать после логина!)
//   async fetchFavoriteIds() {
//     // Если пользователь не авторизован, не делаем ничего
//     if (!this.rootStore.authStore.isAuth) return;
    
//     try {
//       const { data } = await api.get<string[]>('/favorites/ids');
//       runInAction(() => {
//         this.favoriteIds = new Set(data);
//       });
//     } catch (e) {
//       console.error('Ошибка загрузки ID избранного', e);
//     }
//   }

  // Получаем полные объекты для страницы "Избранное"
  async fetchFavoriteItems() {
    this.isLoading = true;
    try {
      // Передаем limit и offset, рассчитанный на основе currentPage
      const offset = (this.currentPage - 1) * this.limit;
      const { data } = await api.get<FavoritesResponse>('/favorites', {
        params: { limit: this.limit, offset }
      });

      runInAction(() => {
        this.favoriteItems = data.data;
        this.totalFavorites = data.total;
      });
    } catch (e) {
      console.error('Ошибка загрузки избранного', e);
    } finally {
      runInAction(() => { this.isLoading = false; });
    }
  }


  // --- ДЕЙСТВИЯ ---

  // Добавить в избранное
  async addFavorite(masterId: string) {
    try {
      await api.post('/favorites', { master_object_id: masterId });

      runInAction(() => {
        this.favoriteIds.add(masterId);
        this.totalFavorites++;
      });
    } catch (e) {
      const err = e as AxiosError;
      if (err.response?.status === 401) {
        toast.error('Войдите в аккаунт');
      } else {
        console.error('Ошибка при добавлении в избранное', e)
      }
    }
  }

  // Удалить из избранного
  async removeFavorite(masterId: string) {
    try {
      await api.delete(`/favorites/${masterId}`);
      runInAction(() => {
        this.favoriteIds.delete(masterId);
        this.totalFavorites--; 

        this.favoriteItems = this.favoriteItems.filter(item => item.master_id !== masterId);
      });
    } catch (e) {
      console.error('Ошибка удаления из избранного', e);
    }
  }

  // Универсальный метод для переключения
  toggleFavorite = (masterId: string) => {
    if (this.favoriteIds.has(masterId)) {
      this.removeFavorite(masterId);
    } else {
      this.addFavorite(masterId);
    }
  }
  
  // Метод для очистки данных при логауте
  clearFavorites() {
    this.favoriteIds.clear();
    this.favoriteItems = [];
  }
}