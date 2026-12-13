# Берем официальный образ pgvector с PostgreSQL 17
FROM pgvector/pgvector:pg17

# Устанавливаем PostGIS из официальных репозиториев
RUN apt-get update && \
    apt-get install -y --no-install-recommends \
        postgresql-17-postgis-3 \
        postgis \
    && \
    apt-get clean && \
    rm -rf /var/lib/apt/lists/*