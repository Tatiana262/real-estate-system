import type { DictItem } from '../types/realEstate';


export const sortDictWithOtherLast = (dict: DictItem[] | undefined): DictItem[] => {
  if (!dict || dict.length === 0) return [];

  const sortedDict = [...dict];

  return sortedDict.sort((a, b) => {
    const aLower = a.title_ru.toLowerCase();
    const bLower = b.title_ru.toLowerCase();

    if (aLower === 'другое' || aLower === 'иное') return 1;
    if (bLower === 'другое' || bLower === 'иное') return -1;

    return aLower.localeCompare(bLower, 'ru');
  });
};