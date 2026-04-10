import React from 'react';
import {View, Text, StyleSheet} from 'react-native';
import {colors, typography, spacing, borderRadius} from '../../../theme';

interface MoodIndicatorProps {
  mood: string; // e.g., "fiery", "calm", "electric", "grounded", "mystical"
  compact?: boolean;
}

const MOOD_CONFIG: Record<string, {emoji: string; color: string; label: string}> = {
  fiery: {emoji: '🔥', color: '#E53E3E', label: 'Fiery'},
  calm: {emoji: '🌊', color: '#4299E1', label: 'Calm'},
  electric: {emoji: '⚡', color: '#ECC94B', label: 'Electric'},
  grounded: {emoji: '🌿', color: '#48BB78', label: 'Grounded'},
  mystical: {emoji: '✨', color: '#9F7AEA', label: 'Mystical'},
  chaotic: {emoji: '🌀', color: '#ED64A6', label: 'Chaotic'},
  dreamy: {emoji: '🌙', color: '#667EEA', label: 'Dreamy'},
  intense: {emoji: '💫', color: '#DD6B20', label: 'Intense'},
};

export const MoodIndicator: React.FC<MoodIndicatorProps> = ({
  mood,
  compact = false,
}) => {
  const config = MOOD_CONFIG[mood] || MOOD_CONFIG.calm;

  if (compact) {
    return (
      <View style={[styles.compactBadge, {backgroundColor: config.color + '15'}]}>
        <Text style={styles.compactEmoji}>{config.emoji}</Text>
      </View>
    );
  }

  return (
    <View style={[styles.badge, {backgroundColor: config.color + '12', borderColor: config.color + '30'}]}>
      <Text style={styles.emoji}>{config.emoji}</Text>
      <Text style={[styles.label, {color: config.color}]}>{config.label}</Text>
    </View>
  );
};

const styles = StyleSheet.create({
  badge: {
    flexDirection: 'row',
    alignItems: 'center',
    paddingHorizontal: spacing.md,
    paddingVertical: spacing.xs,
    borderRadius: borderRadius.full,
    borderWidth: 1,
    gap: spacing.xs,
  },
  emoji: {
    fontSize: 14,
  },
  label: {
    ...typography.caption,
    fontWeight: '600',
  },
  compactBadge: {
    width: 28,
    height: 28,
    borderRadius: 14,
    alignItems: 'center',
    justifyContent: 'center',
  },
  compactEmoji: {
    fontSize: 14,
  },
});
