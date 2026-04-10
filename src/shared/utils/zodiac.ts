export const ZODIAC_SIGNS = [
  {index: 0, key: 'aries', symbol: '♈', element: 'fire'},
  {index: 1, key: 'taurus', symbol: '♉', element: 'earth'},
  {index: 2, key: 'gemini', symbol: '♊', element: 'air'},
  {index: 3, key: 'cancer', symbol: '♋', element: 'water'},
  {index: 4, key: 'leo', symbol: '♌', element: 'fire'},
  {index: 5, key: 'virgo', symbol: '♍', element: 'earth'},
  {index: 6, key: 'libra', symbol: '♎', element: 'air'},
  {index: 7, key: 'scorpio', symbol: '♏', element: 'water'},
  {index: 8, key: 'sagittarius', symbol: '♐', element: 'fire'},
  {index: 9, key: 'capricorn', symbol: '♑', element: 'earth'},
  {index: 10, key: 'aquarius', symbol: '♒', element: 'air'},
  {index: 11, key: 'pisces', symbol: '♓', element: 'water'},
] as const;

export const SIGN_NAMES: Record<string, Record<number, string>> = {
  en: {
    0: 'Aries', 1: 'Taurus', 2: 'Gemini', 3: 'Cancer',
    4: 'Leo', 5: 'Virgo', 6: 'Libra', 7: 'Scorpio',
    8: 'Sagittarius', 9: 'Capricorn', 10: 'Aquarius', 11: 'Pisces',
  },
  tr: {
    0: 'Koç', 1: 'Boğa', 2: 'İkizler', 3: 'Yengeç',
    4: 'Aslan', 5: 'Başak', 6: 'Terazi', 7: 'Akrep',
    8: 'Yay', 9: 'Oğlak', 10: 'Kova', 11: 'Balık',
  },
};

export const PLANETS = [
  {key: 'sun', symbol: '☉'},
  {key: 'moon', symbol: '☽'},
  {key: 'mercury', symbol: '☿'},
  {key: 'venus', symbol: '♀'},
  {key: 'mars', symbol: '♂'},
  {key: 'jupiter', symbol: '♃'},
  {key: 'saturn', symbol: '♄'},
  {key: 'uranus', symbol: '♅'},
  {key: 'neptune', symbol: '♆'},
  {key: 'pluto', symbol: '♇'},
] as const;

export const ASPECT_TYPES = {
  conjunction: {symbol: '☌', angle: 0, orb: 8},
  opposition: {symbol: '☍', angle: 180, orb: 8},
  trine: {symbol: '△', angle: 120, orb: 8},
  square: {symbol: '□', angle: 90, orb: 7},
  sextile: {symbol: '⚹', angle: 60, orb: 6},
} as const;

export const getSignName = (index: number, locale: string = 'en'): string => {
  return SIGN_NAMES[locale]?.[index] ?? SIGN_NAMES.en[index] ?? 'Unknown';
};

export const getSignByIndex = (index: number) => {
  return ZODIAC_SIGNS[index] ?? ZODIAC_SIGNS[0];
};
