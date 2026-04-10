import React from 'react';
import {View, Text, StyleSheet, ScrollView, ActivityIndicator} from 'react-native';
import {useTranslation} from 'react-i18next';
import {useRoute} from '@react-navigation/native';
import {Screen} from '../../../shared/components/Screen';
import {PremiumGate} from '../../../shared/components/PremiumGate';
import {colors, typography, spacing, borderRadius} from '../../../theme';
import {useCompatibility} from '../hooks/useCompatibility';
import {RadarChart} from '../components/RadarChart';
import {useAuthStore} from '../../../store/authStore';

export const DeepSyncScreen: React.FC = () => {
  const {t} = useTranslation();
  const route = useRoute<any>();
  const friendId = route.params?.friendId;
  const {data, isLoading} = useCompatibility(friendId);
  const tier = useAuthStore((s) => s.tokens)
    ? 'premium'
    : 'free'; // Simplified - real implementation checks JWT

  if (isLoading) {
    return (
      <Screen style={styles.centered}>
        <ActivityIndicator size="large" color={colors.primary} />
      </Screen>
    );
  }

  if (!data) {
    return (
      <Screen style={styles.centered}>
        <Text style={styles.errorText}>Compatibility data not available</Text>
      </Screen>
    );
  }

  const dimensions = [
    {key: 'physical', label: t('compatibility.physical'), score: data.physical_score, color: '#E53E3E'},
    {key: 'emotional', label: t('compatibility.emotional'), score: data.emotional_score, color: '#9F7AEA'},
    {key: 'mental', label: t('compatibility.mental'), score: data.mental_score, color: '#4299E1'},
    {key: 'spiritual', label: t('compatibility.spiritual'), score: data.spiritual_score, color: '#48BB78'},
  ];

  return (
    <Screen>
      <ScrollView
        style={styles.container}
        contentContainerStyle={styles.content}
        showsVerticalScrollIndicator={false}>
        <Text style={styles.title}>{t('compatibility.title')}</Text>

        {/* Overall Score */}
        <View style={styles.overallCard}>
          <Text style={styles.overallLabel}>{t('compatibility.overall')}</Text>
          <View style={styles.scoreCircle}>
            <Text style={styles.overallScore}>{data.overall_score}</Text>
            <Text style={styles.percent}>%</Text>
          </View>
        </View>

        {/* Radar Chart */}
        <View style={styles.chartCard}>
          <RadarChart
            data={dimensions.map((d) => ({label: d.key, value: d.score / 100}))}
            size={260}
            color={colors.primary}
            fillColor={colors.secondary}
          />
        </View>

        {/* Dimension Cards */}
        {dimensions.map((dim) => (
          <View key={dim.key} style={styles.dimensionCard}>
            <View style={styles.dimensionHeader}>
              <View style={[styles.dimensionDot, {backgroundColor: dim.color}]} />
              <Text style={styles.dimensionLabel}>{dim.label}</Text>
              <Text style={[styles.dimensionScore, {color: dim.color}]}>{dim.score}%</Text>
            </View>
            <View style={styles.progressBar}>
              <View
                style={[
                  styles.progressFill,
                  {width: `${dim.score}%`, backgroundColor: dim.color},
                ]}
              />
            </View>

            {/* Premium narrative */}
            <PremiumGate isPremium={tier === 'premium'} onUpgrade={() => {}}>
              <Text style={styles.dimensionNarrative}>
                {data.narrative?.[dim.key] || t('compatibility.premium_detail')}
              </Text>
            </PremiumGate>
          </View>
        ))}
      </ScrollView>
    </Screen>
  );
};

const styles = StyleSheet.create({
  container: {flex: 1},
  content: {padding: spacing.base, paddingBottom: spacing['4xl']},
  centered: {flex: 1, alignItems: 'center', justifyContent: 'center'},
  errorText: {...typography.body, color: colors.text.secondary},
  title: {...typography.h1, color: colors.primary, marginBottom: spacing.xl},
  overallCard: {
    backgroundColor: colors.surface,
    borderRadius: borderRadius.xl,
    padding: spacing.xl,
    alignItems: 'center',
    marginBottom: spacing.base,
    borderWidth: 1,
    borderColor: colors.border,
  },
  overallLabel: {...typography.label, color: colors.text.secondary, marginBottom: spacing.md},
  scoreCircle: {
    flexDirection: 'row',
    alignItems: 'flex-end',
  },
  overallScore: {
    fontSize: 56,
    fontWeight: '200',
    color: colors.primary,
    letterSpacing: -2,
  },
  percent: {...typography.h3, color: colors.text.tertiary, marginBottom: 10},
  chartCard: {
    backgroundColor: colors.surface,
    borderRadius: borderRadius.xl,
    padding: spacing.base,
    alignItems: 'center',
    marginBottom: spacing.base,
    borderWidth: 1,
    borderColor: colors.border,
  },
  dimensionCard: {
    backgroundColor: colors.surface,
    borderRadius: borderRadius.lg,
    padding: spacing.base,
    marginBottom: spacing.sm,
    borderWidth: 1,
    borderColor: colors.border,
  },
  dimensionHeader: {
    flexDirection: 'row',
    alignItems: 'center',
    marginBottom: spacing.sm,
  },
  dimensionDot: {
    width: 10,
    height: 10,
    borderRadius: 5,
    marginRight: spacing.sm,
  },
  dimensionLabel: {
    ...typography.bodyMedium,
    color: colors.text.primary,
    flex: 1,
  },
  dimensionScore: {
    ...typography.h3,
    fontWeight: '700',
  },
  progressBar: {
    height: 4,
    backgroundColor: colors.background,
    borderRadius: 2,
    overflow: 'hidden',
    marginBottom: spacing.md,
  },
  progressFill: {
    height: '100%',
    borderRadius: 2,
  },
  dimensionNarrative: {
    ...typography.bodySmall,
    color: colors.text.secondary,
    lineHeight: 22,
  },
});
