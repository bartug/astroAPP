import React from 'react';
import {View, Text, StyleSheet, ScrollView, TouchableOpacity} from 'react-native';
import {useTranslation} from 'react-i18next';
import {Screen} from '../../../shared/components/Screen';
import {colors, typography, spacing, borderRadius} from '../../../theme';
import {useChartStore} from '../../../store/chartStore';
import {getSignName, getSignByIndex, ZODIAC_SIGNS} from '../../../shared/utils/zodiac';
import {useAuthStore} from '../../../store/authStore';

export const DashboardScreen: React.FC = () => {
  const {t} = useTranslation();
  const chart = useChartStore((s) => s.chart);
  const user = useAuthStore((s) => s.user);
  const locale = user?.locale || 'en';

  const sunSign = chart?.sun_sign ?? 0;
  const sign = getSignByIndex(sunSign);

  return (
    <Screen>
      <ScrollView
        style={styles.container}
        contentContainerStyle={styles.contentContainer}
        showsVerticalScrollIndicator={false}>
        {/* Header */}
        <View style={styles.header}>
          <Text style={styles.greeting}>
            {getSignName(sunSign, locale)}
          </Text>
          <Text style={styles.signSymbol}>{sign.symbol}</Text>
        </View>

        {/* Daily Horoscope Card */}
        <View style={styles.card}>
          <View style={styles.cardHeader}>
            <Text style={styles.cardTitle}>{t('dashboard.daily')}</Text>
            <View style={styles.dateBadge}>
              <Text style={styles.dateText}>
                {new Date().toLocaleDateString(locale, {
                  month: 'short',
                  day: 'numeric',
                })}
              </Text>
            </View>
          </View>
          <Text style={styles.horoscopeText}>
            Today the cosmos aligns in your favor. Mercury's influence on your
            communication sector brings clarity to conversations that have been
            lingering. Trust your intuition.
          </Text>
          <TouchableOpacity>
            <Text style={styles.readMore}>{t('dashboard.read_more')}</Text>
          </TouchableOpacity>
        </View>

        {/* Quick Stats */}
        {chart && (
          <View style={styles.statsRow}>
            <View style={styles.statCard}>
              <Text style={styles.statLabel}>Sun</Text>
              <Text style={styles.statValue}>
                {getSignName(chart.sun_sign, locale)}
              </Text>
            </View>
            {chart.moon_sign != null && (
              <View style={styles.statCard}>
                <Text style={styles.statLabel}>Moon</Text>
                <Text style={styles.statValue}>
                  {getSignName(chart.moon_sign, locale)}
                </Text>
              </View>
            )}
            {chart.rising_sign != null && (
              <View style={styles.statCard}>
                <Text style={styles.statLabel}>Rising</Text>
                <Text style={styles.statValue}>
                  {getSignName(chart.rising_sign, locale)}
                </Text>
              </View>
            )}
          </View>
        )}

        {/* 12 Houses Section */}
        <View style={styles.sectionHeader}>
          <Text style={styles.sectionTitle}>{t('dashboard.houses')}</Text>
        </View>
        <View style={styles.housesGrid}>
          {Array.from({length: 12}, (_, i) => (
            <TouchableOpacity key={i} style={styles.houseCard}>
              <Text style={styles.houseNumber}>{i + 1}</Text>
              <Text style={styles.houseName}>
                {chart?.houses?.[i]
                  ? getSignName(chart.houses[i].sign, locale)
                  : '---'}
              </Text>
              <View style={styles.houseLine} />
            </TouchableOpacity>
          ))}
        </View>

        {/* Transits Section */}
        <View style={styles.sectionHeader}>
          <Text style={styles.sectionTitle}>{t('dashboard.transits')}</Text>
        </View>
        <View style={styles.card}>
          <Text style={styles.transitText}>
            No significant transits detected right now. Check back in a few hours.
          </Text>
        </View>
      </ScrollView>
    </Screen>
  );
};

const styles = StyleSheet.create({
  container: {
    flex: 1,
  },
  contentContainer: {
    padding: spacing.base,
    paddingBottom: spacing['4xl'],
  },
  header: {
    flexDirection: 'row',
    justifyContent: 'space-between',
    alignItems: 'center',
    marginBottom: spacing.xl,
    paddingHorizontal: spacing.sm,
  },
  greeting: {
    ...typography.h1,
    color: colors.primary,
  },
  signSymbol: {
    fontSize: 36,
    color: colors.secondary,
  },
  card: {
    backgroundColor: colors.surface,
    borderRadius: borderRadius.xl,
    padding: spacing.base,
    marginBottom: spacing.base,
    borderWidth: 1,
    borderColor: colors.border,
  },
  cardHeader: {
    flexDirection: 'row',
    justifyContent: 'space-between',
    alignItems: 'center',
    marginBottom: spacing.md,
  },
  cardTitle: {
    ...typography.h3,
    color: colors.text.primary,
  },
  dateBadge: {
    backgroundColor: colors.background,
    paddingHorizontal: spacing.md,
    paddingVertical: spacing.xs,
    borderRadius: borderRadius.full,
  },
  dateText: {
    ...typography.caption,
    color: colors.text.secondary,
  },
  horoscopeText: {
    ...typography.body,
    color: colors.text.primary,
    lineHeight: 26,
  },
  readMore: {
    ...typography.label,
    color: colors.accent,
    marginTop: spacing.md,
  },
  statsRow: {
    flexDirection: 'row',
    gap: spacing.sm,
    marginBottom: spacing.xl,
  },
  statCard: {
    flex: 1,
    backgroundColor: colors.surface,
    borderRadius: borderRadius.lg,
    padding: spacing.md,
    alignItems: 'center',
    borderWidth: 1,
    borderColor: colors.border,
  },
  statLabel: {
    ...typography.caption,
    color: colors.text.tertiary,
    marginBottom: spacing.xs,
  },
  statValue: {
    ...typography.h4,
    color: colors.primary,
  },
  sectionHeader: {
    marginBottom: spacing.md,
    paddingHorizontal: spacing.sm,
  },
  sectionTitle: {
    ...typography.h2,
    color: colors.text.primary,
  },
  housesGrid: {
    flexDirection: 'row',
    flexWrap: 'wrap',
    gap: spacing.sm,
    marginBottom: spacing.xl,
  },
  houseCard: {
    width: '31%',
    backgroundColor: colors.surface,
    borderRadius: borderRadius.lg,
    padding: spacing.md,
    alignItems: 'center',
    borderWidth: 1,
    borderColor: colors.border,
  },
  houseNumber: {
    ...typography.h3,
    color: colors.primary,
  },
  houseName: {
    ...typography.caption,
    color: colors.text.secondary,
    marginTop: spacing.xs,
  },
  houseLine: {
    width: 24,
    height: 1,
    backgroundColor: colors.secondary,
    marginTop: spacing.sm,
    opacity: 0.5,
  },
  transitText: {
    ...typography.body,
    color: colors.text.secondary,
    fontStyle: 'italic',
  },
});
