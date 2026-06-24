class FatalRabbitError(Exception):
    """Fatal error. Message goes to DLX"""

    pass


class RequeueRabbitError(Exception):
    """Graceful shutdown error. Message is returned to the original queue"""

    pass
