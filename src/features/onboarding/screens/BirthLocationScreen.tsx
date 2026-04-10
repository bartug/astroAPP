import React, {useState} from 'react';
import {View, Text, StyleSheet, TextInput, ActivityIndicator} from 'react-native';
import {useTranslation} from 'react-i18next';
import {Screen} from '../../../shared/components/Screen';
import {Button} from '../../../shared/components/Button';
import {colors, typography, spacing, borderRadius} from '../../../theme';
import {useAuthStore} from '../../../store/authStore';
import {useChartStore} from '../../../store/chartStore';
import api from '../../../shared/services/api';

export const BirthLocationScreen: React.FC = () => {
  const {t} = useTranslation();
  const setOnboardingComplete = useAuthStore((s) => s.setOnboardingComplete);
  const setChart = useChartStore((s) => s.setChart);
  const [query, setQuery] = useState('');
  const [loading, setLoading] = useState(false);
  const [computing, setComputing] = useState(false);

  const handleSubmit = async () => {
    try {
      setComputing(true);
      // TODO: Use actual location data from Google Places API
      const response = await api.post('/charts', {
        birth_date: '1995-06-15', // from previous screen
        birth_time: '14:30',      // from previous screen
        birth_time_known: true,
        latitude: 41.0082,
        longitude: 28.9784,
        place_name: query || 'Istanbul, Turkey',
      });
      setChart(response.data);
      setOnboardingComplete();
    } catch (error) {
      console.error('Chart creation failed:', error);
      // For development, complete onboarding anyway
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
            style={styles.searchInput}
            placeholder={t('onboarding.search_location')}
            placeholderTextColor={colors.text.tertiary}
            value={query}
            onChangeText={setQuery}
            autoFocus
          />
          {/* TODO: Google Places autocomplete results list */}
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
