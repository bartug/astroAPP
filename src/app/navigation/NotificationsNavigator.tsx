import React from 'react';
import {createNativeStackNavigator} from '@react-navigation/native-stack';
import {NotificationsStackParamList} from './types';
import {NotificationsScreen} from '../../features/notifications/screens/NotificationsScreen';
import {ChaosWhisperScreen} from '../../features/notifications/screens/ChaosWhisperScreen';
import {colors, typography} from '../../theme';

const Stack = createNativeStackNavigator<NotificationsStackParamList>();

export const NotificationsNavigator: React.FC = () => {
  return (
    <Stack.Navigator
      screenOptions={{
        headerShown: false,
        contentStyle: {backgroundColor: colors.background},
      }}>
      <Stack.Screen name="NotificationsHome" component={NotificationsScreen} />
      <Stack.Screen
        name="ChaosWhisper"
        component={ChaosWhisperScreen}
        options={{
          headerShown: true,
          headerTitle: '',
          headerTransparent: true,
          headerTintColor: '#FFFFFF',
          headerBackTitle: '',
        }}
      />
    </Stack.Navigator>
  );
};
