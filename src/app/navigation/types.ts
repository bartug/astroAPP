export type RootStackParamList = {
  Auth: undefined;
  Onboarding: undefined;
  Main: undefined;
};

export type AuthStackParamList = {
  Login: undefined;
};

export type OnboardingStackParamList = {
  Welcome: undefined;
  BirthDate: undefined;
  BirthTime: undefined;
  BirthLocation: undefined;
  Computing: undefined;
};

export type MainTabParamList = {
  Dashboard: undefined;
  SyncLab: undefined;
  CosmosWhispers: undefined;
  Settings: undefined;
};

export type DashboardStackParamList = {
  DashboardHome: undefined;
  HouseDetail: {houseNumber: number};
};

export type SyncLabStackParamList = {
  SyncLabHome: undefined;
  FriendProfile: {friendId: string};
  DeepSync: {friendId: string};
};

export type NotificationsStackParamList = {
  NotificationsHome: undefined;
  ChaosWhisper: undefined;
};

export type SettingsStackParamList = {
  SettingsHome: undefined;
  Subscription: undefined;
  NotificationPrefs: undefined;
  LanguageSelect: undefined;
};
