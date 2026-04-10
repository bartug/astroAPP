import React, {useState} from 'react';
import {View, Text, StyleSheet, TouchableOpacity} from 'react-native';
import {useTranslation} from 'react-i18next';
import {useNavigation} from '@react-navigation/native';
import {NativeStackNavigationProp} from '@react-navigation/native-stack';
import {Screen} from '../../../shared/components/Screen';
import {Button} from '../../../shared/components/Button';
import {colors, typography, spacing} from '../../../theme';
import {OnboardingStackParamList} from '../../../app/navigation/types';
import {TimePickerWheel} from '../components/DateWheel';
import {useChartStore} from '../../../store/chartStore';

type NavigationProp = NativeStackNavigationProp<OnboardingStackParamList, 'BirthTime'>;

export const BirthTimeScreen: React.FC = () => {
  const {t} = useTranslation();
  const navigation = useNavigation<NavigationProp>();
  const [timeKnown, setTimeKnown] = useState(true);
  const [hour, setHour] = useState(12);
  const [minute, setMinute] = useState(0);

  const handleNext = () => {
    const timeStr = `${String(hour).padStart(2, '0')}:${String(minute).padStart(2, '0')}`;
    useChartStore.setState({birthTime: timeStr, birthTimeKnown: true});
    navigation.navigate('BirthLocation');
  };

  const handleSkip = () => {
    setTimeKnown(false);
    useChartStore.setState({birthTime: '12:00', birthTimeKnown: false});
    navigation.navigate('BirthLocation');
  };

  return (
    <Screen style={styles.container}>
      <View style={styles.content}>
        <View style={styles.header}>
          <Text style={styles.stepIndicator}>2 / 3</Text>
          <Text style={styles.title}>{t('onboarding.birth_time')}</Text>
        </View>

        <View style={styles.timePickerContainer}>
          <TimePickerWheel
            hour={hour}
            minute={minute}
            onTimeChange={(h, m) => {
              setHour(h);
              setMinute(m);
            }}
          />
          <Text style={styles.timeDisplay}>
            {String(hour).padStart(2, '0')}:{String(minute).padStart(2, '0')}
          </Text>
        </View>

        <View style={styles.footer}>
          <Button
            title={t('onboarding.continue')}
            onPress={handleNext}
            variant="primary"
            size="lg"
          />
          <TouchableOpacity onPress={handleSkip} style={styles.skipButton}>
            <Text style={styles.skipText}>{t('onboarding.birth_time_skip')}</Text>
          </TouchableOpacity>
        </View>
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
    paddingTop: spacing['3xl'],
  },
  header: {
    marginBottom: spacing['4xl'],
  },
  stepIndicator: {
    ...typography.caption,
    color: colors.secondary,
    marginBottom: spacing.sm,
  },
  title: {
    ...typography.h1,
    color: colors.text.primary,
  },
  timePickerContainer: {
    flex: 1,
    alignItems: 'center',
    justifyContent: 'center',
  },
  timeDisplay: {
    fontSize: 56,
    fontWeight: '300',
    color: colors.primary,
    letterSpacing: 4,
  },
  footer: {
    paddingBottom: spacing['2xl'],
  },
  skipButton: {
    alignItems: 'center',
    paddingVertical: spacing.base,
  },
  skipText: {
    ...typography.bodySmall,
    color: colors.text.secondary,
    textDecorationLine: 'underline',
  },
});
