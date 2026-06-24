// src/components/ui/ProgressBar.tsx
import { observer } from 'mobx-react-lite';
import { useStore } from '../../stores/RootStore';

export const ProgressBar = observer(({ taskId }: { taskId: string }) => {
  const { taskStore } = useStore();
  const task = taskStore.tasks.get(taskId);

  if (!task) {
    return (
      <div className="w-full mt-2">
        <div className="flex justify-between text-xs font-bold text-blue-400 mb-1 animate-pulse">
          <span>Подготовка...</span>
          <span>0%</span>
        </div>
        <div className="w-full bg-gray-200 rounded-full h-2.5 overflow-hidden relative">
          <div className="bg-blue-200 h-full w-0 rounded-full transition-all duration-500"></div>
          <div className="absolute inset-0 bg-gradient-to-r from-transparent via-white/50 to-transparent -translate-x-full animate-[shimmer_1.5s_infinite]"></div>
        </div>
      </div>
    );
  }


  if (task.status === 'PENDING') {
    return (
      <div className="w-full mt-2">
        <div className="flex justify-between text-xs font-bold text-gray-500 mb-1 animate-pulse">
          <span>В очереди на выполнение...</span>
          <span>Ожидание</span>
        </div>
        <div className="w-full bg-gray-200 rounded-full h-2.5 overflow-hidden relative">
          {/* Полосатая анимированная заливка, означающая ожидание */}
          <div className="absolute inset-0 bg-[repeating-linear-gradient(45deg,transparent,transparent_10px,#cbd5e1_10px,#cbd5e1_20px)] bg-[length:40px_40px] animate-[shimmer_2s_linear_infinite]"></div>
        </div>
      </div>
    );
  }

  const percent = taskStore.getTaskProgressPercent(taskId);
  const color = task.status === 'FAILED' ? 'bg-red-500' : 'bg-blue-600';

  return (
    <div className="w-full mt-2">
      <div className="flex justify-between text-xs font-bold text-gray-500 mb-1">
      <span>
          {task.status === 'RUNNING' ? 'Актуализация...' : 
           task.status === 'COMPLETED' ? 'Завершено' : task.status}
        </span>
        <span>{percent}%</span>
      </div>
      <div className="w-full bg-gray-200 rounded-full h-2.5 overflow-hidden">
        <div 
          className={`${color} h-2.5 rounded-full transition-all duration-700 ease-out`} 
          style={{ width: `${percent}%` }}
        ></div>
      </div>
      {/* Детальная статистика */}
      <div className="flex gap-3 text-[10px] text-gray-400 mt-1 font-medium">
        <span>Новых: {task.progress.new}</span>
        <span>Обновлено: {task.progress.updated}</span>
        <span>Проверено: {task.progress.pinged}</span>
        <span>Всего: {task.progress.expected}</span>
        {task.progress.errors > 0 && <span className="text-red-400 font-bold">Ошибок: {task.progress.errors}</span>}
      </div>
    </div>
  );
});