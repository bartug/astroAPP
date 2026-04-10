import {useMutation} from '@tanstack/react-query';
import {authApi} from '../services/authApi';
import {useAuthStore} from '../../../store/authStore';
import appStorage, {StorageKeys} from '../../../shared/services/storage';
import pushNotifications from '../../../shared/services/pushNotifications';

export const useGoogleSignIn = () => {
  const setAuth = useAuthStore((s) => s.setAuth);

  return useMutation({
    mutationFn: async (idToken: string) => {
      const {data} = await authApi.googleSignIn(idToken);
      return data;
    },
    onSuccess: (data) => {
      setAuth(data.user, data.tokens, data.is_new_user);
      appStorage.setObject(StorageKeys.AUTH_TOKENS, data.tokens);
      appStorage.setObject(StorageKeys.USER, data.user);

      // Register push token after sign-in
      registerPushToken();
    },
  });
};

export const useAppleSignIn = () => {
  const setAuth = useAuthStore((s) => s.setAuth);

  return useMutation({
    mutationFn: async (params: {
      identityToken: string;
      authorizationCode?: string;
      fullName?: string;
    }) => {
      const {data} = await authApi.appleSignIn(
        params.identityToken,
        params.authorizationCode,
        params.fullName,
      );
      return data;
    },
    onSuccess: (data) => {
      setAuth(data.user, data.tokens, data.is_new_user);
      appStorage.setObject(StorageKeys.AUTH_TOKENS, data.tokens);
      appStorage.setObject(StorageKeys.USER, data.user);

      registerPushToken();
    },
  });
};

export const useLogout = () => {
  const logout = useAuthStore((s) => s.logout);

  return useMutation({
    mutationFn: async () => {
      const {tokens} = useAuthStore.getState();
      if (tokens?.refresh_token) {
        await authApi.logout(tokens.refresh_token).catch(() => {});
      }
    },
    onSettled: () => {
      appStorage.delete(StorageKeys.AUTH_TOKENS);
      appStorage.delete(StorageKeys.USER);
      appStorage.delete(StorageKeys.PUSH_TOKEN);
      logout();
    },
  });
};

export const useDeleteAccount = () => {
  const logout = useAuthStore((s) => s.logout);

  return useMutation({
    mutationFn: async () => {
      await authApi.deleteAccount();
    },
    onSuccess: () => {
      appStorage.clearAll();
      logout();
    },
  });
};

// Helper to register push token after authentication
async function registerPushToken() {
  try {
    const token = await pushNotifications.register();
    if (token) {
      const platform = pushNotifications.getPlatform();
      // Fire and forget - don't block auth flow
      const api = (await import('../../../shared/services/api')).default;
      api.post('/notifications/push-token', {platform, token}).catch(() => {});
    }
  } catch (error) {
    console.warn('Push token registration failed:', error);
  }
}
