import { useEffect, useState } from 'react';
import { observer } from 'mobx-react-lite';
import { useStore } from '../../stores/RootStore';
import {
  LineChart,
  Line,
  XAxis,
  YAxis,
  CartesianGrid,
  Tooltip,
  ResponsiveContainer
} from 'recharts';

interface Props {
  isOpen: boolean;
  onClose: () => void;
  masterId: string;
}

export const PriceHistoryModal = observer(({ isOpen, onClose, masterId }: Props) => {
  const { realEstateStore } = useStore();
  const { currentHistory, isHistoryLoading } = realEstateStore;
  const [currency, setCurrency] = useState<'USD' | 'BYN'>('USD');

  // При открытии модалки загружаем историю
  useEffect(() => {
    if (isOpen && masterId) {
      realEstateStore.fetchHistory(masterId);
    }
  }, [isOpen, masterId, realEstateStore]);

  if (!isOpen) return null;

  // Форматируем данные для Recharts
  const chartData = (currentHistory?.history || []).map((item) => {
    const dateObj = new Date(item.day);
    return {
      ...item,
      // Делаем красивую короткую дату для оси X (например, "13 мая")
      formattedDate: dateObj.toLocaleDateString('ru-RU', { day: 'numeric', month: 'short' }),
      // Полная дата для тултипа
      fullDate: dateObj.toLocaleDateString('ru-RU', { day: '2-digit', month: '2-digit', year: 'numeric' })
    };
  });

  // Кастомный Tooltip (всплывашка при наведении)
  const CustomTooltip = ({ active, payload }: any) => {
    if (active && payload && payload.length) {
      const data = payload[0].payload;
      return (
        <div className="bg-white p-3 border border-gray-200 rounded-lg shadow-lg">
          <p className="font-bold text-gray-800 mb-2">{data.fullDate}</p>
          <p className="text-blue-600 font-medium">
            ${data.price_usd.toLocaleString()}
          </p>
          <p className="text-green-600 font-medium mt-1">
            {data.price_byn.toLocaleString()} BYN
          </p>
        </div>
      );
    }
    return null;
  };

  return (
    <div className="fixed inset-0 bg-black/60 z-50 flex justify-center items-center p-4" onClick={onClose}>
      <div 
        className="bg-white w-full max-w-3xl rounded-2xl shadow-2xl overflow-hidden flex flex-col"
        onClick={(e) => e.stopPropagation()} // Защита от закрытия при клике внутри окна
      >
        
        {/* Шапка модалки */}
        <div className="p-5 border-b flex justify-between items-center bg-gray-50">
          <div>
            <h2 className="text-xl font-bold text-gray-900">История изменения цены</h2>
            {chartData.length > 0 && (
              <p className="text-sm text-gray-500 mt-1">
                С {chartData[0].fullDate} по {chartData[chartData.length - 1].fullDate}
              </p>
            )}
          </div>
          <button onClick={onClose} className="text-3xl text-gray-400 hover:text-gray-800">&times;</button>
        </div>

        {/* Контент */}
        <div className="p-6">
          {isHistoryLoading ? (
            <div className="h-[300px] flex justify-center items-center">
              <div className="animate-spin rounded-full h-10 w-10 border-b-2 border-blue-600"></div>
            </div>
          ) : chartData.length < 2 ? (
            // Если точка только одна (цена не менялась), строить график нет смысла
            <div className="h-[200px] flex flex-col justify-center items-center text-gray-500">
              <svg className="w-12 h-12 mb-3 text-gray-300" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path strokeLinecap="round" strokeLinejoin="round" strokeWidth="2" d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z"/></svg>
              <p>Цена на этот объект еще не менялась.</p>
            </div>
          ) : (
            <>
              {/* Переключатель валют графика */}
              <div className="flex justify-end mb-4">
                <div className="inline-flex bg-gray-100 rounded-lg p-1">
                  <button 
                    onClick={() => setCurrency('USD')}
                    className={`px-4 py-1.5 rounded-md text-sm font-bold transition-all ${currency === 'USD' ? 'bg-white text-blue-600 shadow-sm' : 'text-gray-500 hover:text-gray-700'}`}
                  >
                    В долларах ($)
                  </button>
                  <button 
                    onClick={() => setCurrency('BYN')}
                    className={`px-4 py-1.5 rounded-md text-sm font-bold transition-all ${currency === 'BYN' ? 'bg-white text-green-600 shadow-sm' : 'text-gray-500 hover:text-gray-700'}`}
                  >
                    В рублях (BYN)
                  </button>
                </div>
              </div>

              {/* ГРАФИК */}
              <div className="h-[300px] w-full">
                <ResponsiveContainer width="100%" height="100%">
                  <LineChart data={chartData} margin={{ top: 5, right: 20, bottom: 5, left: 0 }}>
                    <CartesianGrid strokeDasharray="3 3" vertical={false} stroke="#e5e7eb" />
                    <XAxis 
                      dataKey="formattedDate" 
                      tick={{ fill: '#6b7280', fontSize: 12 }} 
                      tickMargin={10}
                      axisLine={false}
                      tickLine={false}
                    />
                    <YAxis 
                      domain={['auto', 'auto']} // Авто-масштаб по минимальной и максимальной цене
                      tickFormatter={(val) => val.toLocaleString()} // Добавляем пробелы тысячам
                      tick={{ fill: '#6b7280', fontSize: 12 }}
                      axisLine={false}
                      tickLine={false}
                      width={80}
                    />
                    <Tooltip content={<CustomTooltip />} />
                    
                    {currency === 'USD' ? (
                      <Line 
                        type="monotone" 
                        dataKey="price_usd" 
                        stroke="#2563eb" // Синий Tailwind
                        strokeWidth={3}
                        dot={{ r: 4, fill: '#2563eb', strokeWidth: 2, stroke: '#fff' }}
                        activeDot={{ r: 6 }}
                      />
                    ) : (
                      <Line 
                        type="monotone" 
                        dataKey="price_byn" 
                        stroke="#16a34a" // Зеленый Tailwind
                        strokeWidth={3}
                        dot={{ r: 4, fill: '#16a34a', strokeWidth: 2, stroke: '#fff' }}
                        activeDot={{ r: 6 }}
                      />
                    )}
                  </LineChart>
                </ResponsiveContainer>
              </div>
            </>
          )}
        </div>
        
        {/* Футер */}
        <div className="p-4 border-t bg-gray-50 flex justify-end">
          <button onClick={onClose} className="px-6 py-2 bg-gray-200 text-gray-800 rounded-lg hover:bg-gray-300 font-medium">Закрыть</button>
        </div>
      </div>
    </div>
  );
});