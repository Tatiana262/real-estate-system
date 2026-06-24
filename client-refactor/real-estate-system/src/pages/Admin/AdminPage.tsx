import { useEffect, useMemo, useState } from 'react';
import { observer } from 'mobx-react-lite';
import { useStore } from '../../stores/RootStore';
import { Link, Navigate } from 'react-router-dom';
import { HOME_ROUTE } from '../../utils/consts';
import type { Campaign } from '../../types/admin';
import { CampaignTasksDrawer } from '../../components/admin/CampaignTasksDrawer';
import { CreateCampaignModal } from '../../components/admin/CreateCampaignModal';
import { EditSettingsModal } from '../../components/admin/EditSettingsModal';
import { ConfirmModal } from '../../components/admin/ConfirmModal';
import { STRATEGY_NAMES } from '../../utils/strategies';
import { Play, Pause, Zap, Settings, Activity, Trash2, Plus, LayoutList } from 'lucide-react';


const formatInterval = (minutes: number): string => {
    if (minutes === 0) return 'Выкл.';
    if (minutes >= 1440 && minutes % 1440 === 0) return `${minutes / 1440} дн.`;
    if (minutes >= 60 && minutes % 60 === 0) return `${minutes / 60} ч.`;
    if (minutes >= 60) {
        const h = Math.floor(minutes / 60);
        const m = minutes % 60;
        return `${h} ч. ${m} мин.`;
    }
    return `${minutes} мин.`;
};

