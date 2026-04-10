import {useQuery} from '@tanstack/react-query';
import api from '../../../shared/services/api';
import type {CompatibilityResult} from '../../../shared/types/api';

export const useCompatibility = (friendId: string) => {
  return useQuery({
    queryKey: ['compatibility', friendId],
    queryFn: async () => {
      const {data} = await api.get<CompatibilityResult>(`/compatibility/${friendId}`);
      return data;
    },
    staleTime: 7 * 24 * 60 * 60 * 1000, // 7 days
    enabled: !!friendId,
  });
};

export const useCompatibilityDimension = (friendId: string, dimension: string) => {
  return useQuery({
    queryKey: ['compatibility', friendId, dimension],
    queryFn: async () => {
      const {data} = await api.get(`/compatibility/${friendId}/${dimension}`);
      return data as {
        dimension: string;
        score: number;
        description: string;
        aspects?: Array<{planet1: string; planet2: string; type: string; orb: number}>;
        narrative?: string;
      };
    },
    staleTime: 7 * 24 * 60 * 60 * 1000,
    enabled: !!friendId && !!dimension,
  });
};
