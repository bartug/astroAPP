import React from 'react';
import {
  View,
  Text,
  StyleSheet,
  ActivityIndicator,
  ScrollView,
} from 'react-native';
import {useTranslation} from 'react-i18next';
import {useQuery} from '@tanstack/react-query';
import {Screen} from '../../../shared/components/Screen';
import {Button} from '../../../shared/components/Button';
import {useSubscription} from '../../../app/providers/SubscriptionProvider';
import {colors, typography, spacing, borderRadius} from '../../../theme';
import api from '../../../shared/services/api';

const CHAOS_PURPLE = '#4A148C';
const CHAOS_DARK = '#1A0A2E';
const CHAOS_CARD_BG = '#2D1B4E';

interface ChaosHoroscope {
  content: string;
  sign: string;
  date: string;
}

const fetchChaosHoroscope = async (): Promise<ChaosHoroscope> => {
  const response = await api.get('/horoscopes/daily', {
    params: {tier: 'chaos'},
  });
  return response.data;
};

export const ChaosWhisperScreen: React.FC = () => {
  const {t} = useTranslation();
  const {isPremium} = useSubscription();

  const {
    data: horoscope,
    isLoading,
    isError,
    refetch,
  } = useQuery({
    queryKey: ['chaosHoroscope'],
    queryFn: fetchChaosHoroscope,
    enabled: isPremium,
  });

  if (!isPremium) {
    return (
      <Screen style={styles.screen}>
        <View style={styles.lockedContainer}>
          <Text style={styles.lockedIcon}>🔒</Text>
          <Text style={styles.lockedTitle}>{t('chaos.locked_title')}</Text>
          <Text style={styles.lockedSubtitle}>
            {t('chaos.locked_subtitle')}
          </Text>
          <Button
            title={t('subscription.upgrade')}
            onPress={() => {}}
            variant="primary"
            size="lg"
            style={styles.upgradeButton}
          />
        </View>
      </Screen>
    );
  }

  return (
    <Screen style={styles.screen}>
      <ScrollView
        style={styles.scrollView}
        contentContainerStyle={styles.scrollContent}
        showsVerticalScrollIndicator={false}>
        {/* Header */}
        <View style={styles.header}>
          <Text style={styles.headerIcon}>⚡</Text>
          <Text style={styles.title}>{t('chaos.title')}</Text>
          <Text style={styles.subtitle}>{t('chaos.subtitle')}</Text>
        </View>

        {/* Content */}
        {isLoading && (
          <View style={styles.centerState}>
            <ActivityIndicator size="large" color={CHAOS_PURPLE} />
          </View>
        )}

        {isError && (
          <View style={styles.centerState}>
            <Text style={styles.errorText}>{t('common.error')}</Text>
            <Button
              title={t('common.retry')}
              onPress={() => refetch()}
              variant="outline"
              size="md"
              style={styles.retryButton}
            />
          </View>
        )}

        {horoscope && !isLoading && !isError && (
          <View style={styles.chaosCard}>
            <Text style={styles.chaosEmoji}>🔥</Text>
            <Text style={styles.chaosContent}>{horoscope.content}</Text>
          </View>
        )}

        {/* Actions */}
        {horoscope && !isLoading && !isError && (
          <View style={styles.actions}>
            <Button
              title={t('chaos.share')}
              onPress={() => {}}
              variant="primary"
              size="lg"
              style={styles.shareButton}
            />
            <Button
              title={t('chaos.refresh')}
              onPress={() => refetch()}
              variant="ghost"
              size="md"
            />
          </View>
        )}
      </ScrollView>
    </Screen>
  );
};

const styles = StyleSheet.create({
  screen: {
    backgroundColor: CHAOS_DARK,
  },
  scrollView: {
    flex: 1,
  },
  scrollContent: {
    padding: spacing.xl,
    paddingBottom: spacing['4xl'],
  },

  // Header
  header: {
    alignItems: 'center',
    marginBottom: spacing['2xl'],
  },
  headerIcon: {
    fontSize: 48,
    marginBottom: spacing.md,
  },
  title: {
    ...typography.h1,
    color: colors.text.inverse,
    textAlign: 'center',
  },
  subtitle: {
    ...typography.bodySmall,
    color: colors.text.tertiary,
    textAlign: 'center',
    marginTop: spacing.sm,
  },

  // Locked state
  lockedContainer: {
    flex: 1,
    justifyContent: 'center',
    alignItems: 'center',
    padding: spacing['2xl'],
    backgroundColor: CHAOS_DARK,
  },
  lockedIcon: {
    fontSize: 64,
    marginBottom: spacing.xl,
  },
  lockedTitle: {
    ...typography.h2,
    color: colors.text.inverse,
    textAlign: 'center',
    marginBottom: spacing.md,
  },
  lockedSubtitle: {
    ...typography.body,
    color: colors.text.tertiary,
    textAlign: 'center',
    marginBottom: spacing['2xl'],
  },
  upgradeButton: {
    backgroundColor: CHAOS_PURPLE,
    width: '100%',
  },

  // Center state (loading / error)
  centerState: {
    alignItems: 'center',
    justifyContent: 'center',
    paddingVertical: spacing['5xl'],
  },
  errorText: {
    ...typography.body,
    color: colors.error,
    marginBottom: spacing.base,
  },
  retryButton: {
    borderColor: CHAOS_PURPLE,
  },

  // Chaos card
  chaosCard: {
    backgroundColor: CHAOS_CARD_BG,
    borderRadius: borderRadius.xl,
    padding: spacing.xl,
    borderWidth: 1,
    borderColor: CHAOS_PURPLE,
    marginBottom: spacing.xl,
  },
  chaosEmoji: {
    fontSize: 32,
    marginBottom: spacing.md,
  },
  chaosContent: {
    ...typography.body,
    color: colors.text.inverse,
    lineHeight: 26,
  },

  // Actions
  actions: {
    alignItems: 'center',
    gap: spacing.md,
  },
  shareButton: {
    backgroundColor: CHAOS_PURPLE,
    width: '100%',
  },
});
