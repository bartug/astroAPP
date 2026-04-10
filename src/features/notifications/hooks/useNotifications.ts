import {useQuery, useMutation, useQueryClient} from '@tanstack/react-query';
import api from '../../../shared/services/api';
import type {Notification, NotificationPreferences} from '../../../shared/types/api';
import {useNotificationStore} from '../../../store/notificationStore';

export const useNotifications = (limit = 20, offset = 0) => {
  const setNotifications = useNotificationStore((s) => s.setNotifications);

  return useQuery({
    queryKey: ['notifications', limit, offset],
    queryFn: async () => {
      const {data} = await api.get<Notification[]>('/notifications', {
        params: {limit, offset},
      });
      setNotifications(data);
      return data;
    },
    staleTime: 60 * 1000,
  });
};

export const useMarkNotificationRead = () => {
  const queryClient = useQueryClient();
  const markAsRead = useNotificationStore((s) => s.markAsRead);

  return useMutation({
    mutationFn: async (notificationId: string) => {
      await api.patch(`/notifications/${notificationId}/read`);
      return notificationId;
    },
    onSuccess: (id) => {
      markAsRead(id);
      queryClient.invalidateQueries({queryKey: ['notifications']});
    },
  });
};

export const useRegisterPushToken = () => {
  return useMutation({
    mutationFn: async (params: {platform: string; token: string}) => {
      await api.post('/notifications/push-token', params);
    },
  });
};

export const useNotificationPreferences = () => {
  return useQuery({
    queryKey: ['notification-preferences'],
    queryFn: async () => {
      const {data} = await api.get<NotificationPreferences>('/notifications/preferences');
      return data;
    },
  });
};

export const useUpdateNotificationPreferences = () => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (prefs: Partial<NotificationPreferences>) => {
      const {data} = await api.patch<NotificationPreferences>('/notifications/preferences', prefs);
      return data;
    },
    onSuccess: () => {
      queryClient.invalidateQueries({queryKey: ['notification-preferences']});
    },
  });
};
