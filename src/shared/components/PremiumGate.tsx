import React from 'react';
import {View, Text, StyleSheet} from 'react-native';
import {useTranslation} from 'react-i18next';
import {colors, typography, spacing, borderRadius} from '../../theme';
import {Button} from './Button';

interface PremiumGateProps {
  children: React.ReactNode;
  isPremium: boolean;
  onUpgrade: () => void;
}

export const PremiumGate: React.FC<PremiumGateProps> = ({
  children,
  isPremium,
  onUpgrade,
}) => {
  const {t} = useTranslation();

  if (isPremium) {
    return <>{children}</>;
  }

  return (
    <View style={styles.container}>
      <View style={styles.blurOverlay}>
        <View style={styles.lockContainer}>
          <Text style={styles.lockIcon}>✧</Text>
          <Text style={styles.title}>{t('subscription.premium')}</Text>
          <Text style={styles.subtitle}>{t('dashboard.premium_unlock')}</Text>
          <Button
            title={t('subscription.upgrade')}
            onPress={onUpgrade}
            variant="secondary"
            size="sm"
            style={styles.button}
          />
        </View>
      </View>
    </View>
  );
};

const styles = StyleSheet.create({
  container: {
    position: 'relative',
    overflow: 'hidden',
    borderRadius: borderRadius.lg,
  },
  blurOverlay: {
    backgroundColor: colors.overlayLight,
    alignItems: 'center',
    justifyContent: 'center',
    padding: spacing['2xl'],
    minHeight: 160,
  },
  lockContainer: {
    alignItems: 'center',
  },
  lockIcon: {
    fontSize: 32,
    color: colors.secondary,
    marginBottom: spacing.sm,
  },
  title: {
    ...typography.h4,
    color: colors.primary,
    marginBottom: spacing.xs,
  },
  subtitle: {
    ...typography.bodySmall,
    color: colors.text.secondary,
    textAlign: 'center',
    marginBottom: spacing.base,
  },
  button: {
    minWidth: 160,
  },
});
