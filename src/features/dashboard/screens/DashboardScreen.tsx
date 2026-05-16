import React, {useCallback, useMemo} from 'react';
import {
  View,
  Text,
  StyleSheet,
  ScrollView,
  TouchableOpacity,
  ActivityIndicator,
  Dimensions,
  FlatList,
} from 'react-native';
import {useTranslation} from 'react-i18next';
import {useNavigation} from '@react-navigation/native';
import {useQuery} from '@tanstack/react-query';
import {Screen} from '../../../shared/components/Screen';
import {colors, typography, spacing, borderRadius} from '../../../theme';
import {useChartStore} from '../../../store/chartStore';
import {
  getSignName,
  getSignByIndex,
  ZODIAC_SIGNS,
  PLANETS,
} from '../../../shared/utils/zodiac';
import {useAuthStore} from '../../../store/authStore';
import {ChartWheel} from '../components/ChartWheel';
import {HouseCard} from '../components/HouseCard';
import {TransitCard} from '../components/TransitCard';
import api from '../../../shared/services/api';

const SCREEN_WIDTH = Dimensions.get('window').width;
const CHART_SIZE = SCREEN_WIDTH - spacing.base * 2;

// --- API fetchers ---

const fetchDailyHoroscope = async (signIndex: number) => {
  const sign = ZODIAC_SIGNS[signIndex]?.key ?? 'aries';
  const response = await api.get('/horoscopes/daily', {params: {sign}});
  return response.data;
};

const fetchTransits = async () => {
  const response = await api.get('/charts/me/transits');
  return response.data;
};

// --- Mood indicator helper ---

const MOOD_INDICATORS = [
  {emoji: '🌟', label: 'Stellar'},
  {emoji: '☀️', label: 'Bright'},
  {emoji: '🌤️', label: 'Mild'},
  {emoji: '🌙', label: 'Reflective'},
];

const getDailyMood = () => {
  const dayOfYear = Math.floor(
    (Date.now() - new Date(new Date().getFullYear(), 0, 0).getTime()) / 86400000,
  );
  return MOOD_INDICATORS[dayOfYear % MOOD_INDICATORS.length];
};

// --- Component ---

