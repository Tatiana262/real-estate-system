import { createContext, useContext } from 'react';
import { AuthStore } from './AuthStore';
import { RealEstateStore } from './RealEstateStore';
import { FavoritesStore } from './FavoritesStore';
import { TaskStore } from './TaskStore';
import { AdminStore } from './AdminStore';

export class RootStore {
  authStore: AuthStore;
  realEstateStore: RealEstateStore;
  favoritesStore: FavoritesStore;

  taskStore: TaskStore;
  adminStore: AdminStore;

  constructor() {
    this.authStore = new AuthStore(this);
    this.realEstateStore = new RealEstateStore(this);
    this.favoritesStore = new FavoritesStore(this);

    this.taskStore = new TaskStore(this);
    this.adminStore = new AdminStore(this);
  }
}

export const rootStore = new RootStore();
export const StoreContext = createContext(rootStore);

export const useStore = () => useContext(StoreContext);