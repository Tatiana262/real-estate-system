import { useEffect, useState } from 'react';
import { observer } from 'mobx-react-lite';
import { useStore } from './stores/RootStore';
import { BrowserRouter } from 'react-router-dom';
import AppRouter from './components/AppRouter';
import { NavBar } from './components/NavBar';
import { Toaster } from 'react-hot-toast';

const App = observer(() => {
  const { authStore, taskStore } = useStore();
  const [isAppReady, setIsAppReady] = useState(false);

  useEffect(() => {
    authStore.checkAuth().finally(() => {
      setIsAppReady(true);
    });
  }, [authStore]);

  useEffect(() => {
    if (authStore.isAuth && authStore.accessToken) {
      taskStore.connectSSE(); 
    } else {
      taskStore.disconnectSSE();
    }
  }, [authStore.isAuth, authStore.accessToken, taskStore]); 

  if (!isAppReady) {
    return (
      <div className="min-h-screen flex justify-center items-center bg-gray-50">
        <div className="w-12 h-12 border-4 border-gray-200 border-t-blue-600 rounded-full animate-spin"></div>
      </div>
    );
  }


  return (
    <BrowserRouter>
       <Toaster 
        position="top-right" // Размещаем уведомления в правом верхнем углу
        toastOptions={{
          // Можем настроить дефолтные стили (под Tailwind)
          duration: 4000, // Показываем 4 секунды
          style: {
            background: '#363636',
            color: '#fff',
            borderRadius: '12px',
            fontSize: '14px',
          },
        }}
      />
      <NavBar />
      <AppRouter />
    </BrowserRouter>
  );
});

export default App;