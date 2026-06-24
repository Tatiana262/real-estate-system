from typing import Any

from pydantic import BaseModel

from app.domain.dto.general import GeneralPropertyDTO

# импорт других DTO...


# class NormalizedAdMessage(BaseModel):
#     """
#     Структура сообщения, которое полетит в RabbitMQ
#     для сервиса сохранения в БД (Database Writer).
#     """

#     # Идентификатор задачи (чтобы можно было отследить по логам)
#     global_task_id: str

#     # 1. Основные данные (Всегда присутствуют)
#     general: GeneralPropertyDTO

#     # 2. Физика объекта (Может быть разной в зависимости от категории)
#     # Используем dict, чтобы Pydantic не ругался на разные типы,
#     # либо используем Union[PropertyApartmentDTO, PropertyHouseDTO, ...]
#     property_specific: dict[str, Any] | None = None

#     # 3. Условия сделки (Может быть разной в зависимости от типа сделки)
#     deal_specific: dict[str, Any] | None = None