export const AdminPage = observer(() => {
    const { authStore, adminStore, realEstateStore } = useStore();
    const [selectedCampaign, setSelectedCampaign] = useState<Campaign | null>(null);
    const [isCreateModalOpen, setIsCreateModalOpen] = useState(false);
    const [editingCampaign, setEditingCampaign] = useState<Campaign | null>(null);
    const [campaignToDelete, setCampaignToDelete] = useState<string | null>(null);
    const [expandedSources, setExpandedSources] = useState<Record<string, boolean>>({
        kufar: true,
        realt: true
    });
    const [activeStrategies, setActiveStrategies] = useState<Record<string, string>>({});
    const [activeCategories, setActiveCategories] = useState<Record<string, string>>({});

    const toggleSource = (source: string) => {
        setExpandedSources(prev => ({ ...prev, [source]: !prev[source] }));
    };

    const handleOpenMonitoring = (camp: Campaign) => {
        setSelectedCampaign(camp);
        // adminStore.fetchTasksForCampaign(camp.id);
    };

    // При загрузке страницы получаем кампании
    useEffect(() => {
        adminStore.fetchCampaigns();
        if (!realEstateStore.commonDicts) {
            realEstateStore.fetchCommonDicts();
        }
    }, []);

    useEffect(() => {
        const handleFocus = () => {
            console.log('🏠 Админка в фокусе: проверяем актуальность дат...');
            adminStore.fetchCampaignsBackground();
        };

        window.addEventListener('focus', handleFocus);
        return () => window.removeEventListener('focus', handleFocus);
    }, []);


    // const getDictTitle = (sysName: string, type: 'categories' | 'regions') => {
    //     if (!realEstateStore.commonDicts) return sysName;
    //     const list = realEstateStore.commonDicts[type];
    //     return list.find(item => item.sys_name === sysName)?.title_ru || sysName;
    // };

    const groupedCampaigns = useMemo(() => {
        return adminStore.campaigns.reduce((acc, campaign) => {
            const source = campaign.source;
            if (!acc[source]) {
                acc[source] = [];
            }
            acc[source].push(campaign);
            return acc;
        }, {} as Record<string, typeof adminStore.campaigns>);
    }, [adminStore.campaigns]);

    // Защита роута (Security Guard)
    // Если не авторизован или не админ -> выкидываем на главную
    if (!authStore.isAuth || authStore.user?.role !== 'admin') {
        return <Navigate to={HOME_ROUTE} replace />;
    }

    return (
        <div className="min-h-screen bg-gray-50 pb-20">
            <div className="container mx-auto px-4 py-4">
                <Link to="/search" className="text-blue-600 hover:underline flex items-center gap-1">
                    &larr; Вернуться к поиску
                </Link>
            </div>

            {/* Шапка админки */}
            <div className="bg-white border-b shadow-sm">
                <div className="container mx-auto px-4 max-w-7xl py-6 flex justify-between items-center">
                    <div>
                        <h1 className="text-2xl font-bold text-gray-900">Управление парсингом</h1>
                        <p className="text-sm text-gray-500 mt-1">Настройка и мониторинг кампаний сбора данных</p>
                    </div>
                    <button
                        onClick={() => setIsCreateModalOpen(true)}
                        className="bg-blue-600 hover:bg-blue-700 text-white px-6 py-2.5 rounded-lg font-medium shadow-sm transition-colors flex items-center gap-2"
                    >
                        <Plus size={20} className="mr-1" />
                        Создать кампанию
                    </button>
                </div>
            </div>

            {/* Контент: Таблица */}
            {/* Контент: Кампании сгруппированные по карточкам-источникам */}
            <div className="container mx-auto max-w-7xl mt-8 space-y-6">
                {!adminStore.isLoading && adminStore.campaigns.length === 0 ? (
                    <div className="bg-white rounded-2xl shadow-sm border border-gray-200 p-12 flex flex-col items-center justify-center text-center">
                        <div className="w-24 h-24 bg-gray-50 rounded-full flex items-center justify-center mb-6">
                            <LayoutList size={48} className="text-gray-300" strokeWidth={1.5} />
                        </div>
                        <h3 className="text-xl font-bold text-gray-900 mb-2">Нет созданных кампаний</h3>
                        <p className="text-gray-500 max-w-md mb-8">
                            Парсер сейчас ничего не собирает. Создайте новую кампанию, чтобы настроить автоматический сбор данных.
                        </p>
                    </div>
                ) : (
                    // Рендерим отдельный блок для каждого источника (Kufar/Realt)
                    Object.entries(groupedCampaigns).sort(([keyA], [keyB]) => keyA.localeCompare(keyB)).map(([source, campaigns]) => {
                        const isExpanded = expandedSources[source] ?? true;

                        // Собираем уникальные стратегии и локации для табов
                        const uniqueStrategies = Array.from(new Set(campaigns.map(c => c.strategy)));
                        const uniqueCategories = Array.from(new Set(campaigns.map(c => c.category)));

                        const selectedStrategy = activeStrategies[source] || 'ALL';
                        const selectedCategory = activeCategories[source] || 'ALL';

                        const filteredCampaigns = campaigns.filter(c => {
                            const matchStrategy = selectedStrategy === 'ALL' || c.strategy === selectedStrategy;
                            // Было: const matchLocation = selectedLocation === 'ALL' || c.location === selectedLocation;
                            const matchCategory = selectedCategory === 'ALL' || c.category === selectedCategory;
                            return matchStrategy && matchCategory;
                        });

                        return (
                            <div key={source} className="bg-white rounded-2xl shadow-sm border border-gray-200 overflow-hidden">

                                {/* Клик по шапке сворачивает/разворачивает блок */}
                                <div
                                    onClick={() => toggleSource(source)}
                                    className="px-6 py-4 bg-slate-800 text-white flex justify-between items-center cursor-pointer hover:bg-slate-900 transition-colors"
                                >
                                    <div className="flex items-center gap-3">
                                        <span className="text-lg font-extrabold uppercase tracking-wider">{source}</span>
                                        <span className="text-xs bg-slate-700 px-2.5 py-0.5 rounded-full text-slate-300 font-semibold">
                                            Всего: {campaigns.length}
                                        </span>
                                    </div>
                                    <span className="text-sm font-bold">{isExpanded ? 'Свернуть ▲' : 'Развернуть ▼'}</span>
                                </div>

                                {/* Контент источника (виден только если развернуто) */}
                                {isExpanded && (
                                    <div className="p-6 flex flex-col gap-4">

                                        {/* --- ПАНЕЛЬ ТАБОВ-ФИЛЬТРОВ --- */}
                                        <div className="bg-gray-50 border rounded-xl p-4 flex flex-col gap-3">
                                            {/* Фильтр по Стратегиям */}
                                            <div className="flex items-center gap-2 flex-wrap">
                                                <span className="text-xs font-bold text-gray-400 uppercase w-28">Тип задачи:</span>
                                                <button
                                                    onClick={() => setActiveStrategies(prev => ({ ...prev, [source]: 'ALL' }))}
                                                    className={`px-3 py-1 rounded-lg text-xs font-medium transition-colors ${selectedStrategy === 'ALL' ? 'bg-blue-600 text-white' : 'bg-white border hover:bg-gray-100'}`}
                                                >
                                                    Все
                                                </button>
                                                {uniqueStrategies.map(strat => (
                                                    <button
                                                        key={strat}
                                                        onClick={() => setActiveStrategies(prev => ({ ...prev, [source]: strat }))}
                                                        className={`px-3 py-1 rounded-lg text-xs font-medium transition-colors ${selectedStrategy === strat ? 'bg-blue-600 text-white' : 'bg-white border hover:bg-gray-100'}`}
                                                    >
                                                        {STRATEGY_NAMES[strat] || strat}
                                                    </button>
                                                ))}
                                            </div>

                                            {/* Фильтр по Локациям */}
                                            <div className="flex items-center gap-2 flex-wrap border-t pt-3">
                                                <span className="text-xs font-bold text-gray-400 uppercase w-28">Категория:</span>
                                                <button
                                                    onClick={() => setActiveCategories(prev => ({ ...prev, [source]: 'ALL' }))}
                                                    className={`px-3 py-1 rounded-lg text-xs font-medium transition-colors ${selectedCategory === 'ALL' ? 'bg-blue-600 text-white' : 'bg-white border hover:bg-gray-100'}`}
                                                >
                                                    Все категории
                                                </button>
                                                {uniqueCategories.map(cat => (
                                                    <button
                                                        key={cat}
                                                        onClick={() => setActiveCategories(prev => ({ ...prev, [source]: cat }))}
                                                        className={`px-3 py-1 rounded-lg text-xs font-medium transition-colors ${selectedCategory === cat ? 'bg-blue-600 text-white' : 'bg-white border hover:bg-gray-100'}`}
                                                    >
                                                        {/* Используем 'categories' для перевода */}
                                                        {realEstateStore.getDictTitle(cat, 'categories')}
                                                    </button>
                                                ))}
                                            </div>
                                        </div>

                                        {/* ТАБЛИЦА */}
                                        <div className="overflow-x-auto border rounded-xl">
                                            <table className="w-full text-left text-sm whitespace-nowrap table-fixed">
                                                <thead className="bg-gray-50 border-b border-gray-200 text-gray-500 font-semibold uppercase tracking-wider text-xs">
                                                    <tr>
                                                        <th className="px-6 py-3 w-28">Статус</th>
                                                        <th className="px-6 py-3 w-44">Стратегия</th>
                                                        <th className="px-6 py-3 w-44">Локация</th>
                                                        <th className="px-6 py-3 w-36">Категория</th>
                                                        <th className="px-6 py-3 w-32">Интервал</th>
                                                        <th className="px-6 py-3 w-24">Лимит</th>
                                                        <th className="px-6 py-3">Расписание</th>
                                                        <th className="px-6 py-3 w-44 text-right">Действия</th>
                                                    </tr>
                                                </thead>
                                                <tbody className="divide-y divide-gray-100">
                                                    {filteredCampaigns.length === 0 ? (
                                                        <tr>
                                                            <td colSpan={8} className="text-center py-10 text-gray-400 italic">
                                                                Нет кампаний, соответствующих фильтрам
                                                            </td>
                                                        </tr>
                                                    ) : (
                                                        filteredCampaigns.map((camp) => (
                                                            <tr key={camp.id} className="hover:bg-gray-50 transition-colors">
                                                                {/* 1. СТАТУС */}
                                                                <td className="px-6 py-4">
                                                                    <span className={`inline-flex items-center gap-1.5 px-3 py-1 rounded-full text-xs font-bold ${camp.is_active ? 'bg-green-100 text-green-700' : 'bg-gray-100 text-gray-600'}`}>
                                                                        <span className={`w-2 h-2 rounded-full ${camp.is_active ? 'bg-green-500' : 'bg-gray-400'}`}></span>
                                                                        <span className="min-w-[55px]">{camp.is_active ? 'Активен' : 'Пауза'}</span>
                                                                    </span>
                                                                </td>

                                                                {/* 2. СТРАТЕГИЯ */}
                                                                <td className="px-6 py-4">
                                                                    <span className="font-medium text-gray-700">
                                                                        {STRATEGY_NAMES[camp.strategy] || camp.strategy}
                                                                    </span>
                                                                </td>

                                                                {/* 3. ЛОКАЦИЯ */}
                                                                <td className="px-6 py-4">
                                                                    <span className="text-gray-900 font-medium">
                                                                        {realEstateStore.getDictTitle(camp.location, 'regions')}
                                                                    </span>
                                                                </td>

                                                                {/* 4. КАТЕГОРИЯ */}
                                                                <td className="px-6 py-4">
                                                                    <span
                                                                        className="block max-w-[120px] text-gray-600 truncate"
                                                                        title={realEstateStore.getDictTitle(camp.category, 'categories')} // Подсказка при наведении
                                                                    >
                                                                        {realEstateStore.getDictTitle(camp.category, 'categories')}
                                                                    </span>
                                                                </td>

                                                                {/* 5. ИНТЕРВАЛ */}
                                                                <td className="px-6 py-4">
                                                                    <span className="bg-blue-50 text-blue-700 px-2.5 py-1 rounded text-xs font-semibold">
                                                                        {formatInterval(camp.interval_minutes)}
                                                                    </span>
                                                                </td>

                                                                {/* 6. ЛИМИТ */}
                                                                <td className="px-6 py-4">
                                                                    {camp.batch_size === 0 ? (
                                                                        <span className="text-gray-400 italic">∞</span>
                                                                    ) : (
                                                                        <span className="font-mono text-gray-700">{camp.batch_size}</span>
                                                                    )}
                                                                </td>

                                                                {/* 7. РАСПИСАНИЕ */}
                                                                <td className="px-6 py-4 text-[11px] leading-tight overflow-hidden">
                                                                    <div className="flex flex-col gap-1">
                                                                        <div className="flex items-center gap-2">
                                                                            <span className="text-gray-400 w-8">Был:</span>
                                                                            <span className="text-gray-600 truncate">
                                                                                {camp.last_run_at ? new Date(camp.last_run_at).toLocaleString('ru-RU', { day: '2-digit', month: '2-digit', hour: '2-digit', minute: '2-digit' }) : '---'}
                                                                            </span>
                                                                        </div>
                                                                        <div className="flex items-center gap-2">
                                                                            <span className="text-blue-400 w-8">Ждем:</span>
                                                                            <span className="text-blue-700 font-semibold truncate">
                                                                                {camp.next_run_at ? new Date(camp.next_run_at).toLocaleString('ru-RU', { day: '2-digit', month: '2-digit', hour: '2-digit', minute: '2-digit' }) : '---'}
                                                                            </span>
                                                                        </div>
                                                                    </div>
                                                                </td>

                                                                {/* 8. ДЕЙСТВИЯ */}
                                                                <td className="px-6 py-4 text-right">
                                                                    <div className="flex items-center justify-end gap-2">
                                                                        <button
                                                                            onClick={() => adminStore.toggleCampaignState(camp.id, !camp.is_active)}
                                                                            className={`p-2 rounded-lg transition-all border ${camp.is_active
                                                                                ? 'bg-white border-gray-200 text-gray-400 hover:text-red-500 hover:border-red-100'
                                                                                : 'bg-white border-green-100 text-green-600 hover:bg-green-100'
                                                                                }`}
                                                                            title={camp.is_active ? "Поставить на паузу" : "Активировать"}
                                                                        >
                                                                            {camp.is_active ? <Pause size={18} strokeWidth={2.5} /> : <Play size={18} strokeWidth={2.5} fill="currentColor" />}
                                                                        </button>

                                                                        <button
                                                                            onClick={() => adminStore.runCampaignNow(camp.id)}
                                                                            className="p-2 bg-white border border-gray-200 text-gray-500 hover:bg-amber-50 hover:text-amber-600 hover:border-amber-200 rounded-lg transition-all"
                                                                            title="Запустить принудительно сейчас"
                                                                        >
                                                                            <Zap size={18} fill={camp.is_active ? "none" : "currentColor"} />
                                                                        </button>

                                                                        <button
                                                                            onClick={() => setEditingCampaign(camp)}
                                                                            className="p-2 bg-white border border-gray-200 text-gray-500 hover:bg-gray-100 hover:text-gray-800 rounded-lg transition-all"
                                                                            title="Изменить настройки"
                                                                        >
                                                                            <Settings size={18} />
                                                                        </button>

                                                                        <button
                                                                            onClick={() => handleOpenMonitoring(camp)}
                                                                            className="p-2 bg-white border border-gray-200 text-gray-500 hover:bg-blue-50 hover:text-blue-600 hover:border-blue-100 rounded-lg transition-all"
                                                                            title="Посмотреть задачи и прогресс"
                                                                        >
                                                                            <Activity size={18} />
                                                                        </button>

                                                                        <button
                                                                            onClick={() => setCampaignToDelete(camp.id)}
                                                                            className="p-2 bg-white border border-gray-200 text-gray-400 hover:text-red-500 hover:border-red-200 rounded-lg transition-all"
                                                                            title="Удалить кампанию"
                                                                        >
                                                                            <Trash2 size={18} />
                                                                        </button>
                                                                    </div>
                                                                </td>
                                                            </tr>
                                                        ))
                                                    )}
                                                </tbody>
                                            </table>
                                        </div>
                                    </div>
                                )}
                            </div>
                        );
                    })
                )}
            </div>

            <CampaignTasksDrawer
                campaign={selectedCampaign}
                onClose={() => setSelectedCampaign(null)}
            />

            <CreateCampaignModal
                isOpen={isCreateModalOpen}
                onClose={() => setIsCreateModalOpen(false)}
            />

            <EditSettingsModal
                campaign={editingCampaign}
                onClose={() => setEditingCampaign(null)}
            />

            <ConfirmModal
                isOpen={!!campaignToDelete}
                title="Удалить кампанию?"
                message="Расписание будет удалено, собранные объекты недвижимости останутся в базе."
                onConfirm={() => {
                    if (campaignToDelete) adminStore.deleteCampaign(campaignToDelete);
                }}
                onCancel={() => setCampaignToDelete(null)}
            />
        </div>
    );
});