export const DashboardScreen: React.FC = () => {
  const {t} = useTranslation();
  const navigation = useNavigation<any>();
  const chart = useChartStore((s) => s.chart);
  const user = useAuthStore((s) => s.user);
  const locale = user?.locale || 'en';

  const sunSign = chart?.sun_sign ?? 0;
  const sign = getSignByIndex(sunSign);
  const mood = getDailyMood();

  // --- Data fetching ---

  const {
    data: horoscope,
    isLoading: horoscopeLoading,
    isError: horoscopeError,
  } = useQuery({
    queryKey: ['dailyHoroscope', sunSign],
    queryFn: () => fetchDailyHoroscope(sunSign),
  });

  const {
    data: transitsData,
    isLoading: transitsLoading,
    isError: transitsError,
  } = useQuery({
    queryKey: ['transits'],
    queryFn: fetchTransits,
  });

  // --- Derived data for ChartWheel ---

  const wheelPlanets = useMemo(() => {
    if (!chart?.planets) return [];
    return chart.planets.map((p) => ({
      planet: p.planet,
      sign: ZODIAC_SIGNS[p.sign]?.key ?? 'aries',
      degree: p.degree,
      house: p.house ?? 1,
    }));
  }, [chart?.planets]);

  const wheelHouses = useMemo(() => {
    if (!chart?.houses) return Array.from({length: 12}, (_, i) => i * 30);
    return chart.houses.map((h) => h.sign * 30 + h.degree);
  }, [chart?.houses]);

  // --- Houses data for FlatList ---

  const housesData = useMemo(() => {
    return Array.from({length: 12}, (_, i) => {
      const house = chart?.houses?.[i];
      const signIndex = house?.sign ?? i;
      const zodiac = getSignByIndex(signIndex);
      return {
        number: i + 1,
        signIndex,
        signName: getSignName(signIndex, locale),
        signSymbol: zodiac.symbol,
      };
    });
  }, [chart?.houses, locale]);

  // --- House press handler ---

  const handleHousePress = useCallback(
    (house: (typeof housesData)[0]) => {
      navigation.navigate('HouseDetail', {
        number: house.number,
        sign: house.signName,
        signSymbol: house.signSymbol,
        signIndex: house.signIndex,
      });
    },
    [navigation],
  );

  // --- Render house item ---

  const renderHouseItem = useCallback(
    ({item}: {item: (typeof housesData)[0]}) => (
      <View style={styles.houseItemWrapper}>
        <HouseCard
          number={item.number}
          sign={item.signName}
          signSymbol={item.signSymbol}
          title=""
          onPress={() => handleHousePress(item)}
        />
      </View>
    ),
    [handleHousePress],
  );

  const houseKeyExtractor = useCallback(
    (item: (typeof housesData)[0]) => `house-${item.number}`,
    [],
  );

  // --- Transits list ---

  const transits = transitsData?.transits ?? transitsData ?? [];

  return (
    <Screen>
      <ScrollView
        style={styles.container}
        contentContainerStyle={styles.contentContainer}
        showsVerticalScrollIndicator={false}>
        {/* ── Header Section ── */}
        <View style={styles.header}>
          <View>
            <Text style={styles.greeting}>
              {sign.symbol} {getSignName(sunSign, locale)}
            </Text>
            <Text style={styles.welcomeText}>
              {t('dashboard.welcome', {name: user?.display_name ?? ''})}
            </Text>
          </View>
          <View style={styles.moodBadge}>
            <Text style={styles.moodEmoji}>{mood.emoji}</Text>
            <Text style={styles.moodLabel}>{mood.label}</Text>
          </View>
        </View>

        {/* ── Daily Horoscope Card ── */}
        <View style={styles.card}>
          <View style={styles.cardHeader}>
            <View style={styles.cardTitleRow}>
              <Text style={styles.zodiacIcon}>{sign.symbol}</Text>
              <Text style={styles.cardTitle}>{t('dashboard.daily')}</Text>
            </View>
            <View style={styles.dateBadge}>
              <Text style={styles.dateText}>
                {new Date().toLocaleDateString(locale, {
                  month: 'short',
                  day: 'numeric',
                })}
              </Text>
            </View>
          </View>
          {horoscopeLoading ? (
            <ActivityIndicator
              size="small"
              color={colors.secondary}
              style={styles.loader}
            />
          ) : horoscopeError ? (
            <Text style={styles.errorText}>
              {t('dashboard.horoscope_error')}
            </Text>
          ) : (
            <Text style={styles.horoscopeText}>
              {horoscope?.text ?? horoscope?.content ?? t('dashboard.no_horoscope')}
            </Text>
          )}
          <TouchableOpacity>
            <Text style={styles.readMore}>{t('dashboard.read_more')}</Text>
          </TouchableOpacity>
        </View>

        {/* ── Chart Wheel Section ── */}
        <View style={styles.sectionHeader}>
          <Text style={styles.sectionTitle}>{t('dashboard.natal_chart')}</Text>
        </View>
        <View style={styles.chartContainer}>
          {chart ? (
            <ChartWheel
              planets={wheelPlanets}
              houses={wheelHouses}
              size={CHART_SIZE}
            />
          ) : (
            <View style={styles.chartPlaceholder}>
              <ActivityIndicator size="large" color={colors.secondary} />
              <Text style={styles.placeholderText}>
                {t('dashboard.loading_chart')}
              </Text>
            </View>
          )}
        </View>

        {/* ── Houses Grid ── */}
        <View style={styles.sectionHeader}>
          <Text style={styles.sectionTitle}>{t('dashboard.houses')}</Text>
        </View>
        <FlatList
          data={housesData}
          renderItem={renderHouseItem}
          keyExtractor={houseKeyExtractor}
          numColumns={2}
          scrollEnabled={false}
          columnWrapperStyle={styles.housesRow}
          contentContainerStyle={styles.housesListContent}
        />

        {/* ── Active Transits Section ── */}
        <View style={styles.sectionHeader}>
          <Text style={styles.sectionTitle}>{t('dashboard.transits')}</Text>
        </View>
        {transitsLoading ? (
          <ActivityIndicator
            size="small"
            color={colors.secondary}
            style={styles.loader}
          />
        ) : transitsError ? (
          <View style={styles.card}>
            <Text style={styles.errorText}>
              {t('dashboard.transits_error')}
            </Text>
          </View>
        ) : transits.length === 0 ? (
          <View style={styles.card}>
            <Text style={styles.transitEmptyText}>
              {t('dashboard.no_transits')}
            </Text>
          </View>
        ) : (
          transits.map((transit: any, index: number) => (
            <TransitCard
              key={`transit-${index}`}
              planet={transit.planet ?? transit.transit_planet ?? ''}
              planetSymbol={transit.planet_symbol ?? transit.planetSymbol ?? ''}
              aspect={transit.aspect ?? 'conjunction'}
              natalPlanet={transit.natal_planet ?? transit.natalPlanet ?? ''}
              natalSymbol={transit.natal_symbol ?? transit.natalSymbol ?? ''}
              description={transit.description ?? ''}
              isExact={transit.is_exact ?? transit.isExact ?? false}
              isPremium={transit.is_premium ?? transit.isPremium ?? false}
            />
          ))
        )}

        {/* Bottom spacer */}
        <View style={styles.bottomSpacer} />
      </ScrollView>
    </Screen>
  );
};

