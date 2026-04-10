import React from 'react';
import {createNativeStackNavigator} from '@react-navigation/native-stack';
import {SettingsStackParamList} from './types';
import {SettingsScreen} from '../../features/settings/screens/SettingsScreen';
import {SubscriptionScreen} from '../../features/settings/screens/SubscriptionScreen';
import {LanguageScreen} from '../../features/settings/screens/LanguageScreen';
import {NotificationPrefsScreen} from '../../features/settings/screens/NotificationPrefsScreen';
import {colors} from '../../theme';

const Stack = createNativeStackNavigator<SettingsStackParamList>();

export const SettingsNavigator: React.FC = () => {
  return (
    <Stack.Navigator
      screenOptions={{
        headerStyle: {backgroundColor: colors.background},
        headerTintColor: colors.primary,
        headerTitleStyle: {fontWeight: '600'},
        headerShadowVisible: false,
        headerBackTitle: '',
      }}>
      <Stack.Screen
        name="SettingsHome"
        component={SettingsScreen}
        options={{headerShown: false}}
      />
      <Stack.Screen
        name="Subscription"
        component={SubscriptionScreen}
        options={{title: 'Premium'}}
      />
      <Stack.Screen
        name="LanguageSelect"
        component={LanguageScreen}
        options={{title: 'Language'}}
      />
      <Stack.Screen
        name="NotificationPrefs"
        component={NotificationPrefsScreen}
        options={{title: 'Notifications'}}
      />
    </Stack.Navigator>
  );
};
