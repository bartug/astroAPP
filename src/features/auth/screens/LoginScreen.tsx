import React from 'react';
import {View, Text, StyleSheet, Alert, Platform} from 'react-native';
import {useTranslation} from 'react-i18next';
// TODO: Install native packages when ready for production
// import {GoogleSignin} from '@react-native-google-signin/google-signin';
// import appleAuth from '@invertase/react-native-apple-authentication';
import {Screen} from '../../../shared/components/Screen';
import {Button} from '../../../shared/components/Button';
import {colors, typography, spacing} from '../../../theme';
import {useGoogleSignIn, useAppleSignIn} from '../hooks/useAuth';

export const LoginScreen: React.FC = () => {
  const {t} = useTranslation();
  const googleSignIn = useGoogleSignIn();
  const appleSignIn = useAppleSignIn();

  const isLoading = googleSignIn.isPending || appleSignIn.isPending;

  const handleGoogleSignIn = async () => {
    try {
      // TODO: Replace with real GoogleSignin.signIn() when native SDK is configured
      // const response = await GoogleSignin.signIn();
      // const idToken = response.data?.idToken;
      const idToken = 'dev-mock-google-token';

      googleSignIn.mutate(idToken, {
        onError: (error: Error) => {
          Alert.alert(
            t('auth.error_title', 'Sign In Failed'),
            error.message || t('auth.google_error', 'Google sign in failed. Please try again.'),
          );
        },
      });
    } catch (error: unknown) {
      const err = error as Error & {code?: string};
      if (err.code === 'SIGN_IN_CANCELLED' || err.code === '12501') {
        return;
      }
      console.error('Google sign in failed:', error);
      Alert.alert(
        t('auth.error_title', 'Sign In Failed'),
        err.message || t('auth.google_error', 'Google sign in failed. Please try again.'),
      );
    }
  };

  const handleAppleSignIn = async () => {
    try {
      // TODO: Replace with real appleAuth.performRequest() when native SDK is configured
      // const appleAuthRequestResponse = await appleAuth.performRequest({...});
      const identityToken = 'dev-mock-apple-token';

      appleSignIn.mutate(
        {
          identityToken,
          authorizationCode: undefined,
          fullName: undefined,
        },
        {
          onError: (error: Error) => {
            Alert.alert(
              t('auth.error_title', 'Sign In Failed'),
              error.message || t('auth.apple_error', 'Apple sign in failed. Please try again.'),
            );
          },
        },
      );
    } catch (error: unknown) {
      const err = error as Error & {code?: string};
      if (err.code === 'ERR_REQUEST_CANCELED' || err.code === '1001') {
        return;
      }
      console.error('Apple sign in failed:', error);
      Alert.alert(
        t('auth.error_title', 'Sign In Failed'),
        err.message || t('auth.apple_error', 'Apple sign in failed. Please try again.'),
      );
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
            loading={googleSignIn.isPending}
            disabled={isLoading}
            style={styles.googleButton}
          />
          {Platform.OS === 'ios' && (
            <Button
              title={t('auth.apple')}
              onPress={handleAppleSignIn}
              variant="outline"
              size="lg"
              loading={appleSignIn.isPending}
              disabled={isLoading}
              style={styles.appleButton}
            />
          )}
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
