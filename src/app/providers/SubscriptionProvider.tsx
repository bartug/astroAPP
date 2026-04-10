import React, {createContext, useContext, useMemo} from 'react';
import {useSubscriptionStatus, useIAPListener} from '../../features/settings/hooks/useSubscription';

interface SubscriptionContextValue {
  tier: 'free' | 'premium';
  isPremium: boolean;
  isLoading: boolean;
  expiresAt?: string;
  autoRenew?: boolean;
}

const SubscriptionContext = createContext<SubscriptionContextValue>({
  tier: 'free',
  isPremium: false,
  isLoading: true,
});

export const useSubscription = () => useContext(SubscriptionContext);

export const SubscriptionProvider: React.FC<{children: React.ReactNode}> = ({children}) => {
  const {data: subscription, isLoading} = useSubscriptionStatus();

  // Initialize IAP listeners
  useIAPListener();

  const value = useMemo<SubscriptionContextValue>(() => ({
    tier: subscription?.tier || 'free',
    isPremium: subscription?.tier === 'premium' && subscription?.status === 'active',
    isLoading,
    expiresAt: subscription?.current_period_end,
    autoRenew: subscription?.auto_renew,
  }), [subscription, isLoading]);

  return (
    <SubscriptionContext.Provider value={value}>
      {children}
    </SubscriptionContext.Provider>
  );
};
