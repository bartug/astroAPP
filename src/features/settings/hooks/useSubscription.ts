import {useState, useEffect, useCallback} from 'react';
import {Platform} from 'react-native';
import {useQuery, useMutation, useQueryClient} from '@tanstack/react-query';
import api from '../../../shared/services/api';
import type {Subscription} from '../../../shared/types/api';
import analytics from '../../../shared/services/analytics';

// Product IDs matching backend domain/subscription.go
const PRODUCT_IDS = {
  monthly: Platform.select({
    ios: 'stellara_premium_monthly',
    android: 'stellara_premium_monthly',
    default: 'stellara_premium_monthly',
  }),
  yearly: Platform.select({
    ios: 'stellara_premium_yearly',
    android: 'stellara_premium_yearly',
    default: 'stellara_premium_yearly',
  }),
};

// Fetch current subscription status
export const useSubscriptionStatus = () => {
  return useQuery({
    queryKey: ['subscription-status'],
    queryFn: async () => {
      const {data} = await api.get<Subscription>('/users/me/subscription');
      return data;
    },
    staleTime: 5 * 60 * 1000, // 5 minutes
  });
};

// Purchase subscription hook
export const usePurchaseSubscription = () => {
  const queryClient = useQueryClient();
  const [purchasing, setPurchasing] = useState(false);

  const purchase = useMutation({
    mutationFn: async (plan: 'monthly' | 'yearly') => {
      setPurchasing(true);
      analytics.subscription('tap_subscribe', plan);

      try {
        // TODO: Replace with real react-native-iap implementation
        // import { requestSubscription, getSubscriptions } from 'react-native-iap';
        //
        // // Get available products
        // const products = await getSubscriptions({skus: [PRODUCT_IDS[plan]!]});
        //
        // if (products.length === 0) throw new Error('Product not found');
        //
        // // Request purchase
        // const purchase = await requestSubscription({sku: PRODUCT_IDS[plan]!});
        //
        // // Verify with backend
        // if (Platform.OS === 'ios') {
        //   await api.post('/subscriptions/apple/verify', {
        //     transaction_jws: purchase.transactionReceipt,
        //   });
        // } else {
        //   await api.post('/subscriptions/google/verify', {
        //     subscription_id: PRODUCT_IDS[plan],
        //     purchase_token: purchase.purchaseToken,
        //   });
        // }

        // Mock for development
        console.log(`Mock purchase: ${plan} - ${PRODUCT_IDS[plan]}`);
        analytics.subscription('purchased', plan);

        return {success: true, plan};
      } finally {
        setPurchasing(false);
      }
    },
    onSuccess: () => {
      queryClient.invalidateQueries({queryKey: ['subscription-status']});
    },
  });

  return {
    purchase: purchase.mutate,
    purchasing,
    error: purchase.error,
    isSuccess: purchase.isSuccess,
  };
};

// Restore purchases hook
export const useRestorePurchases = () => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async () => {
      analytics.subscription('restored');

      // TODO: Replace with real react-native-iap implementation
      // import { getAvailablePurchases } from 'react-native-iap';
      //
      // const purchases = await getAvailablePurchases();
      //
      // for (const purchase of purchases) {
      //   if (Platform.OS === 'ios') {
      //     await api.post('/subscriptions/apple/verify', {
      //       transaction_jws: purchase.transactionReceipt,
      //     });
      //   } else {
      //     await api.post('/subscriptions/google/verify', {
      //       subscription_id: purchase.productId,
      //       purchase_token: purchase.purchaseToken,
      //     });
      //   }
      // }

      console.log('Mock restore purchases');
      return {restored: false};
    },
    onSuccess: () => {
      queryClient.invalidateQueries({queryKey: ['subscription-status']});
    },
  });
};

// IAP listener setup (call once at app start)
export const useIAPListener = () => {
  useEffect(() => {
    // TODO: Set up real IAP listeners
    // import { purchaseUpdatedListener, purchaseErrorListener } from 'react-native-iap';
    //
    // const purchaseUpdateSubscription = purchaseUpdatedListener((purchase) => {
    //   // Verify with backend and acknowledge
    //   handlePurchaseUpdate(purchase);
    // });
    //
    // const purchaseErrorSubscription = purchaseErrorListener((error) => {
    //   console.warn('IAP Error:', error);
    // });
    //
    // return () => {
    //   purchaseUpdateSubscription.remove();
    //   purchaseErrorSubscription.remove();
    // };

    console.log('IAP listeners initialized (mock)');
    return () => {};
  }, []);
};
