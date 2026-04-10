import React from 'react';
import {createNativeStackNavigator} from '@react-navigation/native-stack';
import {OnboardingStackParamList} from './types';
import {BirthDateScreen} from '../../features/onboarding/screens/BirthDateScreen';
import {BirthTimeScreen} from '../../features/onboarding/screens/BirthTimeScreen';
import {BirthLocationScreen} from '../../features/onboarding/screens/BirthLocationScreen';

const Stack = createNativeStackNavigator<OnboardingStackParamList>();

export const OnboardingNavigator: React.FC = () => {
  return (
    <Stack.Navigator
      screenOptions={{
        headerShown: false,
        animation: 'slide_from_right',
      }}>
      <Stack.Screen name="BirthDate" component={BirthDateScreen} />
      <Stack.Screen name="BirthTime" component={BirthTimeScreen} />
      <Stack.Screen name="BirthLocation" component={BirthLocationScreen} />
    </Stack.Navigator>
  );
};
