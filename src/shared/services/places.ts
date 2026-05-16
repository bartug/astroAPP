import {useState, useEffect, useRef} from 'react';

// Google Places Autocomplete types
export interface PlacePrediction {
  placeId: string;
  description: string;
  mainText: string;
  secondaryText: string;
}

export interface PlaceDetails {
  placeId: string;
  name: string;
  formattedAddress: string;
  latitude: number;
  longitude: number;
  country?: string;
  city?: string;
}

// TODO: Replace with your Google Places API key
const PLACES_API_KEY = '__GOOGLE_PLACES_API_KEY__';
const BASE_URL = 'https://maps.googleapis.com/maps/api/place';

/**
 * Search for place predictions (autocomplete)
 */
export async function searchPlaces(query: string): Promise<PlacePrediction[]> {
  if (!query || query.length < 2) return [];

  try {
    const url = `${BASE_URL}/autocomplete/json?input=${encodeURIComponent(query)}&types=(cities)&key=${PLACES_API_KEY}`;
    const response = await fetch(url);
    const data = await response.json();

    if (data.status !== 'OK') return [];

    return data.predictions.map((p: any) => ({
      placeId: p.place_id,
      description: p.description,
      mainText: p.structured_formatting?.main_text || p.description,
      secondaryText: p.structured_formatting?.secondary_text || '',
    }));
  } catch {
    return [];
  }
}

/**
 * Get place details (lat/lng) from place ID
 */
export async function getPlaceDetails(placeId: string): Promise<PlaceDetails | null> {
  try {
    const url = `${BASE_URL}/details/json?place_id=${placeId}&fields=name,formatted_address,geometry,address_components&key=${PLACES_API_KEY}`;
    const response = await fetch(url);
    const data = await response.json();

    if (data.status !== 'OK' || !data.result) return null;

    const result = data.result;
    const addressComponents = result.address_components || [];

    const country = addressComponents.find((c: any) => c.types.includes('country'))?.long_name;
    const city = addressComponents.find((c: any) =>
      c.types.includes('locality') || c.types.includes('administrative_area_level_1'),
    )?.long_name;

    return {
      placeId,
      name: result.name,
      formattedAddress: result.formatted_address,
      latitude: result.geometry.location.lat,
      longitude: result.geometry.location.lng,
      country,
      city,
    };
  } catch {
    return null;
  }
}

/**
 * Hook for debounced place search
 */
export function usePlaceSearch(query: string, debounceMs = 300) {
  const [results, setResults] = useState<PlacePrediction[]>([]);
  const [loading, setLoading] = useState(false);
  const timerRef = useRef<ReturnType<typeof setTimeout> | null>(null);

  useEffect(() => {
    if (timerRef.current) clearTimeout(timerRef.current);

    if (!query || query.length < 2) {
      setResults([]);
      setLoading(false);
      return;
    }

    setLoading(true);
    timerRef.current = setTimeout(async () => {
      const predictions = await searchPlaces(query);
      setResults(predictions);
      setLoading(false);
    }, debounceMs);

    return () => {
      if (timerRef.current) clearTimeout(timerRef.current);
    };
  }, [query, debounceMs]);

  return {results, loading};
}
