import React from 'react';
import {View, Text, StyleSheet, ScrollView, Switch, ActivityIndicator} from 'react-native';
import {useTranslation} from 'react-i18next';
import {Screen} from '../../../shared/components/Screen';
import {colors, typography, spacing, borderRadius} from '../../../theme';
import {
  useNotificationPreferences,
  useUpdateNotificationPreferences,
} from '../../notifications/hooks/useNotifications';
import {PremiumGate} from '../../../shared/components/PremiumGate';
import {useAuthStore} from '../../../store/authStore';

export const NotificationPrefsScreen: React.FC = () => {
  const {t} = useTranslation();
  const {data: prefs, isLoading} = useNotificationPreferences();
  const updatePrefs = useUpdateNotificationPreferences();
  const tier = useAuthStore((s) => s.tokens) ? 'premium' : 'free';

  const handleToggle = (key: string, value: boolean) => {
    updatePrefs.mutate({[key]: value});
  };

  if (isLoading) {
    return (
      <Screen style={styles.centered}>
        <ActivityIndicator size="large" color={colors.primary} />
      </Screen>
    );
  }

  const notifSettings = [
    {
      key: 'daily_horoscope',
      title: t('notifications.daily'),
      subtitle: 'Receive your daily horoscope at 7:00 AM local time',
      icon: '☉',
      premium: false,
    },
    {
      key: 'transit_alerts',
      title: t('notifications.transit'),
      subtitle: 'Get notified when major transits affect your chart',
      icon: '☍',
      premium: true,
    },
    {
      key: 'social_alerts',
      title: t('notifications.social'),
      subtitle: "Know when friends' transits change",
      icon: '♡',
      premium: true,
    },
    {
      key: 'chaos_mode',
      title: t('notifications.chaos'),
      subtitle: 'Receive brutally honest horoscopes at random times',
      icon: '⚡',
      premium: true,
    },
  ];

  return (
    <Screen>
      <ScrollView
        style={styles.container}
        contentContainerStyle={styles.content}
        showsVerticalScrollIndicator={false}>
        <Text style={styles.title}>{t('settings.notifications')}</Text>

        {notifSettings.map((setting) => (
          <View key={setting.key} style={styles.settingCard}>
            {setting.premium && tier !== 'premium' ? (
              <PremiumGate isPremium={false} onUpgrade={() => {}}>
                <View style={styles.settingRow}>
                  <Text style={styles.settingIcon}>{setting.icon}</Text>
                  <View style={styles.settingInfo}>
                    <Text style={styles.settingTitle}>{setting.title}</Text>
                    <Text style={styles.settingSubtitle}>{setting.subtitle}</Text>
                  </View>
                  <Switch
                    value={false}
                    disabled
                    trackColor={{false: colors.border, true: colors.primary}}
                    thumbColor={colors.surface}
                  />
                </View>
              </PremiumGate>
            ) : (
              <View style={styles.settingRow}>
                <Text style={styles.settingIcon}>{setting.icon}</Text>
                <View style={styles.settingInfo}>
                  <Text style={styles.settingTitle}>{setting.title}</Text>
                  <Text style={styles.settingSubtitle}>{setting.subtitle}</Text>
                </View>
                <Switch
                  value={prefs?.[setting.key as keyof typeof prefs] as boolean ?? true}
                  onValueChange={(val) => handleToggle(setting.key, val)}
                  trackColor={{false: colors.border, true: colors.primary}}
                  thumbColor={colors.surface}
                />
              </View>
            )}
          </View>
        ))}

        {/* Quiet Hours */}
        <View style={styles.quietHoursCard}>
          <Text style={styles.quietTitle}>Quiet Hours</Text>
          <Text style={styles.quietSubtitle}>
            No notifications between these hours
          </Text>
          <View style={styles.quietTimeRow}>
            <View style={styles.timeBox}>
              <Text style={styles.timeLabel}>From</Text>
              <Text style={styles.timeValue}>
                {prefs?.quiet_hours_start || '22:00'}
              </Text>
            </View>
            <Text style={styles.timeSeparator}>→</Text>
            <View style={styles.timeBox}>
              <Text style={styles.timeLabel}>To</Text>
              <Text style={styles.timeValue}>
                {prefs?.quiet_hours_end || '07:00'}
              </Text>
            </View>
          </View>
        </View>
      </ScrollView>
    </Screen>
  );
};

const styles = StyleSheet.create({
  container: {flex: 1},
  content: {padding: spacing.base, paddingBottom: spacing['4xl']},
  centered: {flex: 1, alignItems: 'center', justifyContent: 'center'},
  title: {
    ...typography.h1,
    color: colors.primary,
    marginBottom: spacing.xl,
  },
  settingCard: {
    backgroundColor: colors.surface,
    borderRadius: borderRadius.lg,
    marginBottom: spacing.sm,
    borderWidth: 1,
    borderColor: colors.border,
    overflow: 'hidden',
  },
  settingRow: {
    flexDirection: 'row',
    alignItems: 'center',
    padding: spacing.base,
  },
  settingIcon: {
    fontSize: 22,
    marginRight: spacing.md,
    width: 30,
    textAlign: 'center',
  },
  settingInfo: {
    flex: 1,
    marginRight: spacing.md,
  },
  settingTitle: {
    ...typography.bodyMedium,
    color: colors.text.primary,
  },
  settingSubtitle: {
    ...typography.caption,
    color: colors.text.tertiary,
    marginTop: 2,
  },
  quietHoursCard: {
    backgroundColor: colors.surface,
    borderRadius: borderRadius.lg,
    padding: spacing.base,
    marginTop: spacing.xl,
    borderWidth: 1,
    borderColor: colors.border,
  },
  quietTitle: {
    ...typography.bodyMedium,
    color: colors.text.primary,
    marginBottom: spacing.xs,
  },
  quietSubtitle: {
    ...typography.caption,
    color: colors.text.tertiary,
    marginBottom: spacing.base,
  },
  quietTimeRow: {
    flexDirection: 'row',
    alignItems: 'center',
    justifyContent: 'center',
    gap: spacing.base,
  },
  timeBox: {
    backgroundColor: colors.background,
    borderRadius: borderRadius.md,
    paddingHorizontal: spacing.xl,
    paddingVertical: spacing.md,
    alignItems: 'center',
    borderWidth: 1,
    borderColor: colors.border,
  },
  timeLabel: {
    ...typography.caption,
    color: colors.text.tertiary,
    marginBottom: spacing.xs,
  },
  timeValue: {
    ...typography.h3,
    color: colors.primary,
  },
  timeSeparator: {
    ...typography.h3,
    color: colors.text.tertiary,
  },
});
