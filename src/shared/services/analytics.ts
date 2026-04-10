import api from './api';

// Analytics event types
type ScreenViewEvent = {
  screen_name: string;
  screen_class?: string;
  params?: Record<string, string>;
};

type ActionEvent = {
  action: string;
  category: string;
  label?: string;
  value?: number;
};

type EngagementEvent = {
  type: 'session_start' | 'session_end' | 'feature_use';
  feature?: string;
  duration_ms?: number;
};

// Batching configuration
const BATCH_SIZE = 10;
const FLUSH_INTERVAL_MS = 30000; // 30 seconds

interface AnalyticsEvent {
  type: 'screen_view' | 'action' | 'engagement';
  data: ScreenViewEvent | ActionEvent | EngagementEvent;
  timestamp: string;
}

let eventQueue: AnalyticsEvent[] = [];
let flushTimer: ReturnType<typeof setInterval> | null = null;

// Start periodic flush
function startFlushTimer() {
  if (flushTimer) return;
  flushTimer = setInterval(flush, FLUSH_INTERVAL_MS);
}

// Flush events to backend
async function flush() {
  if (eventQueue.length === 0) return;

  const events = [...eventQueue];
  eventQueue = [];

  try {
    await api.post('/analytics/events', {events});
  } catch {
    // Put events back on failure (up to a limit)
    if (eventQueue.length < 100) {
      eventQueue = [...events, ...eventQueue];
    }
  }
}

function enqueue(event: AnalyticsEvent) {
  eventQueue.push(event);
  startFlushTimer();

  if (eventQueue.length >= BATCH_SIZE) {
    flush();
  }
}

export const analytics = {
  /**
   * Track a screen view
   */
  screenView: (screenName: string, params?: Record<string, string>) => {
    enqueue({
      type: 'screen_view',
      data: {screen_name: screenName, params} as ScreenViewEvent,
      timestamp: new Date().toISOString(),
    });
  },

  /**
   * Track a user action
   */
  action: (action: string, category: string, label?: string, value?: number) => {
    enqueue({
      type: 'action',
      data: {action, category, label, value} as ActionEvent,
      timestamp: new Date().toISOString(),
    });
  },

  /**
   * Track engagement events
   */
  engagement: (type: EngagementEvent['type'], feature?: string, durationMs?: number) => {
    enqueue({
      type: 'engagement',
      data: {type, feature, duration_ms: durationMs} as EngagementEvent,
      timestamp: new Date().toISOString(),
    });
  },

  /**
   * Track subscription events
   */
  subscription: (action: 'view' | 'tap_subscribe' | 'purchased' | 'restored' | 'cancelled', plan?: string) => {
    enqueue({
      type: 'action',
      data: {
        action: `subscription_${action}`,
        category: 'monetization',
        label: plan,
      } as ActionEvent,
      timestamp: new Date().toISOString(),
    });
  },

  /**
   * Track social events
   */
  social: (action: 'add_friend' | 'accept_friend' | 'remove_friend' | 'view_compatibility' | 'share_code') => {
    enqueue({
      type: 'action',
      data: {
        action: `social_${action}`,
        category: 'social',
      } as ActionEvent,
      timestamp: new Date().toISOString(),
    });
  },

  /**
   * Force flush all pending events
   */
  flush,

  /**
   * Stop periodic flushing
   */
  stop: () => {
    if (flushTimer) {
      clearInterval(flushTimer);
      flushTimer = null;
    }
    flush(); // Final flush
  },
};

export default analytics;
