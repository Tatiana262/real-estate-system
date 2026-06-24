import re
from typing import Any


class RoomMapper:
    """Маппер для нормализации специфичных полей комнат."""

    @classmethod
    def parse_flat_share(cls, raw_value: Any) -> float | None:
        """
        Превращает доли вида '1/2', '41/100', '50%' или 0.25 в чистый float.
        """
        if raw_value is None:
            return None

        val_str = str(raw_value).strip().lower().replace(",", ".")
        if not val_str or val_str == "nan":
            return None

        # 1. Если это уже просто число (например, 0.5 или 0.25)
        try:
            val_float = float(val_str)
            if 0.0 < val_float <= 1.0:
                return val_float
        except ValueError:
            pass

        # 2. Если это проценты (например, "50%")
        if "%" in val_str:
            try:
                pct = float(val_str.replace("%", "").strip())
                return pct / 100.0
            except ValueError:
                pass

        # 3. Если это дробь (например, "1/2" или "41/100")
        match = re.match(r"^(\d+)\s*/\s*(\d+)$", val_str)
        if match:
            try:
                numerator = float(match.group(1))
                denominator = float(match.group(2))
                if denominator > 0:
                    return round(numerator / denominator, 4)
            except ValueError:
                pass

        return None
