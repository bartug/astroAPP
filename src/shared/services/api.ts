import axios, {AxiosError, InternalAxiosRequestConfig} from 'axios';
import {useAuthStore} from '../../store/authStore';

const API_BASE_URL = __DEV__
  ? 'http://localhost:8080/api/v1'
  : 'https://api.stellara.app/api/v1';

const api = axios.create({
  baseURL: API_BASE_URL,
  timeout: 15000,
  headers: {
    'Content-Type': 'application/json',
  },
});

// Request interceptor - attach auth token and locale
api.interceptors.request.use(
  (config: InternalAxiosRequestConfig) => {
    const {tokens, user} = useAuthStore.getState();

    if (tokens?.access_token) {
      config.headers.Authorization = `Bearer ${tokens.access_token}`;
    }

    if (user?.locale) {
      config.headers['Accept-Language'] = user.locale;
    }

    if (user?.timezone) {
      config.headers['X-Timezone'] = user.timezone;
    }

    return config;
  },
  (error) => Promise.reject(error),
);

// Response interceptor - handle token refresh
let isRefreshing = false;
let failedQueue: Array<{
  resolve: (value: unknown) => void;
  reject: (reason?: unknown) => void;
}> = [];

const processQueue = (error: unknown) => {
  failedQueue.forEach((prom) => {
    if (error) {
      prom.reject(error);
    } else {
      prom.resolve(undefined);
    }
  });
  failedQueue = [];
};

api.interceptors.response.use(
  (response) => response,
  async (error: AxiosError) => {
    const originalRequest = error.config as InternalAxiosRequestConfig & {
      _retry?: boolean;
    };

    if (error.response?.status === 401 && !originalRequest._retry) {
      if (isRefreshing) {
        return new Promise((resolve, reject) => {
          failedQueue.push({resolve, reject});
        }).then(() => api(originalRequest));
      }

      originalRequest._retry = true;
      isRefreshing = true;

      const {tokens, setTokens, logout} = useAuthStore.getState();

      if (!tokens?.refresh_token) {
        logout();
        return Promise.reject(error);
      }

      try {
        const response = await axios.post(`${API_BASE_URL}/auth/refresh`, {
          refresh_token: tokens.refresh_token,
        });

        const newTokens = response.data;
        setTokens(newTokens);

        processQueue(null);

        originalRequest.headers.Authorization = `Bearer ${newTokens.access_token}`;
        return api(originalRequest);
      } catch (refreshError) {
        processQueue(refreshError);
        logout();
        return Promise.reject(refreshError);
      } finally {
        isRefreshing = false;
      }
    }

    return Promise.reject(error);
  },
);

export default api;
export {API_BASE_URL};
