import {useQuery, useMutation, useQueryClient} from '@tanstack/react-query';
import api from '../../../shared/services/api';
import type {FriendWithUser, FriendCode} from '../../../shared/types/api';
import {useFriendStore} from '../../../store/friendStore';

export const useFriendsList = () => {
  const setFriends = useFriendStore((s) => s.setFriends);

  return useQuery({
    queryKey: ['friends'],
    queryFn: async () => {
      const {data} = await api.get<FriendWithUser[]>('/friends');
      setFriends(data);
      return data;
    },
    staleTime: 5 * 60 * 1000,
  });
};

export const usePendingRequests = () => {
  const setPending = useFriendStore((s) => s.setPendingRequests);

  return useQuery({
    queryKey: ['friends', 'pending'],
    queryFn: async () => {
      const {data} = await api.get<FriendWithUser[]>('/friends/requests');
      setPending(data);
      return data;
    },
    staleTime: 60 * 1000,
  });
};

export const useSendFriendRequest = () => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (params: {code?: string; user_id?: string}) => {
      const {data} = await api.post('/friends/request', params);
      return data;
    },
    onSuccess: () => {
      queryClient.invalidateQueries({queryKey: ['friends']});
    },
  });
};

export const useAcceptRequest = () => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (friendshipId: string) => {
      const {data} = await api.post(`/friends/accept/${friendshipId}`);
      return data;
    },
    onSuccess: () => {
      queryClient.invalidateQueries({queryKey: ['friends']});
      queryClient.invalidateQueries({queryKey: ['friends', 'pending']});
    },
  });
};

export const useRemoveFriend = () => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (friendshipId: string) => {
      await api.delete(`/friends/${friendshipId}`);
    },
    onSuccess: () => {
      queryClient.invalidateQueries({queryKey: ['friends']});
    },
  });
};

export const useGenerateFriendCode = () => {
  return useMutation({
    mutationFn: async () => {
      const {data} = await api.post<FriendCode>('/friends/code');
      return data;
    },
  });
};
