import {MMKV} from 'react-native-mmkv';

// @ts-expect-error - MMKV constructor resolves after native build
const storage = new MMKV({
  id: 'stellara-storage',
  encryptionKey: 'stellara-enc-key', // TODO: Use a secure key in production
});

export const StorageKeys = {
  AUTH_TOKENS: 'auth_tokens',
  USER: 'user',
  LOCALE: 'locale',
  ONBOARDING_COMPLETE: 'onboarding_complete',
  PUSH_TOKEN: 'push_token',
} as const;

export const appStorage = {
  getString: (key: string): string | undefined => {
    return storage.getString(key);
  },

  setString: (key: string, value: string): void => {
    storage.set(key, value);
  },

  getObject: <T>(key: string): T | undefined => {
    const value = storage.getString(key);
    if (!value) return undefined;
    try {
      return JSON.parse(value) as T;
    } catch {
      return undefined;
    }
  },

  setObject: (key: string, value: unknown): void => {
    storage.set(key, JSON.stringify(value));
  },

  getBoolean: (key: string): boolean => {
    return storage.getBoolean(key) ?? false;
  },

  setBoolean: (key: string, value: boolean): void => {
    storage.set(key, value);
  },

  delete: (key: string): void => {
    storage.delete(key);
  },

  clearAll: (): void => {
    storage.clearAll();
  },
};

export default appStorage;
