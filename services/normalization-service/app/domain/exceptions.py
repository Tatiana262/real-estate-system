class DomainError(Exception):
    """Базовый класс для всех доменных ошибок."""

    pass


class InvalidSourceError(DomainError):
    pass

