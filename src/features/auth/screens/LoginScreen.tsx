import React, {useState} from 'react';
import {View, Text, StyleSheet, Image} from 'react-native';
import {useTranslation} from 'react-i18next';
import {Screen} from '../../../shared/components/Screen';
import {Button} from '../../../shared/components/Button';
import {colors, typography, spacing} from '../../../theme';
import {useAuthStore} from '../../../store/authStore';
import api from '../../../shared/services/api';

export const LoginScreen: React.FC = () => {
  const {t} = useTranslation();
  const setAuth = useAuthStore((s) => s.setAuth);
  const [loading, setLoading] = useState<'google' | 'apple' | null>(null);

  const handleGoogleSignIn = async () => {
    try {
      setLoading('google');
      // TODO: Integrate @react-native-google-signin/google-signin
      // const {idToken} = await GoogleSignin.signIn();
      // const response = await api.post('/auth/google', {id_token: idToken});
      // setAuth(response.data.user, response.data.tokens, response.data.is_new_user);
    } catch (error) {
      console.error('Google sign in failed:', error);
    } finally {
      setLoading(null);
    }
  };

  const handleAppleSignIn = async () => {
    try {
      setLoading('apple');
      // TODO: Integrate @invertase/react-native-apple-authentication
      // const credential = await appleAuth.performRequest({...});
      // const response = await api.post('/auth/apple', {identity_token: credential.identityToken});
      // setAuth(response.data.user, response.data.tokens, response.data.is_new_user);
    } catch (error) {
      console.error('Apple sign in failed:', error);
    } finally {
      setLoading(null);
    }
  };

  return (
    <Screen style={styles.container}>
      <View style={styles.content}>
        <View style={styles.header}>
          <Text style={styles.logo}>✧</Text>
          <Text style={styles.appName}>{t('app_name')}</Text>
          <Text style={styles.subtitle}>{t('auth.subtitle')}</Text>
        </View>

        <View style={styles.cosmicLines}>
          {/* Decorative geometric lines - navy and purple */}
          <View style={styles.line1} />
          <View style={styles.line2} />
          <View style={styles.line3} />
        </View>

        <View style={styles.buttons}>
          <Button
            title={t('auth.google')}
            onPress={handleGoogleSignIn}
            variant="primary"
            size="lg"
            loading={loading === 'google'}
            disabled={loading !== null}
            style={styles.googleButton}
          />
          <Button
            title={t('auth.apple')}
            onPress={handleAppleSignIn}
            variant="outline"
            size="lg"
            loading={loading === 'apple'}
            disabled={loading !== null}
            style={styles.appleButton}
          />
        </View>

        <Text style={styles.terms}>{t('auth.terms')}</Text>
      </View>
    </Screen>
  );
};

const styles = StyleSheet.create({
  container: {
    backgroundColor: colors.background,
  },
  content: {
    flex: 1,
    paddingHorizontal: spacing['2xl'],
    justifyContent: 'center',
  },
  header: {
    alignItems: 'center',
    marginBottom: spacing['4xl'],
  },
  logo: {
    fontSize: 64,
    color: colors.primary,
    marginBottom: spacing.base,
  },
  appName: {
    ...typography.h1,
    color: colors.primary,
    marginBottom: spacing.sm,
    letterSpacing: 2,
  },
  subtitle: {
    ...typography.body,
    color: colors.text.secondary,
  },
  cosmicLines: {
    height: 100,
    marginBottom: spacing['3xl'],
    position: 'relative',
  },
  line1: {
    position: 'absolute',
    top: 20,
    left: '10%',
    right: '30%',
    height: 1,
    backgroundColor: colors.primary,
    opacity: 0.3,
    transform: [{rotate: '-5deg'}],
  },
  line2: {
    position: 'absolute',
    top: 50,
    left: '20%',
    right: '10%',
    height: 1,
    backgroundColor: colors.secondary,
    opacity: 0.3,
    transform: [{rotate: '3deg'}],
  },
  line3: {
    position: 'absolute',
    top: 75,
    left: '5%',
    right: '40%',
    height: 1,
    backgroundColor: colors.primary,
    opacity: 0.2,
  },
  buttons: {
    gap: spacing.md,
  },
  googleButton: {
    marginBottom: spacing.md,
  },
  appleButton: {},
  terms: {
    ...typography.caption,
    color: colors.text.tertiary,
    textAlign: 'center',
    marginTop: spacing['2xl'],
    paddingHorizontal: spacing.base,
  },
});
