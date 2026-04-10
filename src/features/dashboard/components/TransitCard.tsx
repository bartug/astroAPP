import React from 'react';
import {View, Text, StyleSheet} from 'react-native';
import {colors, typography, spacing, borderRadius} from '../../../theme';

interface TransitCardProps {
  planet: string;
  planetSymbol: string;
  aspect: string; // "conjunction", "opposition", "trine", "square", "sextile"
  natalPlanet: string;
  natalSymbol: string;
  description: string;
  isExact?: boolean;
  isPremium?: boolean;
}

const ASPECT_SYMBOLS: Record<string, {symbol: string; color: string}> = {
  conjunction: {symbol: '☌', color: '#9F7AEA'},
  opposition: {symbol: '☍', color: '#E53E3E'},
  trine: {symbol: '△', color: '#48BB78'},
  square: {symbol: '□', color: '#ED8936'},
  sextile: {symbol: '⚹', color: '#4299E1'},
};

export const TransitCard: React.FC<TransitCardProps> = ({
  planet,
  planetSymbol,
  aspect,
  natalPlanet,
  natalSymbol,
  description,
  isExact = false,
  isPremium = false,
}) => {
  const aspectConfig = ASPECT_SYMBOLS[aspect] || ASPECT_SYMBOLS.conjunction;

  return (
    <View style={[styles.card, isExact && styles.cardExact]}>
      <View style={styles.header}>
        {/* Transit planet → aspect → natal planet */}
        <View style={styles.transitRow}>
          <Text style={styles.planetSymbol}>{planetSymbol}</Text>
          <Text style={[styles.aspectSymbol, {color: aspectConfig.color}]}>
            {aspectConfig.symbol}
          </Text>
          <Text style={styles.planetSymbol}>{natalSymbol}</Text>
        </View>
        {isExact && (
          <View style={styles.exactBadge}>
            <Text style={styles.exactText}>EXACT</Text>
          </View>
        )}
        {isPremium && (
          <View style={styles.premiumBadge}>
            <Text style={styles.premiumText}>✧</Text>
          </View>
        )}
      </View>

      <Text style={styles.transitLabel}>
        {planet} {aspectConfig.symbol} {natalPlanet}
      </Text>

      <Text style={styles.description} numberOfLines={2}>
        {description}
      </Text>
    </View>
  );
};

const styles = StyleSheet.create({
  card: {
    backgroundColor: colors.surface,
    borderRadius: borderRadius.lg,
    padding: spacing.md,
    marginBottom: spacing.sm,
    borderWidth: 1,
    borderColor: colors.border,
  },
  cardExact: {
    borderColor: colors.secondary + '60',
    borderWidth: 1.5,
  },
  header: {
    flexDirection: 'row',
    alignItems: 'center',
    marginBottom: spacing.sm,
  },
  transitRow: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: spacing.sm,
    flex: 1,
  },
  planetSymbol: {
    fontSize: 18,
    color: colors.primary,
  },
  aspectSymbol: {
    fontSize: 16,
    fontWeight: '700',
  },
  exactBadge: {
    backgroundColor: colors.secondary + '15',
    paddingHorizontal: spacing.sm,
    paddingVertical: 2,
    borderRadius: borderRadius.sm,
    marginLeft: spacing.sm,
  },
  exactText: {
    fontSize: 8,
    fontWeight: '800',
    color: colors.secondary,
    letterSpacing: 1,
  },
  premiumBadge: {
    marginLeft: spacing.xs,
  },
  premiumText: {
    fontSize: 14,
    color: colors.secondary,
  },
  transitLabel: {
    ...typography.bodySmall,
    color: colors.text.secondary,
    fontWeight: '600',
    marginBottom: spacing.xs,
  },
  description: {
    ...typography.caption,
    color: colors.text.tertiary,
    lineHeight: 18,
  },
});
