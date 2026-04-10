import React, {useState} from 'react';
import {View, Text, StyleSheet} from 'react-native';
import {useTranslation} from 'react-i18next';
import {useNavigation} from '@react-navigation/native';
import {NativeStackNavigationProp} from '@react-navigation/native-stack';
import {Screen} from '../../../shared/components/Screen';
import {Button} from '../../../shared/components/Button';
import {DatePickerWheel} from '../components/DateWheel';
import {colors, typography, spacing} from '../../../theme';
import {OnboardingStackParamList} from '../../../app/navigation/types';
import {useChartStore} from '../../../store/chartStore';

type NavigationProp = NativeStackNavigationProp<OnboardingStackParamList, 'BirthDate'>;

export const BirthDateScreen: React.FC = () => {
  const {t} = useTranslation();
  const navigation = useNavigation<NavigationProp>();
  const [selectedDate, setSelectedDate] = useState<Date>(new Date(1995, 0, 1));

  const handleNext = () => {
    // Store date for chart creation
    useChartStore.setState({birthDate: selectedDate.toISOString().split('T')[0]});
    navigation.navigate('BirthTime');
  };

  return (
    <Screen style={styles.container}>
      <View style={styles.content}>
        <View style={styles.header}>
          <Text style={styles.stepIndicator}>1 / 3</Text>
          <Text style={styles.title}>{t('onboarding.birth_date')}</Text>
        </View>

        <View style={styles.datePickerContainer}>
          <DatePickerWheel date={selectedDate} onDateChange={setSelectedDate} />
          <Text style={styles.dateDisplay}>
            {selectedDate.toLocaleDateString('en-US', {
              year: 'numeric',
              month: 'long',
              day: 'numeric',
            })}
          </Text>
        </View>

        <View style={styles.footer}>
          <Button
            title={t('onboarding.continue')}
            onPress={handleNext}
            variant="primary"
            size="lg"
          />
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
  datePickerContainer: {
    flex: 1,
    alignItems: 'center',
    justifyContent: 'center',
  },
  dateDisplay: {
    ...typography.h2,
    color: colors.primary,
    marginBottom: spacing.md,
  },
  hint: {
    ...typography.bodySmall,
    color: colors.text.tertiary,
  },
  footer: {
    paddingBottom: spacing['2xl'],
  },
});
