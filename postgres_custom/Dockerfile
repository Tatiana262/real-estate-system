FROM postgis/postgis:17-3.5

RUN set -ex && \
    \
    # 1. Устанавливаем временные зависимости для сборки
    apt-get update && \
    apt-get install -y --no-install-recommends \
        build-essential \
        ca-certificates \
        git \
        postgresql-server-dev-17 \
    && \
    \
    # 2. Клонируем, собираем и устанавливаем pgvector
    cd /tmp && \
    git clone --branch v0.8.0 https://github.com/pgvector/pgvector.git && \
    cd pgvector && \
    make && \
    make install && \
    \
    # 3. Подчищаем за собой ВСЁ в этом же слое
    cd / && \
    rm -rf /tmp/pgvector && \
    apt-get purge -y --auto-remove \
        build-essential \
        git \
        postgresql-server-dev-17 \
    && \
    apt-get clean && \
    rm -rf /var/lib/apt/lists/*