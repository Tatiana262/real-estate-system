// src/stores/AdminStore.ts
import { makeAutoObservable, runInAction } from 'mobx';
import { RootStore } from './RootStore';
import api from '../api/instance';
import type { Campaign, CreateCampaignDTO, Task } from '../types/admin';
import { AxiosError } from 'axios';
import toast from 'react-hot-toast';

export class AdminStore {
  rootStore: RootStore;
  campaigns: Campaign[] = [];
  isLoading: boolean = false;

  campaignTasks: Task[] = [];
  isTasksLoading: boolean = false;

  private backgroundFetchTimer: ReturnType<typeof setTimeout> | null = null;

  openedDrawerCampaignId: string | null = null;

  constructor(rootStore: RootStore) {
    makeAutoObservable(this, { rootStore: false });
    this.rootStore = rootStore;
  }

  setOpenedDrawer(campaignId: string | null) {
    this.openedDrawerCampaignId = campaignId;
  }

  async fetchCampaigns() {
    this.isLoading = true;
    try {
      const { data } = await api.get<Campaign[]>('/campaigns');
      runInAction(() => { this.campaigns = data; });
    } catch (e) {
      console.error(e);
    } finally {
      runInAction(() => { this.isLoading = false; });
    }
  }

  async createCampaign(dto: CreateCampaignDTO) {
    try {
      await api.post('/campaigns', dto);
      // После успешного создания просто перезапрашиваем список
      await this.fetchCampaigns();
      toast.success('Кампания успешно создана!');
      return true; // Успех
    } catch (e) {
      const err = e as AxiosError;
      if (err.response?.status === 409) {
        toast.error('Такая кампания уже существует!');
      } else {
        toast.error('Ошибка при создании кампании');
      }
      return false;
    }
  }

  async updateCampaignSettings(id: string, interval: number, batch_size: number) {
    try {
      await api.patch(`/campaigns/${id}/settings`, { interval_minutes: interval, batch_size });
      runInAction(() => {
        const c = this.campaigns.find(c => c.id === id);
        if (c) {
          c.interval_minutes = interval;
          c.batch_size = batch_size;
        }
      });
      toast.success('Настройки успешно сохранены!');
      return true;
    } catch (e) {
      console.error(e);
      toast.error('Ошибка при сохранении настроек');
      return false;
    }
  }

  async toggleCampaignState(id: string, activate: boolean) {
    try {
      const endpoint = activate ? `/campaigns/${id}/activate` : `/campaigns/${id}/pause`;
      await api.post(endpoint);
      // Локально обновляем статус
      runInAction(() => {
        const c = this.campaigns.find(c => c.id === id);
        if (c) c.is_active = activate;
      });
      toast.success(activate ? 'Кампания активирована' : 'Кампания приостановлена');
    } catch (e) { 
      console.error(e); 
      toast.error('Не удалось изменить статус');
    }
  }

  async runCampaignNow(id: string) {
    try {
      const { data } = await api.post(`/campaigns/${id}/run`);
      toast.success('Задача успешно поставлена в очередь!');
      return data;
    } catch (e) {
      const err = e as AxiosError;
      if (err.response?.status === 429) {
        toast.error('Подождите! Кампания запускалась недавно.');
      } else {
        toast.error('Ошибка при запуске кампании');
      }
    }
  }

  
  async fetchTasksForCampaign(campaignId: string) {
    this.isTasksLoading = true;
    try {
      const { data } = await api.get<Task[]>(`/tasks/campaign/${campaignId}`);
      runInAction(() => this.handleTasksUpdate(data)); // <-- ИСПОЛЬЗУЕМ ХЕЛПЕР
    } finally {
      runInAction(() => { this.isTasksLoading = false; });
    }
  }

  // "Тихий" метод для поллинга (без лоадера, просто заменяет данные)
  async fetchTasksForCampaignBackground(campaignId: string) {
    try {
      const { data } = await api.get<Task[]>(`/tasks/campaign/${campaignId}`);
      runInAction(() => this.handleTasksUpdate(data)); // <-- ИСПОЛЬЗУЕМ ХЕЛПЕР
    } catch (e) { console.error(e); }
  }

  fetchCampaignsBackground() {
    if (this.backgroundFetchTimer) clearTimeout(this.backgroundFetchTimer);
    this.backgroundFetchTimer = setTimeout(async () => {
      try {
        const { data } = await api.get<Campaign[]>('/campaigns');
        runInAction(() => { this.campaigns = data; });
        console.log('✅ Таблица кампаний обновлена');
      } catch (e) { console.error(e); }
    }, 1500);
  }


    
    // try {
    //   const { data } = await api.get<Campaign[]>('/campaigns');
    //   runInAction(() => { this.campaigns = data; });
    // } catch (e) {
    //   console.error(e);
    // } 
  

  async deleteTask(taskId: string) {
    try {
      await api.delete(`/tasks/${taskId}`);
      
      runInAction(() => {
        // 1. Удаляем из локального списка Drawer
        this.campaignTasks = this.campaignTasks.filter(t => t.id !== taskId);
        
        // 2. Удаляем из глобального TaskStore (чтобы очистить память)
        this.rootStore.taskStore.tasks.delete(taskId);
      });
      toast.success('Запись удалена из истории');
    } catch (e) {
      console.error('Ошибка при удалении задачи', e);
      toast.error('Не удалось удалить задачу');
    }
  }

  async deleteCampaign(id: string) {
    try {
      await api.delete(`/campaigns/${id}`); 
      runInAction(() => {
        this.campaigns = this.campaigns.filter(c => c.id !== id);
      });
      toast.success('Кампания успешно удалена');
    } catch (e) {
      console.error('Ошибка при удалении кампании', e);
      toast.error('Не удалось удалить кампанию');
    }
  }

  handleTasksUpdate(freshTasks: Task[]) {
    // 1. Проверяем завершение, сравнивая freshTasks с текущим списком в Drawer (this.campaignTasks)
    const hasFinishedNow = freshTasks.some(freshTask => {
      const currentTaskInDrawer = this.campaignTasks.find(t => t.id === freshTask.id);
      
      // Если в Drawer задача была в процессе, а в новых данных она завершена
      return (currentTaskInDrawer?.status === 'RUNNING' || currentTaskInDrawer?.status === 'PENDING') && 
             (freshTask.status === 'COMPLETED' || freshTask.status === 'FAILED');
    });

    if (hasFinishedNow) {
      console.log('🔔 [Polling/Focus] Обнаружено завершение задачи. Обновляем даты кампаний...');
      this.fetchCampaignsBackground();
    }

    // 2. Обновляем локальный список Drawer
    runInAction(() => {
      this.campaignTasks = freshTasks;
    });

    // 3. Синхронизируем с глобальной мапой (чтобы ProgressBar в Drawer тоже обновился)
    freshTasks.forEach(task => {
      runInAction(() => {
        this.rootStore.taskStore.tasks.set(task.id, task);
      });
    });
  }


}