// --- Styles ---

const styles = StyleSheet.create({
  container: {
    flex: 1,
  },
  contentContainer: {
    padding: spacing.base,
    paddingBottom: spacing['4xl'],
  },
  // Header
  header: {
    flexDirection: 'row',
    justifyContent: 'space-between',
    alignItems: 'center',
    marginBottom: spacing.xl,
    paddingHorizontal: spacing.sm,
  },
  greeting: {
    ...typography.h1,
    color: colors.primary,
  },
  welcomeText: {
    ...typography.body,
    color: colors.text.secondary,
    marginTop: spacing.xs,
  },
  moodBadge: {
    alignItems: 'center',
    backgroundColor: colors.surface,
    borderRadius: borderRadius.lg,
    paddingHorizontal: spacing.md,
    paddingVertical: spacing.sm,
    borderWidth: 1,
    borderColor: colors.border,
  },
  moodEmoji: {
    fontSize: 22,
  },
  moodLabel: {
    ...typography.caption,
    color: colors.text.tertiary,
    marginTop: 2,
    fontSize: 9,
  },
  // Card
  card: {
    backgroundColor: colors.surface,
    borderRadius: borderRadius.xl,
    padding: spacing.base,
    marginBottom: spacing.base,
    borderWidth: 1,
    borderColor: colors.border,
  },
  cardHeader: {
    flexDirection: 'row',
    justifyContent: 'space-between',
    alignItems: 'center',
    marginBottom: spacing.md,
  },
  cardTitleRow: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: spacing.sm,
  },
  zodiacIcon: {
    fontSize: 20,
    color: colors.secondary,
  },
  cardTitle: {
    ...typography.h3,
    color: colors.text.primary,
  },
  dateBadge: {
    backgroundColor: colors.background,
    paddingHorizontal: spacing.md,
    paddingVertical: spacing.xs,
    borderRadius: borderRadius.full,
  },
  dateText: {
    ...typography.caption,
    color: colors.text.secondary,
  },
  horoscopeText: {
    ...typography.body,
    color: colors.text.primary,
    lineHeight: 26,
  },
  readMore: {
    ...typography.label,
    color: colors.accent,
    marginTop: spacing.md,
  },
  // Sections
  sectionHeader: {
    marginBottom: spacing.md,
    marginTop: spacing.sm,
    paddingHorizontal: spacing.sm,
  },
  sectionTitle: {
    ...typography.h2,
    color: colors.text.primary,
  },
  // Chart Wheel
  chartContainer: {
    alignItems: 'center',
    marginBottom: spacing.xl,
    backgroundColor: colors.surface,
    borderRadius: borderRadius.xl,
    padding: spacing.sm,
    borderWidth: 1,
    borderColor: colors.border,
  },
  chartPlaceholder: {
    height: 250,
    alignItems: 'center',
    justifyContent: 'center',
  },
  placeholderText: {
    ...typography.body,
    color: colors.text.tertiary,
    marginTop: spacing.md,
  },
  // Houses Grid
  housesRow: {
    justifyContent: 'space-between',
    marginBottom: spacing.sm,
  },
  housesListContent: {
    marginBottom: spacing.xl,
  },
  houseItemWrapper: {
    width: '48%',
  },
  // Transits
  transitEmptyText: {
    ...typography.body,
    color: colors.text.secondary,
    fontStyle: 'italic',
  },
  // Loading / Error
  loader: {
    paddingVertical: spacing.xl,
  },
  errorText: {
    ...typography.body,
    color: colors.error ?? '#E53E3E',
    textAlign: 'center',
  },
  // Bottom
  bottomSpacer: {
    height: spacing.xl,
  },
});
