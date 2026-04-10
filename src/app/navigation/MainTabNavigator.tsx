import React from 'react';
import {createBottomTabNavigator} from '@react-navigation/bottom-tabs';
import {MainTabParamList} from './types';
import {DashboardNavigator} from './DashboardNavigator';
import {SyncLabNavigator} from './SyncLabNavigator';
import {NotificationsScreen} from '../../features/notifications/screens/NotificationsScreen';
import {SettingsNavigator} from './SettingsNavigator';
import {colors} from '../../theme';
import {useNotificationStore} from '../../store/notificationStore';
import {Text, View, StyleSheet} from 'react-native';

const Tab = createBottomTabNavigator<MainTabParamList>();

const TabIcon: React.FC<{label: string; focused: boolean}> = ({
  label,
  focused,
}) => (
  <Text
    style={[styles.tabIcon, focused && styles.tabIconFocused]}>
    {label}
  </Text>
);

export const MainTabNavigator: React.FC = () => {
  const unreadCount = useNotificationStore((s) => s.unreadCount);

  return (
    <Tab.Navigator
      screenOptions={{
        headerShown: false,
        tabBarStyle: {
          backgroundColor: colors.surface,
          borderTopColor: colors.border,
          borderTopWidth: 1,
          paddingTop: 8,
          paddingBottom: 4,
          height: 60,
        },
        tabBarActiveTintColor: colors.primary,
        tabBarInactiveTintColor: colors.text.tertiary,
        tabBarLabelStyle: {
          fontSize: 11,
          fontWeight: '600',
        },
      }}>
      <Tab.Screen
        name="Dashboard"
        component={DashboardNavigator}
        options={{
          tabBarLabel: 'Sky',
          tabBarIcon: ({focused}) => <TabIcon label="☉" focused={focused} />,
        }}
      />
      <Tab.Screen
        name="SyncLab"
        component={SyncLabNavigator}
        options={{
          tabBarLabel: 'Sync Lab',
          tabBarIcon: ({focused}) => <TabIcon label="⚯" focused={focused} />,
        }}
      />
      <Tab.Screen
        name="CosmosWhispers"
        component={NotificationsScreen}
        options={{
          tabBarLabel: 'Whispers',
          tabBarIcon: ({focused}) => (
            <View>
              <TabIcon label="✧" focused={focused} />
              {unreadCount > 0 && (
                <View style={styles.badge}>
                  <Text style={styles.badgeText}>
                    {unreadCount > 9 ? '9+' : unreadCount}
                  </Text>
                </View>
              )}
            </View>
          ),
        }}
      />
      <Tab.Screen
        name="Settings"
        component={SettingsNavigator}
        options={{
          tabBarLabel: 'Settings',
          tabBarIcon: ({focused}) => <TabIcon label="⚙" focused={focused} />,
        }}
      />
    </Tab.Navigator>
  );
};

const styles = StyleSheet.create({
  tabIcon: {
    fontSize: 22,
    color: colors.text.tertiary,
  },
  tabIconFocused: {
    color: colors.primary,
  },
  badge: {
    position: 'absolute',
    right: -8,
    top: -4,
    backgroundColor: colors.error,
    borderRadius: 8,
    minWidth: 16,
    height: 16,
    alignItems: 'center',
    justifyContent: 'center',
    paddingHorizontal: 3,
  },
  badgeText: {
    color: '#FFF',
    fontSize: 9,
    fontWeight: '700',
  },
});
