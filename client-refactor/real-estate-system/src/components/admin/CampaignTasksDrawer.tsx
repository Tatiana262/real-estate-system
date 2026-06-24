// src/pages/Admin/components/CampaignTasksDrawer.tsx
import { observer } from 'mobx-react-lite';
import type { Campaign } from '../../types/admin';
import { useStore } from '../../stores/RootStore';
import { ProgressBar } from '../ui/ProgressBar';
import { useEffect, useState } from 'react';
import { ConfirmModal } from './ConfirmModal';
import { STRATEGY_NAMES } from '../../utils/strategies';
import { Trash2 } from 'lucide-react';


interface Props {
    campaign: Campaign | null;
    onClose: () => void;
}

export const CampaignTasksDrawer = observer(({ campaign, onClose }: Props) => {
    const { adminStore, taskStore, realEstateStore } = useStore();
    const [taskToDelete, setTaskToDelete] = useState<string | null>(null);

    useEffect(() => {
        if (campaign) {
            // ПРИ ОТКРЫТИИ: записываем ID открытой кампании
            adminStore.setOpenedDrawer(campaign.id);
            adminStore.fetchTasksForCampaign(campaign.id);
        }

        return () => {
            // ПРИ ЗАКРЫТИИ: очищаем ID
            adminStore.setOpenedDrawer(null);
        };
    }, [campaign]);


    const hasActiveTasks = adminStore.campaignTasks.some(taskStub => {
        const liveTask = taskStore.tasks.get(taskStub.id) || taskStub;
        return liveTask.status === 'PENDING' || liveTask.status === 'RUNNING';
    });
    const isLogEmpty = !adminStore.isTasksLoading && adminStore.campaignTasks.length === 0;
    const shouldSync = !!campaign && (hasActiveTasks || isLogEmpty);

    useEffect(() => {
        if (!shouldSync) return;

        // Функция обновления
        const update = () => {
            console.log('Drawer в фокусе: получаем данные задач');
            adminStore.fetchTasksForCampaignBackground(campaign!.id);
        }
        // Интервал 5 секунд
        // const interval = setInterval(update, 5000);

        // Слушатель фокуса (без лога, просто делает дело)
        window.addEventListener('focus', update);

        return () => {
            //   clearInterval(interval);
            window.removeEventListener('focus', update);
        };
    }, [shouldSync, campaign]);

    // // 3. Поллинг для подхвата новых PENDING задач
    // useEffect(() => {
    //     let interval: ReturnType<typeof setInterval>;

    //     if (campaign && (hasActiveTasks || isLogEmpty)) {
    //         interval = setInterval(() => {
    //             adminStore.fetchTasksForCampaignBackground(campaign.id);
    //         }, 5000);
    //     }

    //     return () => clearInterval(interval);
    // }, [campaign, hasActiveTasks, isLogEmpty, adminStore]);

    // useEffect(() => {
    //     const handleFocus = () => {
    //       // Если Drawer открыт и мы ожидаем обновления...
    //       if (campaign && (hasActiveTasks || isLogEmpty)) {
    //         console.log('👀 Фокус возвращен: Обновляем лог задач...');
    //         adminStore.fetchTasksForCampaignBackground(campaign.id);
    //       }
    //     };

    //     window.addEventListener('focus', handleFocus);
    //     // Очищаем слушатель при размонтировании
    //     return () => window.removeEventListener('focus', handleFocus);
    //   }, [campaign, hasActiveTasks, isLogEmpty, adminStore]);

    if (!campaign) return null;

    return (
        <>
            {/* Затемнение фона */}
            <div className="fixed inset-0 bg-black/40 z-[60] transition-opacity" onClick={onClose}></div>

            {/* Панель */}
            <div className="fixed inset-y-0 right-0 w-full max-w-md bg-white shadow-2xl z-[70] flex flex-col transition-transform">

                {/* Шапка панели */}
                <div className="p-6 border-b bg-gray-50 flex justify-between items-start">
                    <div className="flex flex-col gap-2 overflow-hidden">
                        <h2 className="text-xl font-bold text-gray-900 leading-none">Мониторинг задач</h2>

                        {/* Строка 1: Источник и Стратегия (Главная информация) */}
                        <div className="flex items-center gap-2 mt-1">
                            <span className={`px-2 py-0.5 rounded text-[10px] font-extrabold uppercase tracking-wider text-white shadow-sm flex-shrink-0 ${campaign.source === 'kufar' ? 'bg-green-500' : 'bg-yellow-500'
                                }`}>
                                {campaign.source}
                            </span>
                            <span className="text-sm font-bold text-gray-800 leading-tight">
                                {STRATEGY_NAMES[campaign.strategy] || campaign.strategy}
                            </span>
                        </div>

                        {/* Строка 2: Категория и Локация (Контекст) */}
                        <div className="flex items-center gap-1.5 text-xs text-gray-500 font-medium">
                            <span>
                                {realEstateStore.getDictTitle(campaign.category, 'categories')}
                            </span>
                            <span className="text-gray-300">•</span>
                            <span className="truncate">
                                {realEstateStore.getDictTitle(campaign.location, 'regions')}
                            </span>
                        </div>
                    </div>

                    {/* Кнопка закрытия */}
                    <button
                        onClick={onClose}
                        className="w-10 h-10 -mr-2 flex-shrink-0 flex items-center justify-center rounded-full hover:bg-gray-200 text-gray-400 hover:text-gray-600 transition-colors"
                    >
                        <svg className="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth="2" d="M6 18L18 6M6 6l12 12" />
                        </svg>
                    </button>
                </div>

                {/* Список задач */}
                <div className="flex-grow overflow-y-auto p-6 space-y-6">
                    {adminStore.isTasksLoading && adminStore.campaignTasks.length === 0 ? (
                        <div className="text-center py-10">Загрузка истории...</div>
                    ) : adminStore.campaignTasks.length === 0 ? (
                        <div className="text-center py-10 text-gray-400 italic">Запусков еще не было</div>
                    ) : (
                        adminStore.campaignTasks.map((taskStub) => {
                            // Берем живые данные из TaskStore (там они обновляются через SSE)
                            const liveTask = taskStore.tasks.get(taskStub.id) || taskStub;
                            const isFinished = liveTask.status === 'COMPLETED' || liveTask.status === 'FAILED';

                            return (
                                <div key={liveTask.id} className={`group relative p-4 rounded-xl border transition-all ${isFinished ? 'bg-gray-50' : 'bg-blue-50 border-blue-100 shadow-sm'
                                    }`}>

                                    {isFinished && (
                                        <button
                                            onClick={(e) => {
                                                e.stopPropagation();
                                                setTaskToDelete(liveTask.id);
                                            }}
                                            className="absolute -top-2 -right-2 w-7 h-7 bg-white border border-gray-200 text-gray-400 hover:text-red-500 hover:border-red-200 rounded-full flex items-center justify-center shadow-sm opacity-0 group-hover:opacity-100 transition-opacity z-10"
                                            title="Удалить из истории"
                                        >
                                            <Trash2 size={14} />
                                        </button>

                                    )}

                                    <div className="flex justify-between items-start mb-3">
                                        <div>
                                            <span className={`text-[10px] font-bold uppercase px-2 py-0.5 rounded ${liveTask.origin === 'SCHEDULED' ? 'bg-purple-100 text-purple-700' : 'bg-orange-100 text-orange-700'
                                                }`}>
                                                {liveTask.origin === 'SCHEDULED' ? 'По графику' : 'Ручной'}
                                            </span>
                                            {/* <p className="text-[10px] text-gray-400 mt-1">ID: {liveTask.id.slice(0, 8)}...</p> */}
                                        </div>
                                        <span className="text-[11px] text-gray-500">
                                            {new Date(liveTask.created_at).toLocaleString('ru-RU', { hour: '2-digit', minute: '2-digit', day: '2-digit', month: '2-digit' })}
                                        </span>
                                    </div>

                                    {/* Если задача активна — показываем прогресс-бар с SSE-обновлениями */}
                                    {!isFinished ? (
                                        <ProgressBar taskId={liveTask.id} />
                                    ) : (
                                        /* Если завершена — просто итоговую статистику */
                                        <div className="space-y-2">
                                            <div className="flex justify-between items-center">
                                                <span className={`text-xs font-bold ${liveTask.status === 'FAILED' ? 'text-red-600' : 'text-green-600'}`}>
                                                    {liveTask.status === 'COMPLETED' ? 'ЗАВЕРШЕНО' : 'ОШИБКА'}
                                                </span>
                                                <span className="text-xs font-mono text-gray-500">
                                                    {liveTask.progress.expected} объектов
                                                </span>
                                            </div>
                                            <div className="grid grid-cols-4 gap-1 text-center">
                                                <div className="bg-white p-1 rounded border text-[10px]"><p className="text-gray-400">New</p><p className="font-bold">{liveTask.progress.new}</p></div>
                                                <div className="bg-white p-1 rounded border text-[10px]"><p className="text-gray-400">Update</p><p className="font-bold">{liveTask.progress.updated}</p></div>
                                                <div className="bg-white p-1 rounded border text-[10px]"><p className="text-gray-400">Ping</p><p className="font-bold">{liveTask.progress.pinged}</p></div>
                                                <div className="bg-white p-1 rounded border text-[10px]"><p className="text-gray-400">Error</p><p className="font-bold">{liveTask.progress.errors}</p></div>
                                            </div>
                                        </div>
                                    )}
                                </div>
                            );
                        })
                    )}
                </div>

                <ConfirmModal
                    isOpen={!!taskToDelete}
                    title="Очистить лог?"
                    message="Запись об этой задаче будет удалена из истории"
                    onConfirm={() => {
                        if (taskToDelete) adminStore.deleteTask(taskToDelete);
                    }}
                    onCancel={() => setTaskToDelete(null)}
                />
            </div>
        </>
    );
});