// Auth types
export interface AuthResult {
  tokens: TokenPair;
  user: User;
  is_new_user: boolean;
}

export interface TokenPair {
  access_token: string;
  refresh_token: string;
  expires_at: number;
}

// User types
export interface User {
  id: string;
  email: string;
  display_name: string;
  avatar_url?: string;
  locale: string;
  timezone: string;
  is_active: boolean;
  created_at: string;
  updated_at: string;
}

// Chart types
export interface BirthChart {
  id: string;
  user_id: string;
  birth_date: string;
  birth_time?: string;
  birth_time_known: boolean;
  latitude: number;
  longitude: number;
  place_name: string;
  sun_sign: number;
  moon_sign?: number;
  rising_sign?: number;
  planets: PlanetPosition[];
  houses?: HouseCusp[];
  aspects: Aspect[];
}

export interface PlanetPosition {
  planet: string;
  sign: number;
  degree: number;
  house?: number;
  retrograde: boolean;
}

export interface HouseCusp {
  number: number;
  sign: number;
  degree: number;
}

export interface Aspect {
  planet1: string;
  planet2: string;
  type: string;
  orb: number;
}

// Horoscope types
export interface DailyHoroscope {
  id: string;
  sign: number;
  date: string;
  tier: string;
  locale: string;
  content: HoroscopeContent;
}

export interface HoroscopeContent {
  summary: string;
  love?: string;
  career?: string;
  health?: string;
  key_advice?: string;
  lucky_number?: number;
  mood?: string;
}

// Friend types
export interface FriendWithUser {
  id: string;
  requester_id: string;
  addressee_id: string;
  status: 'pending' | 'accepted' | 'blocked';
  compatibility_score?: number;
  user: User;
}

export interface FriendCode {
  id: string;
  code: string;
  expires_at: string;
}

// Compatibility types
export interface CompatibilityResult {
  overall_score: number;
  physical_score: number;
  emotional_score: number;
  mental_score: number;
  spiritual_score: number;
  aspects?: Aspect[];
  narrative?: Record<string, string>;
  radar_data: Record<string, number>;
}

// Notification types
export interface Notification {
  id: string;
  type: 'transit_alert' | 'social_alert' | 'daily_message' | 'chaos_mode' | 'system';
  title: string;
  body: string;
  is_read: boolean;
  is_premium: boolean;
  created_at: string;
}

export interface NotificationPreferences {
  daily_horoscope: boolean;
  transit_alerts: boolean;
  social_alerts: boolean;
  chaos_mode: boolean;
  quiet_hours_start?: string;
  quiet_hours_end?: string;
}

// Subscription types
export interface Subscription {
  id: string;
  tier: 'free' | 'premium';
  platform: 'apple' | 'google';
  status: 'active' | 'expired' | 'cancelled' | 'grace_period';
  current_period_end?: string;
  auto_renew: boolean;
}

// API Error
export interface ApiError {
  error: string;
  details?: Record<string, string>;
}
