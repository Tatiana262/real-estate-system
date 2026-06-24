import { useState } from 'react';
import { observer } from 'mobx-react-lite';
import { useLocation, Link } from 'react-router-dom';
import { useStore } from '../../stores/RootStore';
import { LOGIN_ROUTE, REGISTRATION_ROUTE } from '../../utils/consts';
import { AxiosError } from 'axios';

// Функция для перевода ошибок с бэкенда (Go) на русский
const getRussianErrorMessage = (error: AxiosError<{ message?: string, error?: string }>) => {
  const status = error.response?.status;
  // const msg = error.response?.data?.message || error.response?.data?.error || '';

  // Сначала проверяем по тексту сообщения с Go
  // if (msg.includes('Email is already registered')) return 'Этот Email уже зарегистрирован';
  // if (msg.includes('Invalid email or password')) return 'Неверный email или пароль';
  // if (msg.includes('Invalid or expired token')) return 'Сессия истекла, пожалуйста, войдите заново';

  // Если текст другой, проверяем по HTTP-статусам
  switch (status) {
    case 409: return 'Этот Email уже зарегистрирован';
    case 401: return 'Неверный email или пароль';
    case 400: return 'Пожалуйста, проверьте правильность введенных данных';
    case 500: return 'Внутренняя ошибка сервера. Попробуйте позже.';
    default: return 'Произошла неизвестная ошибка. Проверьте подключение к интернету.';
  }
};

const isValidEmail = (email: string) => {
  // Регулярка требует наличие символа "@" и точки с доменом от 2 до 6 букв в конце (например, .com, .by)
  const re = /^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,6}$/;
  return re.test(email);
};

export const AuthPage = observer(() => {
  const { authStore } = useStore();
  const location = useLocation();

  const isLogin = location.pathname === LOGIN_ROUTE;

  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [errorMsg, setErrorMsg] = useState('');

  const [isEmailTouched, setIsEmailTouched] = useState(false);
  const isEmailError = isEmailTouched && !isValidEmail(email);

  // useEffect(() => {
  //   if (authStore.isAuth) {
  //     navigate(HOME_ROUTE, { replace: true });
  //   }
  // }, [authStore.isAuth, navigate]); // Зависим от isAuth


  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setErrorMsg('');
    setIsEmailTouched(true);

    if (!isValidEmail(email)) {
      return;
    }

    try {
      if (isLogin) {
        await authStore.login({ email, password });
      } else {
        await authStore.register({ email, password, is_admin: false });
      }
    } catch (e) {
      // Передаем ошибку в наш маппер
      const err = e as AxiosError<{ message?: string, error?: string }>;
      setErrorMsg(getRussianErrorMessage(err));
    }
  };

  return (

    <>

      <div className="container mx-auto px-4 py-4">
        <Link to="/search" className="text-blue-600 hover:underline flex items-center gap-1">
          &larr; Вернуться к поиску
        </Link>
      </div>

      <div className="min-h-[calc(100vh-64px)] bg-gray-50 flex items-center justify-center px-4">

        <div className="bg-white p-8 rounded-2xl shadow-xl w-full max-w-md border border-gray-100">

          <h2 className="text-3xl font-bold text-gray-900 text-center mb-8">
            {isLogin ? 'Войти в аккаунт' : 'Создать аккаунт'}
          </h2>

          {errorMsg && (
            <div className="bg-red-50 text-red-600 p-3 rounded-lg mb-6 text-sm text-center font-medium border border-red-100">
              {errorMsg}
            </div>
          )}

          <form onSubmit={handleSubmit} noValidate className="flex flex-col gap-5">
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-1">Email</label>
              <input
                type="email"
                required
                // Паттерн для строгой проверки email прямо в браузере
                pattern="[a-z0-9._%+-]+@[a-z0-9.-]+\.[a-z]{2,4}$"
                title="Пожалуйста, введите корректный email (например, name@mail.com)"
                placeholder="Введите email"
                value={email}
                onBlur={() => setIsEmailTouched(true)}
                onChange={(e) => {
                  setEmail(e.target.value.toLowerCase())
                  if (isEmailError) setIsEmailTouched(false);
                }} // Сразу в нижний регистр
                className={`w-full p-3 border rounded-xl outline-none transition-all ${isEmailError
                    ? 'border-red-500 bg-red-50 focus:border-red-600'
                    : 'border-gray-300 focus:border-blue-500 focus:ring-2 focus:ring-blue-100'
                  }`}
              />
              {isEmailError && (
                <span className="text-xs text-red-500 mt-1 block">
                  Введите корректный email
                </span>
              )}
            </div>

            <div>
              <label className="block text-sm font-medium text-gray-700 mb-1">Пароль</label>
              <input
                type="password"
                required
                minLength={3} // Минимальная длина пароля
                placeholder="Введите пароль"
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                className="w-full p-3 border border-gray-300 rounded-xl outline-none focus:border-blue-500 focus:ring-2 focus:ring-blue-100 transition-all"
              />
            </div>

            <button
              type="submit"
              disabled={authStore.isLoading || isEmailError}
              className="mt-2 w-full py-3 bg-blue-600 text-white rounded-xl font-bold hover:bg-blue-700 transition-colors disabled:bg-blue-300 flex justify-center items-center"
            >
              {authStore.isLoading ? (
                <div className="w-5 h-5 border-2 border-white border-t-transparent rounded-full animate-spin"></div>
              ) : (
                isLogin ? 'Войти' : 'Зарегистрироваться'
              )}
            </button>
          </form>

          <div className="mt-8 text-center text-sm text-gray-600">
            {isLogin ? (
              <>
                Нет аккаунта?{' '}
                <Link to={REGISTRATION_ROUTE} className="text-blue-600 hover:underline font-medium">
                  Создать
                </Link>
              </>
            ) : (
              <>
                Уже есть аккаунт?{' '}
                <Link to={LOGIN_ROUTE} className="text-blue-600 hover:underline font-medium">
                  Войти
                </Link>
              </>
            )}
          </div>

        </div>
      </div>
    </>
  );
});