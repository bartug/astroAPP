import React, {useState, useCallback} from 'react';
import {View, Text, StyleSheet, TextInput, ActivityIndicator, TouchableOpacity, FlatList} from 'react-native';
import {useTranslation} from 'react-i18next';
import {Screen} from '../../../shared/components/Screen';
import {Button} from '../../../shared/components/Button';
import {colors, typography, spacing, borderRadius} from '../../../theme';
import {useAuthStore} from '../../../store/authStore';
import {useChartStore} from '../../../store/chartStore';
import {usePlaceSearch, getPlaceDetails, PlacePrediction} from '../../../shared/services/places';
import api from '../../../shared/services/api';
import analytics from '../../../shared/services/analytics';

export const BirthLocationScreen: React.FC = () => {
  const {t} = useTranslation();
  const setOnboardingComplete = useAuthStore((s) => s.setOnboardingComplete);
  const setChart = useChartStore((s) => s.setChart);
  const chartState = useChartStore();
  const [query, setQuery] = useState('');
  const [selectedPlace, setSelectedPlace] = useState<{name: string; lat: number; lng: number} | null>(null);
  const [loading, setLoading] = useState(false);
  const [computing, setComputing] = useState(false);

  const {results: placeResults, loading: searchLoading} = usePlaceSearch(query);

  const handleSelectPlace = useCallback(async (prediction: PlacePrediction) => {
    setQuery(prediction.mainText);
    const details = await getPlaceDetails(prediction.placeId);
    if (details) {
      setSelectedPlace({
        name: details.formattedAddress,
        lat: details.latitude,
        lng: details.longitude,
      });
      useChartStore.setState({
        birthLocation: details.formattedAddress,
        birthLatitude: details.latitude,
        birthLongitude: details.longitude,
      });
    }
  }, []);

  const handleSubmit = async () => {
    try {
      setComputing(true);
      analytics.action('onboarding_complete', 'onboarding');

      const lat = selectedPlace?.lat ?? chartState.birthLatitude ?? 41.0082;
      const lng = selectedPlace?.lng ?? chartState.birthLongitude ?? 28.9784;
      const placeName = selectedPlace?.name ?? (query || 'Unknown');

      const response = await api.post('/charts', {
        birth_date: chartState.birthDate || '1995-06-15',
        birth_time: chartState.birthTime || '12:00',
        birth_time_known: chartState.birthTimeKnown,
        latitude: lat,
        longitude: lng,
        place_name: placeName,
      });
      setChart(response.data);
      setOnboardingComplete();
    } catch (error) {
      console.error('Chart creation failed:', error);
      setOnboardingComplete();
    } finally {
      setComputing(false);
    }
  };

  if (computing) {
    return (
      <Screen style={styles.container}>
        <View style={styles.computingContainer}>
          <Text style={styles.computingIcon}>✧</Text>
          <ActivityIndicator size="large" color={colors.primary} />
          <Text style={styles.computingText}>{t('onboarding.computing')}</Text>
        </View>
      </Screen>
    );
  }

  return (
    <Screen style={styles.container}>
      <View style={styles.content}>
        <View style={styles.header}>
          <Text style={styles.stepIndicator}>3 / 3</Text>
          <Text style={styles.title}>{t('onboarding.birth_location')}</Text>
        </View>

        <View style={styles.searchContainer}>
          <TextInput
            style={[styles.searchInput, selectedPlace && styles.searchInputSelected]}
            placeholder={t('onboarding.search_location')}
            placeholderTextColor={colors.text.tertiary}
            value={query}
            onChangeText={(text) => {
              setQuery(text);
              if (selectedPlace) setSelectedPlace(null);
            }}
            autoFocus
          />

          {searchLoading && (
            <View style={styles.searchLoadingContainer}>
              <ActivityIndicator size="small" color={colors.secondary} />
            </View>
          )}

          {placeResults.length > 0 && !selectedPlace && (
            <FlatList
              data={placeResults}
              keyExtractor={(item) => item.placeId}
              keyboardShouldPersistTaps="handled"
              style={styles.resultsList}
              renderItem={({item}) => (
                <TouchableOpacity
                  style={styles.resultItem}
                  onPress={() => handleSelectPlace(item)}
                  activeOpacity={0.7}>
                  <Text style={styles.resultMainText}>{item.mainText}</Text>
                  <Text style={styles.resultSecondaryText}>{item.secondaryText}</Text>
                </TouchableOpacity>
              )}
              ItemSeparatorComponent={() => <View style={styles.resultSeparator} />}
            />
          )}

          {selectedPlace && (
            <View style={styles.selectedContainer}>
              <Text style={styles.selectedIcon}>📍</Text>
              <Text style={styles.selectedText}>{selectedPlace.name}</Text>
            </View>
          )}
        </View>

        <View style={styles.footer}>
          <Button
            title={t('onboarding.continue')}
            onPress={handleSubmit}
            variant="primary"
            size="lg"
            loading={loading}
            disabled={!query.trim()}
          />
        </View>
      </View>
    </Screen>
  );
};

const styles = StyleSheet.create({
  container: {
    backgroundColor: colors.background,
  },
  content: {
    flex: 1,
    paddingHorizontal: spacing['2xl'],
    paddingTop: spacing['3xl'],
  },
  header: {
    marginBottom: spacing['2xl'],
  },
  stepIndicator: {
    ...typography.caption,
    color: colors.secondary,
    marginBottom: spacing.sm,
  },
  title: {
    ...typography.h1,
    color: colors.text.primary,
  },
  searchContainer: {
    flex: 1,
  },
  searchInput: {
    ...typography.body,
    backgroundColor: colors.surface,
    borderRadius: borderRadius.lg,
    paddingHorizontal: spacing.base,
    paddingVertical: spacing.md,
    borderWidth: 1,
    borderColor: colors.border,
    color: colors.text.primary,
  },
  searchInputSelected: {
    borderColor: colors.primary,
    backgroundColor: colors.primary + '08',
  },
  searchLoadingContainer: {
    paddingVertical: spacing.sm,
    alignItems: 'center',
  },
  resultsList: {
    backgroundColor: colors.surface,
    borderRadius: borderRadius.lg,
    marginTop: spacing.xs,
    maxHeight: 280,
    borderWidth: 1,
    borderColor: colors.border,
  },
  resultItem: {
    paddingHorizontal: spacing.base,
    paddingVertical: spacing.md,
  },
  resultMainText: {
    ...typography.body,
    color: colors.text.primary,
    fontWeight: '600',
  },
  resultSecondaryText: {
    ...typography.caption,
    color: colors.text.tertiary,
    marginTop: 2,
  },
  resultSeparator: {
    height: 1,
    backgroundColor: colors.border,
    marginHorizontal: spacing.base,
  },
  selectedContainer: {
    flexDirection: 'row',
    alignItems: 'center',
    marginTop: spacing.md,
    paddingHorizontal: spacing.base,
    paddingVertical: spacing.md,
    backgroundColor: colors.primary + '0A',
    borderRadius: borderRadius.lg,
  },
  selectedIcon: {
    fontSize: 18,
    marginRight: spacing.sm,
  },
  selectedText: {
    ...typography.body,
    color: colors.text.secondary,
    flex: 1,
  },
  footer: {
    paddingBottom: spacing['2xl'],
  },
  computingContainer: {
    flex: 1,
    alignItems: 'center',
    justifyContent: 'center',
  },
  computingIcon: {
    fontSize: 48,
    color: colors.primary,
    marginBottom: spacing.xl,
  },
  computingText: {
    ...typography.h3,
    color: colors.text.secondary,
    marginTop: spacing.xl,
  },
});
