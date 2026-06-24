// src/stores/TaskStore.ts
import { makeAutoObservable, ObservableMap, runInAction } from 'mobx';
import { fetchEventSource } from '@microsoft/fetch-event-source';
import { RootStore } from './RootStore';
import api from '../api/instance';
import type { Task } from '../types/admin';
import type { AxiosError } from 'axios';
import toast from 'react-hot-toast';

export class TaskStore {
  rootStore: RootStore;

  // Храним задачи в Мапе для быстрого доступа по ID: O(1)
  tasks = new ObservableMap<string, Task>();

  private abortController: AbortController | null = null;

  constructor(rootStore: RootStore) {
    makeAutoObservable(this, { rootStore: false });
    this.rootStore = rootStore;
  }

  // --- 1. SSE ПОДКЛЮЧЕНИЕ ---
  async connectSSE() {
    // Если уже подключены - сначала отключаемся
    this.disconnectSSE();

    const token = this.rootStore.authStore.accessToken;
    if (!token) return;

    this.abortController = new AbortController();

    try {
      await fetchEventSource(`${import.meta.env.VITE_API_URL || 'http://localhost:8080'}/tasks/stream`, {
        method: 'GET',
        headers: {
          'Authorization': `Bearer ${token}`,
          'Accept': 'text/event-stream',
        },
        signal: this.abortController.signal,

        async onopen(response) {
          if (response.ok && response.headers.get('content-type')?.includes('text/event-stream')) {
            console.log('✅ SSE Соединение установлено');
          } else {
            console.error('❌ Ошибка при открытии SSE', response);
          }
        },

        onmessage: (ev) => {
          // 1. Пропускаем пустые сообщения (keep-alive)
          if (!ev.data) return;
          try {
            const task: Task = JSON.parse(ev.data);

            if (ev.event === 'task.updated' || ev.event === 'task.finished') {
              runInAction(() => {
                // 1. Обновляем живую карту (для прогресс-баров)
                this.tasks.set(task.id, task);
                console.log('[SSE] сообщение', task.status);

                // 2. СВЯЗКА С DRAWER:
                const adminStore = this.rootStore.adminStore;

                // Если у задачи есть кампания И эта кампания сейчас открыта в Drawer
                if (task.campaign_id && adminStore.openedDrawerCampaignId === task.campaign_id) {

                  // Проверяем, нет ли её уже в списке
                  const exists = adminStore.campaignTasks.some(t => t.id === task.id);

                  if (!exists) {
                    // Если задачи нет (она только что родилась) — ДОБАВЛЯЕМ ЕЁ В НАЧАЛО СПИСКА
                    // Теперь она МГНОВЕННО появится в Drawer
                    adminStore.campaignTasks.unshift(task);
                    adminStore.fetchCampaignsBackground(); 
                  }
                }
        
                // Обновление дат
                if (ev.event === 'task.finished' && task.campaign_id) {
                  adminStore.fetchCampaignsBackground();
                }
              });
            }
          } catch (e) { console.error(e); }
        },

        onerror: (err) => {
          console.error('❌ SSE Error:', err);
          // Здесь можно выбросить ошибку, чтобы библиотека попробовала переподключиться
          throw err;
        },

        onclose: () => {
          console.log('🛑 SSE Соединение закрыто сервером');
        }
      });
    } catch (err) {
      console.error('Ошибка в цикле SSE:', err);
    }
  }

  disconnectSSE() {
    if (this.abortController) {
      this.abortController.abort();
      this.abortController = null;
      console.log('📡 SSE подписка отменена');
    }
  }

  async fetchTaskStatus(taskId: string) {
    try {
      const { data } = await api.get<Task>(`/tasks/${taskId}`);
      runInAction(() => {
        this.tasks.set(taskId, data);
      });
      return data;
    } catch (e) {
      console.error(`Не удалось получить статус задачи ${taskId}`, e);
      return null;
    }
  }

  // --- 2. ОДИНОЧНАЯ АКТУАЛИЗАЦИЯ (Для всех юзеров) ---
  async startSingleActualization(masterId: string): Promise<string | null> {
    try {
      const { data } = await api.post<{ task_id: string }>(`/actualize/${masterId}`);

      // Мы не ждем окончания! Просто возвращаем ID задачи фронтенду, 
      // чтобы он мог повесить слушателя на эту задачу из SSE
      return data.task_id;
    } catch (e) {
      const err = e as AxiosError;
      if (err.response?.status === 401) {
        toast.error('Войдите в аккаунт');
      } else {
        console.error('Ошибка запуска актуализации', e);
      }
      
      return null;
    }
  }

  // Вспомогательный метод для получения % прогресса
  getTaskProgressPercent(taskId: string): number {
    const task = this.tasks.get(taskId);
    if (!task || task.progress.expected === 0) return 0;

    const p = task.progress;
    const current = p.new + p.updated + p.pinged + p.errors;
    return Math.min(Math.round((current / p.expected) * 100), 100);
  }
}