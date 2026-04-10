import React from 'react';
import {createNativeStackNavigator} from '@react-navigation/native-stack';
import {SyncLabStackParamList} from './types';
import {SyncLabScreen} from '../../features/synclab/screens/SyncLabScreen';
import {DeepSyncScreen} from '../../features/compatibility/screens/DeepSyncScreen';
import {colors} from '../../theme';

const Stack = createNativeStackNavigator<SyncLabStackParamList>();

export const SyncLabNavigator: React.FC = () => {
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
        name="SyncLabHome"
        component={SyncLabScreen}
        options={{headerShown: false}}
      />
      <Stack.Screen
        name="DeepSync"
        component={DeepSyncScreen}
        options={{title: 'Deep Sync'}}
      />
    </Stack.Navigator>
  );
};
