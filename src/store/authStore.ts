import {create} from 'zustand';

interface User {
  id: string;
  email: string;
  display_name: string;
  avatar_url?: string;
  locale: string;
  timezone: string;
}

interface TokenPair {
  access_token: string;
  refresh_token: string;
  expires_at: number;
}

interface AuthState {
  user: User | null;
  tokens: TokenPair | null;
  isAuthenticated: boolean;
  isNewUser: boolean;
  hasCompletedOnboarding: boolean;

  setAuth: (user: User, tokens: TokenPair, isNewUser: boolean) => void;
  setTokens: (tokens: TokenPair) => void;
  setOnboardingComplete: () => void;
  updateUser: (updates: Partial<User>) => void;
  logout: () => void;
}

export const useAuthStore = create<AuthState>((set) => ({
  user: null,
  tokens: null,
  isAuthenticated: false,
  isNewUser: false,
  hasCompletedOnboarding: false,

  setAuth: (user, tokens, isNewUser) =>
    set({
      user,
      tokens,
      isAuthenticated: true,
      isNewUser,
      hasCompletedOnboarding: !isNewUser,
    }),

  setTokens: (tokens) => set({tokens}),

  setOnboardingComplete: () =>
    set({hasCompletedOnboarding: true, isNewUser: false}),

  updateUser: (updates) =>
    set((state) => ({
      user: state.user ? {...state.user, ...updates} : null,
    })),

  logout: () =>
    set({
      user: null,
      tokens: null,
      isAuthenticated: false,
      isNewUser: false,
      hasCompletedOnboarding: false,
    }),
}));
