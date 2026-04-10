import React, {useEffect} from 'react';
import {StatusBar, AppState, AppStateStatus} from 'react-native';
import {SafeAreaProvider} from 'react-native-safe-area-context';
import {NavigationContainer} from '@react-navigation/native';
import {QueryClient, QueryClientProvider, focusManager} from '@tanstack/react-query';
import {RootNavigator} from './src/app/navigation/RootNavigator';
import {SubscriptionProvider} from './src/app/providers/SubscriptionProvider';
import {colors} from './src/theme';
import analytics from './src/shared/services/analytics';
import './src/i18n';

const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      retry: 2,
      staleTime: 5 * 60 * 1000, // 5 minutes
      gcTime: 10 * 60 * 1000, // 10 minutes
    },
  },
});

// Refetch queries when app comes to foreground
function onAppStateChange(status: AppStateStatus) {
  focusManager.setFocused(status === 'active');
  if (status === 'active') {
    analytics.engagement('session_start');
  } else if (status === 'background') {
    analytics.engagement('session_end');
    analytics.flush();
  }
}

function App(): React.JSX.Element {
  useEffect(() => {
    const subscription = AppState.addEventListener('change', onAppStateChange);
    analytics.engagement('session_start');
    return () => {
      subscription.remove();
      analytics.stop();
    };
  }, []);

  return (
    <QueryClientProvider client={queryClient}>
      <SafeAreaProvider>
        <NavigationContainer>
          <StatusBar
            barStyle="dark-content"
            backgroundColor={colors.background}
          />
          <SubscriptionProvider>
            <RootNavigator />
          </SubscriptionProvider>
        </NavigationContainer>
      </SafeAreaProvider>
    </QueryClientProvider>
  );
}

export default App;
