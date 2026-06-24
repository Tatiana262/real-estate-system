// src/utils/attributeMap.ts

export const FEATURE_NAMES: Record<string, string> = {
  // === 1. ПЛОЩАДИ И ГЕОМЕТРИЯ ===
  area_total: 'Общая площадь, м²',
  area_living: 'Жилая площадь, м²',
  area_kitchen: 'Площадь кухни, м²',
  area_snb: 'Площадь по СНБ, м²',
  area_balcony: 'Площадь балкона, м²',
  area_max: 'Максимальная площадь, м²',
  area_min: 'Минимальная площадь, м²',
  area_plot: 'Площадь участка',
  outbuildings_size: 'Площадь хозпостроек, м²',
  building_width: 'Ширина дома, м',
  building_length: 'Длина дома, м',
  portion: 'Доля в праве',
  portion_text: 'Доля (описание)',
  ground_area_min: 'Мин. размер участка',
  ground_area_max: 'Макс. размер участка',

  // === 2. ЭТАЖНОСТЬ И ПЛАНИРОВКА ===
  floor: 'Этаж',
  building_floors: 'Этажность дома',
  floors_min: 'Минимальная этажность',
  floors_max: 'Максимальная этажность',
  floor_type: 'Вид этажа',
  ground_type: 'Покрытие пола',
  layout: 'Планировка',
  layout_options: 'Варианты планировок',
  floor_options: 'Варианты этажности',

  // === 3. КОМНАТЫ И СПАЛЬНЫЕ МЕСТА ===
  rooms: 'Количество комнат',
  separate_rooms: 'Раздельных комнат',
  rooms_total: 'Всего комнат в квартире',
  rooms_rented: 'Сдается комнат',
  rooms_info: 'Информация о комнатах',
  room_options: 'Варианты комнатности',
  commercial_rooms: 'Количество помещений',
  commercial_rooms_min: 'Мин. количество помещений',
  commercial_rooms_max: 'Макс. количество помещений',
  isolate_rooms: 'Изолированные комнаты',
  neighbors: 'Соседи',
  beds: 'Количество спальных мест',
  beds_double: 'Двуспальные места',
  beds_single: 'Односпальные места',
  sleeping_places: 'Спальные места (детально)',

  // === 4. ХАРАКТЕРИСТИКИ ЗДАНИЯ И ИНТЕРЬЕР ===
  year_built: 'Год постройки',
  repair_year: 'Год капитального ремонта',
  ceiling_height: 'Высота потолков, м',
  wall_material: 'Материал стен',
  roof_material: 'Материал крыши',
  roof_material_type: 'Тип крыши',
  completion_percent: 'Готовность (%)',
  with_finishing: 'Квартиры с отделкой',
  deadline: 'Срок сдачи',
  builder: 'Застройщик',
  new_build_complex_title: 'Жилой комплекс',
  repair: 'Ремонт',
  condition: 'Состояние',
  building_state: 'Состояние здания',
  has_furniture: 'Наличие мебели',
  bathroom_type: 'Санузел',
  balcony_type: 'Тип балкона',
  is_balcony: 'Наличие балкона',
  elevator: 'Лифт',
  kitchen_type: 'Обустройство кухни',
  is_new_build: 'Новостройка',

  // === 5. КОММУНИКАЦИИ ===
  electricity: 'Электроснабжение',
  electricity_power: 'Электрическая мощность, кВт',
  water: 'Водоснабжение',
  heating: 'Отопление',
  sewage: 'Канализация',
  gas: 'Газ',
  hot_water: 'Горячая вода',
  has_phone: 'Телефон',
  phones_count: 'Количество телефонов',

  // === 6. ПАРКОВКА И ГАРАЖ ===
  has_parking_place: 'Парковочное место',
  has_garage: 'Гараж',
  parking_places: 'Количество машиномест',
  parking_type: 'Тип парковки',
  parking_details: 'Особенности парковки',

  // === 7. УДОБСТВА И СПИСКИ ===
  improvements: 'Обустройство / Инфраструктура',
  infrastructure: 'Инфраструктура рядом',
  extra_info: 'Дополнительная информация',
  kitchen_equipment: 'Оборудование кухни',
  bathroom_equipment: 'Удобства в ванной',
  appliances: 'Бытовая техника',
  equipment: 'Комплектация / Оборудование',
  basic_facilities: 'Базовые удобства',
  accessibility: 'Доступность (безбарьерная среда)',
  child_facilities: 'Для детей',
  indoor_entertainment: 'Развлечения в помещении',
  nearby_infrastructure: 'Рядом (досуг)',
  yard_equipment: 'Обустройство двора',
  services: 'Дополнительные услуги',
  outbuildings_type: 'Тип хозпостроек',

  // === 8. ПОСУТОЧНАЯ АРЕНДА И ПРАВИЛА ===
  check_in_time: 'Время заезда',
  check_out_time: 'Время выезда',
  early_check_in: 'Ранний заезд',
  late_check_out: 'Поздний выезд',
  deposit: 'Залог',
  prepayment: 'Предоплата',
  prepaid_amount: 'Сумма предоплаты',
  prepaid_percents: 'Предоплата (%)',
  free_cancellation_date: 'Бесплатная отмена до',
  booking_accommodation_type: 'Тип размещения',
  booking_building_type: 'Тип жилья',
  booking_type_house: 'Вид дома',
  booking_object_description: 'Описание объекта',
  booking_object_subtype_description: 'Подвид объекта',
  booking_enabled: 'Доступно онлайн-бронирование',
  booking_parking: 'Парковка',
  flat_rent_terms: 'Правила проживания',
  min_days_for_rent: 'Минимальный срок аренды (ночей)',
  available_check_in_date: 'Ближайшая дата заезда',
  available_check_out_date: 'Ближайшая дата выезда',
  price_total_for_min_days: 'Итоговая цена за мин. срок',
  is_fully_booked: 'Календарь полностью занят',
  has_kitchen: 'Мини-кухня',
  is_online_payment: 'Доступна онлайн-оплата',
  contactless_check_in: 'Бесконтактное заселение',
  instant_approval: 'Мгновенное подтверждение',
  superhost: 'Суперхозяин',

  // Правила
  pets_allowed: 'Разрешено с питомцами',
  parties_allowed: 'Разрешены вечеринки',
  smoking_allowed: 'Разрешено курение',
  children_allowed: 'Можно с детьми',
  children_age_restrictions: 'Возраст детей',
  infants_allowed: 'Можно с младенцами',
  children_2_to_12_allowed: 'Можно с детьми 2-12 лет',
  teens_13_to_17_allowed: 'Можно с подростками 13-17 лет',
  reporting_documents_provided: 'Предоставляются отчетные документы',

  // === 9. СДЕЛКА И ЮРИДИЧЕСКИЕ ХАРАКТЕРИСТИКИ ===
  property_type: 'Тип объекта',
  rent_type: 'Тип аренды',
  lease_period: 'Срок аренды',
  terms_of_sale: 'Условия продажи',
  ownership: 'Форма собственности',
  is_auction: 'Аукцион',
  is_price_haggle: 'Возможен торг',
  installment_possible: 'Возможна рассрочка',
  exchange_possible: 'Возможен обмен',
  privatization: 'Статус земли',
  provides_legal_address: 'Предоставляется юр. адрес',
  vat_included: 'НДС',
  has_outbuildings: 'Наличие хозпостроек',
  in_garden_community: 'В садовом товариществе',
  utility_bills: 'Коммунальные платежи',
  seller_status: 'Статус продавца',
  remuneration_type: 'Тип оплаты',
  contract: 'Договор',
  tour_3d_preview: '3D-тур (превью)',
  window_view: 'Вид из окон',
  video: 'Ссылка на видео',
  bathroom_with_toilet_count: 'Ванных комнат с туалетом',
  bathroom_without_toilet_count: 'Ванных комнат без туалета',
  separate_toilet_count: 'Отдельных туалетов',
  building_location: 'Расположение (ТЦ, БЦ)',
  building_location_types: 'Расположение (типы)',
  building_class: 'Класс здания',
};



export const formatAttributeValue = (value: any): string | null => {
  if (value === null || value === undefined || value === '') return null;
  if (Array.isArray(value)) {
    if (value.length === 0) return null;
    return value.join(', ');
  }
  if (typeof value === 'boolean') {
    return value ? 'Да' : 'Нет';
  }
  return String(value);
};