export const colors = {
  // Backgrounds
  background: '#F5F5F7',
  surface: '#FFFFFF',
  surfaceElevated: '#FAFAFA',

  // Borders
  border: '#E5E5E5',
  borderLight: '#F0F0F0',

  // Primary (Navy)
  primary: '#1A237E',
  primaryLight: '#3949AB',
  primaryDark: '#0D1642',

  // Secondary (Deep Purple)
  secondary: '#4A148C',
  secondaryLight: '#7C43BD',
  secondaryDark: '#12005E',

  // Accent
  accent: '#7C4DFF',
  accentLight: '#B47CFF',
  accentDark: '#3F1DCB',

  // Text
  text: {
    primary: '#1A1A2E',
    secondary: '#6B7280',
    tertiary: '#9CA3AF',
    inverse: '#FFFFFF',
    accent: '#7C4DFF',
  },

  // Status
  success: '#10B981',
  warning: '#F59E0B',
  error: '#EF4444',
  info: '#3B82F6',

  // Zodiac sign colors
  zodiac: {
    aries: '#E53E3E',
    taurus: '#38A169',
    gemini: '#ECC94B',
    cancer: '#9F7AEA',
    leo: '#ED8936',
    virgo: '#48BB78',
    libra: '#ED64A6',
    scorpio: '#E53E3E',
    sagittarius: '#805AD5',
    capricorn: '#4A5568',
    aquarius: '#4299E1',
    pisces: '#9F7AEA',
  },

  // Premium
  premium: {
    gradient: ['#4A148C', '#1A237E'] as const,
    gold: '#FFD700',
  },

  // Overlay
  overlay: 'rgba(0, 0, 0, 0.5)',
  overlayLight: 'rgba(0, 0, 0, 0.1)',
} as const;

export type Colors = typeof colors;
