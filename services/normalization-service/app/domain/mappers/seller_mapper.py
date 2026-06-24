from typing import Any


class SellerMapper:
    @classmethod
    def build_seller_profile(cls, payload: dict[str, Any]) -> dict[str, Any]:
        seller_type = cls._determine_type(payload)

        # 1. Извлекаем юридическую информацию в готовый для UI формат
        legal_info = []

        company_info = payload.get("company_info")
        estate_dev = payload.get("estate_dev")

        # УНП
        unp = payload.get("agency_unp") or payload.get("unp") or payload.get("vat_number")
        if not unp and isinstance(company_info, dict):
            unp = company_info.get("unp")
        if not unp and isinstance(estate_dev, dict):
            unp = estate_dev.get("unp")
        if unp:
            legal_info.append({"label": "УНП", "value": str(unp)})

        # Лицензия
        license_num = payload.get("agency_license") or payload.get("license")
        if not license_num and isinstance(estate_dev, dict):
            license_num = estate_dev.get("license")
        if license_num:
            val = str(license_num)
            if license_date := payload.get("agency_license_data"):
                val += f" от {license_date}"
            legal_info.append({"label": "Лицензия", "value": val})
        else:
            if license_num := payload.get("company_number"):
                legal_info.append({"label": "Лицензия", "value": str(license_num)})

        # Кем выдана
        if licensor := payload.get("agency_licensor_description"):
            legal_info.append({"label": "Кем выдана", "value": str(licensor)})

        # Договор
        contract_obj = payload.get("agency_contract") or payload.get("company_contract") or {}
        contract_num = payload.get("re_contract")
        if isinstance(contract_obj, dict) and contract_obj.get("contract"):
            contract_num = contract_obj["contract"]
            if dt := contract_obj.get("dtOpened"):
                contract_num += f" от {dt}"
        if contract_num:
            legal_info.append({"label": "Договор", "value": str(contract_num)})

        egr_raw = payload.get("egr_number")
        if egr_raw:
            egr_num = str(egr_raw)

            if dt := payload.get("egr_date"):
                egr_num += f" от {dt}"

            # Добавляем в список
            legal_info.append({"label": "Регистрация ЕГР", "value": egr_num})

        egr_auth = payload.get("egr_authority")
        if egr_auth:
            legal_info.append({"label": "Регистрирующий орган", "value": egr_auth})

        comm_num_raw = payload.get("commercial_register_number")
        if comm_num_raw:
            comm_num = str(comm_num_raw)

            if dt := payload.get("commercial_register_date"):
                comm_num += f" от {dt}"

            legal_info.append({"label": "Торговый реестр", "value": comm_num})

        # Юр. адрес
        if address := payload.get("company_address"):
            legal_info.append({"label": "Юр. адрес", "value": str(address)})

        contacts = []
        email = payload.get("email") or payload.get("contact_email") or payload.get("agent_email")
        if not email and isinstance(estate_dev, dict):
            email = estate_dev.get("email")
        if email:
            contacts.append({"label": "Email", "value": str(email)})

        if isinstance(estate_dev, dict):
            if website := estate_dev.get("webSite"):
                legal_info.append({"label": "Сайт", "value": str(website)})
            if hours := estate_dev.get("workingHours"):
                legal_info.append({"label": "Рабочее время", "value": str(hours)})

        # 2. Формируем финальный профиль
        return {
            "type": seller_type,
            "name": cls._determine_name(payload, seller_type),
            "phones": cls._extract_phones(payload),
            "contacts": contacts,
            "legal_info": legal_info,
        }

    @classmethod
    def _determine_type(cls, payload: dict[str, Any]) -> str:
        seller_text = str(payload.get("seller", "")).strip().lower()
        if seller_text == "агентство":
            return "agency"
        if seller_text == "хозяин":
            return "owner"

        is_agency_flag = payload.get("is_agency")
        if is_agency_flag is True:
            return "agency"

        has_company_info = bool(
            payload.get("companyInfo")
            or payload.get("company_info")
            or payload.get("agency_unp")
            or payload.get("vat_number")
        )

        if has_company_info:
            return "agency"

        if is_agency_flag is False:
            return "owner"

        return "unknown"

    @classmethod
    def _determine_name(cls, payload: dict[str, Any], seller_type: str) -> str | None:

        if seller_type == "agency":
            company_name = (
                payload.get("agency_title")
                or (payload.get("company_info") or {}).get("officialTitle")
                or (payload.get("company_info") or {}).get("title")
                or payload.get("trademark")
                or payload.get("seller_name")
            )
            if company_name and str(company_name).strip():
                return str(company_name).strip()

        first_name = payload.get("agent_first_name") or payload.get("name")
        last_name = payload.get("agent_last_name") or payload.get("surname")
        patronymic = payload.get("patronymic")

        full_name_parts = [p for p in [last_name, first_name, patronymic] if p and str(p).strip()]
        if full_name_parts:
            return " ".join(str(p).strip() for p in full_name_parts)

        person_name = payload.get("contact_name") or payload.get("contact_person") or payload.get("seller_name")
        if person_name and str(person_name).strip():
            return str(person_name).strip()

        estate_dev = payload.get("estate_dev")
        if isinstance(estate_dev, dict):
            dev_name = estate_dev.get("title") or estate_dev.get("officialTitle")
            if dev_name and str(dev_name).strip():
                return str(dev_name).strip()

        email = payload.get("contact_email") or payload.get("agent_email")
        if email and "@" in str(email):
            return str(email).split("@")[0].strip()

        return None

    @classmethod
    def _extract_phones(cls, payload: dict[str, Any]) -> list[str]:
        phones = payload.get("contact_phones")
        raw_list = []

        if isinstance(phones, list):
            raw_list = phones
        elif isinstance(phones, str):
            raw_list = phones.split(",")

        result = []
        for p in raw_list:
            clean_p = str(p).strip()
            if clean_p:
                # Если номер не начинается с плюса, добавляем его
                if not clean_p.startswith("+"):
                    clean_p = f"+{clean_p}"
                result.append(clean_p)

        return result
