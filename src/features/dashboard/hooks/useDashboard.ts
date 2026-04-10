import {useQuery} from '@tanstack/react-query';
import api from '../../../shared/services/api';
import type {BirthChart, DailyHoroscope} from '../../../shared/types/api';
import {useChartStore} from '../../../store/chartStore';

export const useMyChart = () => {
  const setChart = useChartStore((s) => s.setChart);

  return useQuery({
    queryKey: ['chart', 'me'],
    queryFn: async () => {
      const {data} = await api.get<BirthChart>('/charts/me');
      setChart(data);
      return data;
    },
    staleTime: 24 * 60 * 60 * 1000, // 24 hours
  });
};

export const useDailyHoroscope = () => {
  return useQuery({
    queryKey: ['horoscope', 'daily'],
    queryFn: async () => {
      const {data} = await api.get<DailyHoroscope>('/horoscopes/daily');
      return data;
    },
    staleTime: 60 * 60 * 1000, // 1 hour
  });
};

export const useHouseAnalysis = () => {
  return useQuery({
    queryKey: ['chart', 'houses'],
    queryFn: async () => {
      const {data} = await api.get('/charts/me/houses');
      return data as Array<{
        house: number;
        sign: string;
        description: string;
        planets_in_house: string[];
      }>;
    },
    staleTime: 24 * 60 * 60 * 1000,
  });
};

export const useCurrentTransits = () => {
  return useQuery({
    queryKey: ['chart', 'transits'],
    queryFn: async () => {
      const {data} = await api.get('/charts/me/transits');
      return data as Array<{
        transit_planet: string;
        natal_planet: string;
        aspect_type: string;
        orb: number;
        transit_house: number;
      }>;
    },
    staleTime: 6 * 60 * 60 * 1000, // 6 hours
  });
};
