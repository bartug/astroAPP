import React from 'react';
import {View, Text, StyleSheet, TouchableOpacity, FlatList} from 'react-native';
import {useTranslation} from 'react-i18next';
import {Screen} from '../../../shared/components/Screen';
import {colors, typography, spacing, borderRadius} from '../../../theme';
import {supportedLocales, setLocale} from '../../../i18n';
import appStorage, {StorageKeys} from '../../../shared/services/storage';

export const LanguageScreen: React.FC = () => {
  const {t, i18n} = useTranslation();
  const currentLocale = i18n.language;

  const handleSelectLocale = (code: string) => {
    setLocale(code);
    appStorage.setString(StorageKeys.LOCALE, code);
  };

  const renderLocale = ({item}: {item: typeof supportedLocales[0]}) => {
    const isSelected = currentLocale === item.code;
    return (
      <TouchableOpacity
        style={[styles.localeRow, isSelected && styles.localeRowSelected]}
        onPress={() => handleSelectLocale(item.code)}
        activeOpacity={0.7}>
        <View style={styles.localeInfo}>
          <Text style={[styles.localeName, isSelected && styles.localeNameSelected]}>
            {item.nativeName}
          </Text>
          <Text style={styles.localeNameEn}>{item.name}</Text>
        </View>
        {isSelected && <Text style={styles.checkmark}>✓</Text>}
        {'rtl' in item && item.rtl && (
          <View style={styles.rtlBadge}>
            <Text style={styles.rtlText}>RTL</Text>
          </View>
        )}
      </TouchableOpacity>
    );
  };

  return (
    <Screen>
      <View style={styles.container}>
        <Text style={styles.title}>{t('settings.language')}</Text>
        <Text style={styles.subtitle}>
          Choose your preferred language. The app will restart to apply RTL
          languages.
        </Text>
        <FlatList
          data={supportedLocales}
          renderItem={renderLocale}
          keyExtractor={(item) => item.code}
          contentContainerStyle={styles.listContent}
          showsVerticalScrollIndicator={false}
        />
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
    paddingTop: spacing.base,
    marginBottom: spacing.sm,
  },
  subtitle: {
    ...typography.bodySmall,
    color: colors.text.tertiary,
    marginBottom: spacing.xl,
  },
  listContent: {
    paddingBottom: spacing['4xl'],
  },
  localeRow: {
    flexDirection: 'row',
    alignItems: 'center',
    backgroundColor: colors.surface,
    borderRadius: borderRadius.lg,
    padding: spacing.base,
    marginBottom: spacing.sm,
    borderWidth: 1,
    borderColor: colors.border,
  },
  localeRowSelected: {
    borderColor: colors.primary,
    backgroundColor: '#F0F0FF',
  },
  localeInfo: {
    flex: 1,
  },
  localeName: {
    ...typography.bodyMedium,
    color: colors.text.primary,
  },
  localeNameSelected: {
    color: colors.primary,
    fontWeight: '700',
  },
  localeNameEn: {
    ...typography.caption,
    color: colors.text.tertiary,
    marginTop: 2,
  },
  checkmark: {
    ...typography.h3,
    color: colors.primary,
    fontWeight: '700',
    marginLeft: spacing.md,
  },
  rtlBadge: {
    backgroundColor: colors.secondary + '15',
    paddingHorizontal: spacing.sm,
    paddingVertical: 2,
    borderRadius: borderRadius.sm,
    marginLeft: spacing.sm,
  },
  rtlText: {
    ...typography.caption,
    color: colors.secondary,
    fontWeight: '700',
    fontSize: 9,
  },
});
