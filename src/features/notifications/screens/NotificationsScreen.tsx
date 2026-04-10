import React from 'react';
import {View, Text, StyleSheet, FlatList, TouchableOpacity} from 'react-native';
import {useTranslation} from 'react-i18next';
import {Screen} from '../../../shared/components/Screen';
import {colors, typography, spacing, borderRadius} from '../../../theme';
import {useNotificationStore} from '../../../store/notificationStore';

const NOTIF_ICONS: Record<string, string> = {
  transit_alert: '☍',
  social_alert: '♡',
  daily_message: '☉',
  chaos_mode: '⚡',
  system: '⚙',
};

export const NotificationsScreen: React.FC = () => {
  const {t} = useTranslation();
  const {notifications, markAsRead} = useNotificationStore();

  const renderNotification = ({item}: {item: typeof notifications[0]}) => (
    <TouchableOpacity
      style={[styles.notifCard, !item.is_read && styles.notifUnread]}
      onPress={() => markAsRead(item.id)}>
      <View style={styles.notifIcon}>
        <Text style={styles.notifIconText}>{NOTIF_ICONS[item.type] || '✧'}</Text>
      </View>
      <View style={styles.notifContent}>
        <View style={styles.notifHeader}>
          <Text style={styles.notifType}>
            {t(`notifications.${item.type === 'transit_alert' ? 'transit' : item.type === 'social_alert' ? 'social' : item.type === 'daily_message' ? 'daily' : 'chaos'}`)}
          </Text>
          {item.is_premium && (
            <View style={styles.premiumBadge}>
              <Text style={styles.premiumText}>PRO</Text>
            </View>
          )}
        </View>
        <Text style={styles.notifTitle}>{item.title}</Text>
        <Text style={styles.notifBody} numberOfLines={3}>{item.body}</Text>
        <Text style={styles.notifTime}>
          {new Date(item.created_at).toLocaleDateString()}
        </Text>
      </View>
    </TouchableOpacity>
  );

  return (
    <Screen>
      <View style={styles.container}>
        <Text style={styles.title}>{t('notifications.title')}</Text>

        {notifications.length === 0 ? (
          <View style={styles.emptyState}>
            <Text style={styles.emptyIcon}>✧</Text>
            <Text style={styles.emptyText}>{t('notifications.empty')}</Text>
          </View>
        ) : (
          <FlatList
            data={notifications}
            renderItem={renderNotification}
            keyExtractor={(item) => item.id}
            contentContainerStyle={styles.listContent}
            showsVerticalScrollIndicator={false}
          />
        )}
      </View>
    </Screen>
  );
};

const styles = StyleSheet.create({
  container: {
    flex: 1,
    paddingHorizontal: spacing.base,
  },
  title: {
    ...typography.h1,
    color: colors.primary,
    paddingVertical: spacing.base,
  },
  listContent: {
    paddingBottom: spacing['4xl'],
  },
  notifCard: {
    flexDirection: 'row',
    backgroundColor: colors.surface,
    borderRadius: borderRadius.lg,
    padding: spacing.base,
    marginBottom: spacing.sm,
    borderWidth: 1,
    borderColor: colors.border,
  },
  notifUnread: {
    borderLeftWidth: 3,
    borderLeftColor: colors.accent,
  },
  notifIcon: {
    width: 40,
    height: 40,
    borderRadius: 20,
    backgroundColor: colors.background,
    alignItems: 'center',
    justifyContent: 'center',
    marginRight: spacing.md,
  },
  notifIconText: {
    fontSize: 18,
    color: colors.secondary,
  },
  notifContent: {
    flex: 1,
  },
  notifHeader: {
    flexDirection: 'row',
    alignItems: 'center',
    marginBottom: spacing.xs,
  },
  notifType: {
    ...typography.caption,
    color: colors.text.tertiary,
    textTransform: 'uppercase',
  },
  premiumBadge: {
    backgroundColor: colors.secondary,
    paddingHorizontal: spacing.sm,
    paddingVertical: 1,
    borderRadius: borderRadius.sm,
    marginLeft: spacing.sm,
  },
  premiumText: {
    fontSize: 9,
    fontWeight: '700',
    color: colors.text.inverse,
  },
  notifTitle: {
    ...typography.bodyMedium,
    color: colors.text.primary,
    marginBottom: spacing.xs,
  },
  notifBody: {
    ...typography.bodySmall,
    color: colors.text.secondary,
    lineHeight: 20,
  },
  notifTime: {
    ...typography.caption,
    color: colors.text.tertiary,
    marginTop: spacing.sm,
  },
  emptyState: {
    flex: 1,
    alignItems: 'center',
    justifyContent: 'center',
  },
  emptyIcon: {
    fontSize: 48,
    color: colors.text.tertiary,
    marginBottom: spacing.base,
  },
  emptyText: {
    ...typography.body,
    color: colors.text.secondary,
  },
});
