import React from 'react';
import {View, Text, StyleSheet, TouchableOpacity} from 'react-native';
import {Button} from '../../../shared/components/Button';
import {colors, typography, spacing, borderRadius} from '../../../theme';
import type {FriendWithUser} from '../../../shared/types/api';

interface FriendRequestCardProps {
  request: FriendWithUser;
  onAccept: (id: string) => void;
  onReject: (id: string) => void;
  loading?: boolean;
}

export const FriendRequestCard: React.FC<FriendRequestCardProps> = ({
  request,
  onAccept,
  onReject,
  loading,
}) => {
  return (
    <View style={styles.card}>
      <View style={styles.avatar}>
        <Text style={styles.avatarText}>
          {request.user.display_name.charAt(0).toUpperCase()}
        </Text>
      </View>
      <View style={styles.info}>
        <Text style={styles.name}>{request.user.display_name}</Text>
        <Text style={styles.subtitle}>Wants to sync with you</Text>
      </View>
      <View style={styles.actions}>
        <Button
          title="✓"
          onPress={() => onAccept(request.id)}
          variant="primary"
          size="sm"
          style={styles.acceptBtn}
          loading={loading}
        />
        <TouchableOpacity
          onPress={() => onReject(request.id)}
          style={styles.rejectBtn}>
          <Text style={styles.rejectText}>✕</Text>
        </TouchableOpacity>
      </View>
    </View>
  );
};

const styles = StyleSheet.create({
  card: {
    flexDirection: 'row',
    alignItems: 'center',
    backgroundColor: '#FFFBF0',
    borderRadius: borderRadius.lg,
    padding: spacing.md,
    marginBottom: spacing.sm,
    borderWidth: 1,
    borderColor: '#F0E6D0',
  },
  avatar: {
    width: 40,
    height: 40,
    borderRadius: 20,
    backgroundColor: colors.secondary,
    alignItems: 'center',
    justifyContent: 'center',
    marginRight: spacing.md,
  },
  avatarText: {
    ...typography.bodyMedium,
    color: colors.text.inverse,
    fontWeight: '700',
  },
  info: {
    flex: 1,
  },
  name: {
    ...typography.bodyMedium,
    color: colors.text.primary,
  },
  subtitle: {
    ...typography.caption,
    color: colors.text.tertiary,
  },
  actions: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: spacing.xs,
  },
  acceptBtn: {
    minWidth: 36,
    paddingHorizontal: spacing.sm,
  },
  rejectBtn: {
    width: 36,
    height: 36,
    borderRadius: 18,
    backgroundColor: colors.background,
    alignItems: 'center',
    justifyContent: 'center',
    borderWidth: 1,
    borderColor: colors.border,
  },
  rejectText: {
    fontSize: 14,
    color: colors.text.tertiary,
  },
});
