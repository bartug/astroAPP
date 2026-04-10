import React from 'react';
import {View, Text, StyleSheet, ScrollView, TouchableOpacity, Alert} from 'react-native';
import {useTranslation} from 'react-i18next';
import {useNavigation} from '@react-navigation/native';
import {Screen} from '../../../shared/components/Screen';
import {colors, typography, spacing, borderRadius} from '../../../theme';
import {useAuthStore} from '../../../store/authStore';
import api from '../../../shared/services/api';

export const SettingsScreen: React.FC = () => {
  const {t} = useTranslation();
  const navigation = useNavigation<any>();
  const {user, logout} = useAuthStore();

  const handleLogout = async () => {
    try {
      const {tokens} = useAuthStore.getState();
      await api.post('/auth/logout', {refresh_token: tokens?.refresh_token});
    } catch {}
    logout();
  };

  const handleDeleteAccount = () => {
    Alert.alert(
      t('settings.delete_account'),
      t('settings.delete_confirm'),
      [
        {text: t('common.cancel'), style: 'cancel'},
        {
          text: t('settings.delete_account'),
          style: 'destructive',
          onPress: async () => {
            try {
              await api.delete('/auth/account');
              logout();
            } catch (error) {
              console.error('Delete account failed:', error);
            }
          },
        },
      ],
    );
  };

  const SettingsItem: React.FC<{
    label: string;
    value?: string;
    onPress?: () => void;
    destructive?: boolean;
  }> = ({label, value, onPress, destructive}) => (
    <TouchableOpacity
      style={styles.settingsItem}
      onPress={onPress}
      disabled={!onPress}>
      <Text style={[styles.settingsLabel, destructive && styles.destructive]}>
        {label}
      </Text>
      {value && <Text style={styles.settingsValue}>{value}</Text>}
    </TouchableOpacity>
  );

  return (
    <Screen>
      <ScrollView style={styles.container} contentContainerStyle={styles.content}>
        <Text style={styles.title}>{t('settings.title')}</Text>

        {/* Profile */}
        <View style={styles.profileCard}>
          <View style={styles.profileAvatar}>
            <Text style={styles.profileAvatarText}>
              {user?.display_name?.charAt(0)?.toUpperCase() || '?'}
            </Text>
          </View>
          <View>
            <Text style={styles.profileName}>{user?.display_name}</Text>
            <Text style={styles.profileEmail}>{user?.email}</Text>
          </View>
        </View>

        {/* Settings Groups */}
        <View style={styles.section}>
          <SettingsItem
            label={t('settings.subscription')}
            value="Free"
            onPress={() => navigation.navigate('Subscription')}
          />
          <SettingsItem
            label={t('settings.language')}
            value={user?.locale?.toUpperCase() || 'EN'}
            onPress={() => navigation.navigate('LanguageSelect')}
          />
          <SettingsItem
            label={t('settings.notifications')}
            onPress={() => navigation.navigate('NotificationPrefs')}
          />
        </View>

        <View style={styles.section}>
          <SettingsItem label={t('settings.about')} onPress={() => {}} />
          <SettingsItem label={t('settings.privacy')} onPress={() => {}} />
          <SettingsItem label={t('settings.terms')} onPress={() => {}} />
        </View>

        <View style={styles.section}>
          <SettingsItem label={t('settings.logout')} onPress={handleLogout} />
          <SettingsItem
            label={t('settings.delete_account')}
            onPress={handleDeleteAccount}
            destructive
          />
        </View>

        <Text style={styles.version}>Stellara v1.0.0</Text>
      </ScrollView>
    </Screen>
  );
};

const styles = StyleSheet.create({
  container: {
    flex: 1,
  },
  content: {
    padding: spacing.base,
    paddingBottom: spacing['4xl'],
  },
  title: {
    ...typography.h1,
    color: colors.primary,
    marginBottom: spacing.xl,
  },
  profileCard: {
    flexDirection: 'row',
    alignItems: 'center',
    backgroundColor: colors.surface,
    borderRadius: borderRadius.xl,
    padding: spacing.base,
    marginBottom: spacing.xl,
    borderWidth: 1,
    borderColor: colors.border,
  },
  profileAvatar: {
    width: 56,
    height: 56,
    borderRadius: 28,
    backgroundColor: colors.primary,
    alignItems: 'center',
    justifyContent: 'center',
    marginRight: spacing.base,
  },
  profileAvatarText: {
    ...typography.h2,
    color: colors.text.inverse,
  },
  profileName: {
    ...typography.bodyMedium,
    color: colors.text.primary,
  },
  profileEmail: {
    ...typography.bodySmall,
    color: colors.text.secondary,
  },
  section: {
    backgroundColor: colors.surface,
    borderRadius: borderRadius.lg,
    marginBottom: spacing.base,
    borderWidth: 1,
    borderColor: colors.border,
    overflow: 'hidden',
  },
  settingsItem: {
    flexDirection: 'row',
    justifyContent: 'space-between',
    alignItems: 'center',
    paddingVertical: spacing.md,
    paddingHorizontal: spacing.base,
    borderBottomWidth: 1,
    borderBottomColor: colors.borderLight,
  },
  settingsLabel: {
    ...typography.body,
    color: colors.text.primary,
  },
  settingsValue: {
    ...typography.bodySmall,
    color: colors.text.secondary,
  },
  destructive: {
    color: colors.error,
  },
  version: {
    ...typography.caption,
    color: colors.text.tertiary,
    textAlign: 'center',
    marginTop: spacing.xl,
  },
});
