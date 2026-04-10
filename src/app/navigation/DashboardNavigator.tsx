import React from 'react';
import {View, Text, StyleSheet, ScrollView} from 'react-native';
import {createNativeStackNavigator} from '@react-navigation/native-stack';
import {useRoute} from '@react-navigation/native';
import {DashboardStackParamList} from './types';
import {DashboardScreen} from '../../features/dashboard/screens/DashboardScreen';
import {colors, typography, spacing, borderRadius} from '../../theme';
import {PremiumGate} from '../../shared/components/PremiumGate';
import {useAuthStore} from '../../store/authStore';

const Stack = createNativeStackNavigator<DashboardStackParamList>();

const HOUSE_INFO: Record<number, {title: string; description: string; ruling: string}> = {
  1: {title: 'House of Self', description: 'Your identity, appearance, and how others perceive you.', ruling: 'Aries / Mars'},
  2: {title: 'House of Value', description: 'Material possessions, finances, and self-worth.', ruling: 'Taurus / Venus'},
  3: {title: 'House of Communication', description: 'Short journeys, siblings, and everyday interactions.', ruling: 'Gemini / Mercury'},
  4: {title: 'House of Home', description: 'Family, roots, and emotional foundations.', ruling: 'Cancer / Moon'},
  5: {title: 'House of Pleasure', description: 'Creativity, romance, children, and self-expression.', ruling: 'Leo / Sun'},
  6: {title: 'House of Health', description: 'Daily routines, work habits, and physical well-being.', ruling: 'Virgo / Mercury'},
  7: {title: 'House of Partnerships', description: 'Marriage, business partnerships, and open enemies.', ruling: 'Libra / Venus'},
  8: {title: 'House of Transformation', description: 'Death, rebirth, shared resources, and deep intimacy.', ruling: 'Scorpio / Pluto'},
  9: {title: 'House of Philosophy', description: 'Higher education, travel, beliefs, and expansion.', ruling: 'Sagittarius / Jupiter'},
  10: {title: 'House of Career', description: 'Public image, ambition, and professional legacy.', ruling: 'Capricorn / Saturn'},
  11: {title: 'House of Community', description: 'Friendships, groups, hopes, and humanitarian goals.', ruling: 'Aquarius / Uranus'},
  12: {title: 'House of the Subconscious', description: 'Hidden enemies, secrets, spirituality, and self-undoing.', ruling: 'Pisces / Neptune'},
};

// House Detail screen
const HouseDetailScreen: React.FC = () => {
  const route = useRoute<any>();
  const houseNumber = route.params?.houseNumber || 1;
  const info = HOUSE_INFO[houseNumber] || HOUSE_INFO[1];
  const tier = useAuthStore((s) => s.tokens) ? 'premium' : 'free';
  const isPremium = tier === 'premium';

  return (
    <ScrollView style={houseStyles.container} contentContainerStyle={houseStyles.content}>
      <View style={houseStyles.header}>
        <Text style={houseStyles.number}>{houseNumber}</Text>
        <Text style={houseStyles.title}>{info.title}</Text>
        <Text style={houseStyles.ruling}>Ruled by {info.ruling}</Text>
      </View>
      <Text style={houseStyles.description}>{info.description}</Text>

      <PremiumGate isPremium={isPremium} onUpgrade={() => {}}>
        <View style={houseStyles.analysisCard}>
          <Text style={houseStyles.analysisTitle}>Deep Analysis</Text>
          <Text style={houseStyles.analysisText}>
            AI-generated deep analysis of this house placement in your chart
            will appear here. This includes planetary rulers, aspects, and
            personalized interpretations based on your birth chart.
          </Text>
        </View>
      </PremiumGate>
    </ScrollView>
  );
};

const houseStyles = StyleSheet.create({
  container: {flex: 1, backgroundColor: colors.background},
  content: {padding: spacing.base, paddingBottom: spacing['4xl']},
  header: {alignItems: 'center', marginBottom: spacing.xl, paddingTop: spacing.base},
  number: {fontSize: 48, fontWeight: '200', color: colors.primary, letterSpacing: -2},
  title: {...typography.h2, color: colors.primary, marginTop: spacing.sm},
  ruling: {...typography.bodySmall, color: colors.text.tertiary, marginTop: spacing.xs},
  description: {...typography.body, color: colors.text.secondary, lineHeight: 26, marginBottom: spacing.xl, textAlign: 'center'},
  analysisCard: {backgroundColor: colors.surface, borderRadius: borderRadius.xl, padding: spacing.xl, borderWidth: 1, borderColor: colors.border},
  analysisTitle: {...typography.h3, color: colors.primary, marginBottom: spacing.md},
  analysisText: {...typography.bodySmall, color: colors.text.secondary, lineHeight: 22},
});

export const DashboardNavigator: React.FC = () => {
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
        name="DashboardHome"
        component={DashboardScreen}
        options={{headerShown: false}}
      />
      <Stack.Screen
        name="HouseDetail"
        component={HouseDetailScreen}
        options={{title: 'House Detail'}}
      />
    </Stack.Navigator>
  );
};
