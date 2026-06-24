import { makeAutoObservable, runInAction } from 'mobx';
import api from '../api/instance';
import type { AuthResponse, LoginRequest, RegisterRequest, User } from '../types/auth';
import { RootStore } from './RootStore';
import { parseJwt } from '../utils/jwt';

export class AuthStore {
  rootStore: RootStore;

  accessToken: string | null = null;
  user: User | null = null;
  isAuth: boolean = false;
  isLoading: boolean = true;
  private isCheckingAuth = false;

  constructor(rootStore: RootStore) {
    makeAutoObservable(this, { rootStore: false });
    this.rootStore = rootStore;

    window.addEventListener('auth:logout', () => this.clearAuthData());
    window.addEventListener('auth:update_token', ((e: CustomEvent<string>) => {
      this.setAuthData(e.detail);
    }) as EventListener);
  }

  private async setAuthData(token: string) {
    runInAction(() => {
      this.accessToken = token;
      this.isAuth = true;
      this.user = parseJwt(token); // Достаем email и role прямо из токена
    });
    // Прописываем токен в заголовки Axios
    api.defaults.headers.common['Authorization'] = `Bearer ${token}`;

    // Грузим связанные данные пользователя (например, Избранное)
    await this.rootStore.favoritesStore.fetchInitialFavoritesData();
  }

  private clearAuthData() {
    runInAction(() => {
      this.accessToken = null;
      this.user = null;
      this.isAuth = false;
    });
    delete api.defaults.headers.common['Authorization'];
    this.rootStore.favoritesStore.clearFavorites();
  }

  async register(data: RegisterRequest) {
    try {
      const response = await api.post<AuthResponse>('/auth/register', data);
      await this.setAuthData(response.data.access_token);
    } catch (error) {
      throw error;
    }
  }

  // // Регистрация
  // async register(data: RegisterRequest) {
  //   try {
  //     const response = await api.post<AuthResponse>('/auth/register', data);
  //     localStorage.setItem('token', response.data.token);
  //     await this.checkAuth(); // Сразу валидируем токен, чтобы получить данные юзера
  //   } catch (error) {
  //     console.error('Registration error', error);
  //     throw error;
  //   }
  // }

  async login(data: LoginRequest) {
    try {
      const response = await api.post<AuthResponse>('/auth/login', data);
      await this.setAuthData(response.data.access_token);
    } catch (error) {
      throw error;
    }
  }

  // // Логин
  // async login(data: LoginRequest) {
  //   try {
  //     const response = await api.post<AuthResponse>('/auth/login', data);
  //     localStorage.setItem('token', response.data.token);
  //     await this.checkAuth(); // Сразу получаем юзера
  //   } catch (error) {
  //     console.error('Login error', error);
  //     throw error;
  //   }
  // }

  async checkAuth() {
    // Если запрос уже выполняется прямо сейчас — просто игнорируем второй вызов!
    if (this.isCheckingAuth) return;
    
    this.isCheckingAuth = true;
    this.isLoading = true;
    
    try {
      // Теперь этот запрос гарантированно улетит на сервер в единственном экземпляре!
      const response = await api.post<{access_token: string}>('/auth/refresh');
      await this.setAuthData(response.data.access_token);
    } catch (error) {
      console.error('Ошибка автоматического рефреша при старте', error);
      this.clearAuthData();
    } finally {
      runInAction(() => {
        this.isLoading = false;
        this.isCheckingAuth = false; // Сбрасываем флаг в конце
      });
    }
  }

  // // Валидация токена (получение данных пользователя)
  // async checkAuth() {
  //   this.isLoading = true;
  //   const token = localStorage.getItem('token');
    
  //   if (!token) {
  //     runInAction(() => { this.isLoading = false; });
  //     return;
  //   }

  //   try {
  //     // Axios сам подставит токен в Header. 
  //     // Если бэкенду всё еще нужно в body, замените на api.post('/auth/validate', { token })
  //     const response = await api.get<User>('/auth/validate');
      
  //     runInAction(() => {
  //       this.user = response.data;
  //       this.isAuth = true;
  //     });

  //     await this.rootStore.favoritesStore.fetchInitialFavoritesData();

  //   } catch (error) {
  //     console.error('Invalid token', error);
  //     this.logout(); // Если токен протух - разлогиниваем
  //   } finally {
  //     runInAction(() => { this.isLoading = false; });
  //   }
  // }

  // Выход
  async logout() {
    try {
      // Отправляем запрос с текущим токеном, чтобы сервер сбросил сессию и удалил куку
      await api.post('/auth/logout');
    } catch (e) {
      console.error('Ошибка логаута на сервере', e);
    } finally {
      // В любом случае очищаем фронтенд
      this.clearAuthData();
    }
  }

  // logout() {
  //   localStorage.removeItem('token');
  //   runInAction(() => {
  //     this.user = null;
  //     this.isAuth = false;
  //   });

  //   this.rootStore.favoritesStore.clearFavorites();
  // }
}