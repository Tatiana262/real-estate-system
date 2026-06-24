from typing import Any


class MetroMapper:
    @classmethod
    def extract_metro_stations(cls, payload: dict[str, Any]) -> list[dict[str, str]]:
        stations_out = []

        # СЦЕНАРИЙ 1: Realt (отдает подробный список nearestMetroStations)
        nearest_stations = payload.get("nearestMetroStations") or payload.get("nearest_metro_stations")
        if isinstance(nearest_stations, list):
            for station in nearest_stations:
                if not isinstance(station, dict):
                    continue

                name = station.get("station_name")
                if not name:
                    continue

                line_name = station.get("line_name") or ""
                time_val = station.get("metro_time")
                time_type = station.get("metro_time_type")

                # Формируем красивую строку расстояния (например: "5 мин. пешком")
                distance_text = ""
                if time_val and time_type:
                    distance_text = f"{time_val} мин. {str(time_type).lower()}"

                stations_out.append(
                    {
                        "name": str(name),
                        "line": str(line_name),
                        "color_theme": cls._get_line_color(str(line_name)),
                        "distance_text": distance_text,
                    }
                )
            return stations_out


        kufar_metro = payload.get("metro")
        if isinstance(kufar_metro, list):
            distance_text = ""
            afoot = payload.get("re_metro_afoot")
            transport = payload.get("re_metro_transport")

            if isinstance(afoot, str) and afoot:
                distance_text = f"{afoot.strip()} пешком"
            elif isinstance(transport, str) and transport:
                distance_text = f"до метро {transport.strip()} на транспорте"

            for name in kufar_metro:
                stations_out.append(
                    {
                        "name": name,
                        "distance_text": distance_text,
                    }
                )

        return stations_out

    @classmethod
    def _get_line_color(cls, line_name: str) -> str:
        """Определяет семантический цвет ветки для фронтенда (Tailwind)."""
        line = line_name.lower()
        if "московск" in line or "1" in line:
            return "blue"
        if "автозавод" in line or "2" in line:
            return "red"
        if "зеленолуж" in line or "3" in line:
            return "green"
        return "gray"
