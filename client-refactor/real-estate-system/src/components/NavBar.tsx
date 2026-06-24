import { observer } from 'mobx-react-lite';
import { Link, useNavigate } from 'react-router-dom';
import { useStore } from '../stores/RootStore';
import { ADMIN_ROUTE, FAVORITES_ROUTE, LOGIN_ROUTE, HOME_ROUTE } from '../utils/consts';
import { Heart, ShieldCheck, LogOut, LogIn } from 'lucide-react';

export const NavBar = observer(() => {
  const { authStore } = useStore();
  const navigate = useNavigate();

  const handleLogOut = () => {
    authStore.logout();
    navigate(HOME_ROUTE);
  };

  return (
    <nav className="sticky top-0 z-50 bg-gray-900 text-white shadow-md">
      <div className="container mx-auto px-4 h-16 flex items-center justify-between">

        {/* Логотип */}
        <Link to={HOME_ROUTE} className="text-xl font-bold tracking-wider hover:text-gray-300 transition-colors">
          Главная
        </Link>

        {/* Навигация */}
        <div className="flex items-center gap-4">
          {authStore.isAuth ? (
            <>
              {/* Показываем email пользователя для наглядности (опционально) */}
              <span className="hidden md:inline text-sm text-gray-400 mr-2">
                {authStore.user?.email}
              </span>

              {/* Кнопка Админки */}
              {authStore.user?.role === 'admin' && (
                <button
                  onClick={() => navigate(ADMIN_ROUTE)}
                  className="flex items-center gap-2 px-4 py-2 border border-gray-600 rounded-lg hover:bg-gray-800 transition-colors text-sm font-medium"
                >
                  <ShieldCheck size={18} />
                  <span>Админ панель</span>
                </button>
              )}

              {/* Избранное */}
              <button
                onClick={() => navigate(FAVORITES_ROUTE)}
                className="flex items-center gap-2 px-4 py-2 bg-red-500/10 text-red-500 hover:bg-red-500 hover:text-white border border-red-500/50 rounded-lg transition-colors text-sm font-medium"
              >
                <Heart size={18} />
                <span className="hidden sm:inline">Избранное</span>
              </button>

              {/* Выход */}
              <button
                onClick={handleLogOut}
                className="flex items-center gap-2 px-4 py-2 bg-gray-800 hover:bg-gray-700 rounded-lg transition-colors text-sm font-medium"
              >
                <LogOut size={18} className="mr-2" />
                <span>Выйти</span>
              </button>

            </>
          ) : (
            <>
              <button
                onClick={() => navigate(LOGIN_ROUTE)}
                className="flex items-center gap-2 px-6 py-2 bg-blue-600 hover:bg-blue-700 rounded-lg font-medium transition-colors"
              >

                <LogIn size={18} />
                <span>Войти</span>
              </button>
            </>
          )}
        </div>
      </div>
    </nav>
  );
});