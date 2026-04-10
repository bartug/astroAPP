import React from 'react';
import {View, Text, StyleSheet, TouchableOpacity} from 'react-native';
import {colors, typography, spacing, borderRadius} from '../../../theme';

interface HouseCardProps {
  number: number;
  sign: string;
  signSymbol: string;
  title: string; // e.g., "Self", "Money", "Communication"
  isPremium?: boolean;
  isLocked?: boolean;
  onPress?: () => void;
}

const HOUSE_TITLES: Record<number, string> = {
  1: 'Self',
  2: 'Money',
  3: 'Communication',
  4: 'Home',
  5: 'Creativity',
  6: 'Health',
  7: 'Partnership',
  8: 'Transformation',
  9: 'Philosophy',
  10: 'Career',
  11: 'Community',
  12: 'Subconscious',
};

export const HouseCard: React.FC<HouseCardProps> = ({
  number,
  sign,
  signSymbol,
  isPremium = false,
  isLocked = false,
  onPress,
}) => {
  const title = HOUSE_TITLES[number] || '';

  return (
    <TouchableOpacity
      style={[styles.card, isLocked && styles.cardLocked]}
      onPress={onPress}
      activeOpacity={0.7}
      disabled={isLocked}>
      <Text style={styles.houseNumber}>{number}</Text>
      <Text style={styles.signSymbol}>{signSymbol}</Text>
      <Text style={styles.signName} numberOfLines={1}>
        {sign}
      </Text>
      <Text style={styles.houseTitle} numberOfLines={1}>
        {title}
      </Text>
      {isLocked && <Text style={styles.lockIcon}>🔒</Text>}
      {isPremium && !isLocked && (
        <View style={styles.premiumDot} />
      )}
    </TouchableOpacity>
  );
};

const styles = StyleSheet.create({
  card: {
    backgroundColor: colors.surface,
    borderRadius: borderRadius.lg,
    padding: spacing.sm,
    alignItems: 'center',
    justifyContent: 'center',
    borderWidth: 1,
    borderColor: colors.border,
    aspectRatio: 1,
  },
  cardLocked: {
    opacity: 0.5,
    backgroundColor: colors.background,
  },
  houseNumber: {
    ...typography.caption,
    color: colors.text.tertiary,
    fontWeight: '700',
    fontSize: 9,
  },
  signSymbol: {
    fontSize: 20,
    marginVertical: 2,
  },
  signName: {
    ...typography.caption,
    color: colors.text.primary,
    fontWeight: '600',
    fontSize: 9,
  },
  houseTitle: {
    ...typography.caption,
    color: colors.text.tertiary,
    fontSize: 8,
    marginTop: 1,
  },
  lockIcon: {
    position: 'absolute',
    top: 4,
    right: 4,
    fontSize: 8,
  },
  premiumDot: {
    position: 'absolute',
    top: 4,
    right: 4,
    width: 5,
    height: 5,
    borderRadius: 2.5,
    backgroundColor: colors.secondary,
  },
});
