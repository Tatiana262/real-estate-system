# Файл: ts_client/Dockerfile

FROM node:20-alpine
WORKDIR /app

# Копируем зависимости
COPY package*.json ./
RUN npm install

# Копируем код
COPY . .

# Открываем порт Vite
EXPOSE 5173

# Запускаем встроенный сервер разработки Vite
CMD ["npm", "run", "dev"]