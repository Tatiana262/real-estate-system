import os

import yaml
from pydantic import BaseModel
from pydantic_settings import BaseSettings


class AppConfig(BaseModel):
    name: str = "normalization-service"
    worker_type: str = "recompute"


class LoggerConfig(BaseModel):
    level: str = "INFO"
    is_json: bool = False
    use_color: bool = True


class RabbitMQConfig(BaseModel):
    dsn: str


class MLConfig(BaseModel):
    e5_model_path: str


class Config(BaseSettings):
    app: AppConfig
    logger: LoggerConfig
    rabbitmq: RabbitMQConfig
    ml: MLConfig


def load_config(config_path: str = "config.yaml") -> Config:
    if not os.path.exists(config_path):
        raise FileNotFoundError(f"Configuration file not found: {config_path}")

    with open(config_path, "r", encoding="utf-8") as f:
        config_dict = yaml.safe_load(f)
        if config_dict is None:
            config_dict = {}

    env_worker_type = os.getenv("APP_WORKER_TYPE")
    if env_worker_type:
        config_dict.setdefault("app", {})["worker_type"] = env_worker_type

    env_rabbitmq_dsn = os.getenv("RABBITMQ_DSN")
    if env_rabbitmq_dsn:
        config_dict.setdefault("rabbitmq", {})["dsn"] = env_rabbitmq_dsn

    env_logger_is_json = os.getenv("LOGGER_IS_JSON", "").lower()
    if env_logger_is_json in ("true", "1"):
        config_dict.setdefault("logger", {})["is_json"] = True
        config_dict.setdefault("logger", {})["use_color"] = False

    return Config(**config_dict)
