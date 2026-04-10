import {create} from 'zustand';

interface PlanetPosition {
  planet: string;
  sign: number;
  degree: number;
  house?: number;
  retrograde: boolean;
}

interface HouseCusp {
  number: number;
  sign: number;
  degree: number;
}

interface BirthChart {
  id: string;
  sun_sign: number;
  moon_sign?: number;
  rising_sign?: number;
  planets: PlanetPosition[];
  houses?: HouseCusp[];
  aspects: Array<{
    planet1: string;
    planet2: string;
    type: string;
    orb: number;
  }>;
  place_name: string;
  birth_date: string;
}

interface ChartState {
  chart: BirthChart | null;
  isLoading: boolean;

  // Onboarding flow data (temporary, before chart is computed)
  birthDate: string | null;
  birthTime: string | null;
  birthTimeKnown: boolean;
  birthLocation: string | null;
  birthLatitude: number | null;
  birthLongitude: number | null;

  setChart: (chart: BirthChart) => void;
  setLoading: (loading: boolean) => void;
  clearChart: () => void;
  clearOnboarding: () => void;
}

export const useChartStore = create<ChartState>((set) => ({
  chart: null,
  isLoading: false,

  // Onboarding defaults
  birthDate: null,
  birthTime: null,
  birthTimeKnown: true,
  birthLocation: null,
  birthLatitude: null,
  birthLongitude: null,

  setChart: (chart) => set({chart, isLoading: false}),
  setLoading: (isLoading) => set({isLoading}),
  clearChart: () => set({chart: null}),
  clearOnboarding: () => set({
    birthDate: null,
    birthTime: null,
    birthTimeKnown: true,
    birthLocation: null,
    birthLatitude: null,
    birthLongitude: null,
  }),
}));
