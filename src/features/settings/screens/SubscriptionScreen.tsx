import React, {useState} from 'react';
import {View, Text, StyleSheet, ScrollView, TouchableOpacity} from 'react-native';
import {useTranslation} from 'react-i18next';
import {Screen} from '../../../shared/components/Screen';
import {Button} from '../../../shared/components/Button';
import {colors, typography, spacing, borderRadius} from '../../../theme';

const FEATURES = [
  {key: 'houses', icon: '🏠'},
  {key: 'compatibility', icon: '💫'},
  {key: 'chaos', icon: '⚡'},
  {key: 'transit', icon: '☍'},
  {key: 'social', icon: '♡'},
];

type PlanType = 'monthly' | 'yearly';

export const SubscriptionScreen: React.FC = () => {
  const {t} = useTranslation();
  const [selectedPlan, setSelectedPlan] = useState<PlanType>('monthly');

  const handleSubscribe = async () => {
    // TODO: Integrate react-native-iap
    // For Apple:
    // const purchase = await RNIap.requestSubscription(selectedPlan === 'monthly' ? 'stellara_premium_monthly' : 'stellara_premium_yearly');
    // await api.post('/subscriptions/apple/verify', {transaction_jws: purchase.transactionReceipt});
  };

  const handleRestore = async () => {
    // TODO: RNIap.getAvailablePurchases()
  };

  return (
    <Screen>
      <ScrollView
        style={styles.container}
        contentContainerStyle={styles.content}
        showsVerticalScrollIndicator={false}>
        {/* Header */}
        <View style={styles.header}>
          <Text style={styles.icon}>✧</Text>
          <Text style={styles.title}>{t('subscription.premium')}</Text>
          <Text style={styles.subtitle}>{t('subscription.upgrade')}</Text>
        </View>

        {/* Features */}
        <View style={styles.featuresCard}>
          {FEATURES.map((feature) => (
            <View key={feature.key} style={styles.featureRow}>
              <Text style={styles.featureIcon}>{feature.icon}</Text>
              <Text style={styles.featureText}>
                {t(`subscription.features.${feature.key}`)}
              </Text>
              <Text style={styles.checkmark}>✓</Text>
            </View>
          ))}
        </View>

        {/* Plan Selection */}
        <View style={styles.plansContainer}>
          <TouchableOpacity
            style={[
              styles.planCard,
              selectedPlan === 'monthly' && styles.planCardSelected,
            ]}
            onPress={() => setSelectedPlan('monthly')}>
            <Text style={styles.planName}>Monthly</Text>
            <Text style={styles.planPrice}>{t('subscription.price_monthly')}</Text>
          </TouchableOpacity>

          <TouchableOpacity
            style={[
              styles.planCard,
              selectedPlan === 'yearly' && styles.planCardSelected,
            ]}
            onPress={() => setSelectedPlan('yearly')}>
            <View style={styles.saveBadge}>
              <Text style={styles.saveText}>SAVE 17%</Text>
            </View>
            <Text style={styles.planName}>Yearly</Text>
            <Text style={styles.planPrice}>{t('subscription.price_yearly')}</Text>
          </TouchableOpacity>
        </View>

        {/* Subscribe Button */}
        <Button
          title={t('subscription.subscribe')}
          onPress={handleSubscribe}
          variant="secondary"
          size="lg"
          style={styles.subscribeButton}
        />

        {/* Restore */}
        <TouchableOpacity onPress={handleRestore} style={styles.restoreButton}>
          <Text style={styles.restoreText}>{t('subscription.restore')}</Text>
        </TouchableOpacity>

        {/* Legal */}
        <Text style={styles.legal}>
          Subscription automatically renews unless cancelled at least 24 hours
          before the end of the current period. Payment will be charged to your
          Apple ID / Google Play account.
        </Text>
      </ScrollView>
    </Screen>
  );
};

const styles = StyleSheet.create({
  container: {flex: 1},
  content: {padding: spacing.base, paddingBottom: spacing['4xl']},
  header: {
    alignItems: 'center',
    marginBottom: spacing['2xl'],
    paddingTop: spacing.xl,
  },
  icon: {
    fontSize: 48,
    color: colors.secondary,
    marginBottom: spacing.md,
  },
  title: {
    ...typography.h1,
    color: colors.primary,
    marginBottom: spacing.sm,
  },
  subtitle: {
    ...typography.body,
    color: colors.text.secondary,
  },
  featuresCard: {
    backgroundColor: colors.surface,
    borderRadius: borderRadius.xl,
    padding: spacing.base,
    marginBottom: spacing.xl,
    borderWidth: 1,
    borderColor: colors.border,
  },
  featureRow: {
    flexDirection: 'row',
    alignItems: 'center',
    paddingVertical: spacing.md,
    borderBottomWidth: 1,
    borderBottomColor: colors.borderLight,
  },
  featureIcon: {
    fontSize: 20,
    marginRight: spacing.md,
    width: 28,
  },
  featureText: {
    ...typography.bodySmall,
    color: colors.text.primary,
    flex: 1,
  },
  checkmark: {
    ...typography.body,
    color: colors.success,
    fontWeight: '700',
  },
  plansContainer: {
    flexDirection: 'row',
    gap: spacing.md,
    marginBottom: spacing.xl,
  },
  planCard: {
    flex: 1,
    backgroundColor: colors.surface,
    borderRadius: borderRadius.lg,
    padding: spacing.base,
    alignItems: 'center',
    borderWidth: 2,
    borderColor: colors.border,
  },
  planCardSelected: {
    borderColor: colors.secondary,
    backgroundColor: '#F8F0FF',
  },
  saveBadge: {
    position: 'absolute',
    top: -10,
    right: -5,
    backgroundColor: colors.success,
    paddingHorizontal: spacing.sm,
    paddingVertical: 2,
    borderRadius: borderRadius.sm,
  },
  saveText: {
    fontSize: 9,
    fontWeight: '800',
    color: '#FFF',
  },
  planName: {
    ...typography.label,
    color: colors.text.secondary,
    marginBottom: spacing.sm,
  },
  planPrice: {
    ...typography.h2,
    color: colors.primary,
  },
  subscribeButton: {
    marginBottom: spacing.md,
  },
  restoreButton: {
    alignItems: 'center',
    paddingVertical: spacing.md,
  },
  restoreText: {
    ...typography.bodySmall,
    color: colors.text.secondary,
    textDecorationLine: 'underline',
  },
  legal: {
    ...typography.caption,
    color: colors.text.tertiary,
    textAlign: 'center',
    lineHeight: 18,
    paddingHorizontal: spacing.base,
    marginTop: spacing.xl,
  },
});
