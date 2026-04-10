import React from 'react';
import {View} from 'react-native';
import Svg, {Circle, Line, G, Text as SvgText, Defs, LinearGradient, Stop} from 'react-native-svg';
import {colors} from '../../../theme';

interface PlanetPos {
  planet: string;
  degree: number; // absolute ecliptic degree 0-360
}

interface SynastryWheelProps {
  userPlanets: PlanetPos[];
  friendPlanets: PlanetPos[];
  aspects: Array<{
    planet1: string;
    planet2: string;
    type: string; // conjunction, opposition, trine, square, sextile
    orb: number;
  }>;
  size: number;
}

const PLANET_SYMBOLS: Record<string, string> = {
  sun: '☉', moon: '☽', mercury: '☿', venus: '♀',
  mars: '♂', jupiter: '♃', saturn: '♄', uranus: '♅',
  neptune: '♆', pluto: '♇',
};

const ASPECT_COLORS: Record<string, string> = {
  conjunction: '#9F7AEA',
  opposition: '#E53E3E',
  trine: '#48BB78',
  square: '#ED8936',
  sextile: '#4299E1',
};

export const SynastryWheel: React.FC<SynastryWheelProps> = ({
  userPlanets,
  friendPlanets,
  aspects,
  size,
}) => {
  const center = size / 2;
  const outerRadius = size * 0.44;
  const userRing = outerRadius * 0.78;
  const friendRing = outerRadius * 0.60;

  const degToRad = (deg: number) => ((deg - 90) * Math.PI) / 180;
  const getXY = (deg: number, r: number) => ({
    x: center + r * Math.cos(degToRad(deg)),
    y: center + r * Math.sin(degToRad(deg)),
  });

  // Get planet position on ring
  const getPlanetXY = (degree: number, ring: number) => getXY(degree, ring);

  // Find degree for a planet by name
  const findDegree = (planets: PlanetPos[], name: string) => {
    const p = planets.find(pp => pp.planet.toLowerCase() === name.toLowerCase());
    return p?.degree ?? 0;
  };

  return (
    <View>
      <Svg width={size} height={size}>
        <Defs>
          <LinearGradient id="synGrad" x1="0" y1="0" x2="1" y2="1">
            <Stop offset="0" stopColor={colors.primary} stopOpacity="0.04" />
            <Stop offset="1" stopColor={colors.secondary} stopOpacity="0.06" />
          </LinearGradient>
        </Defs>

        {/* Background circle */}
        <Circle cx={center} cy={center} r={outerRadius} fill="url(#synGrad)" />

        {/* Zodiac tick marks (every 30 degrees) */}
        {Array.from({length: 12}, (_, i) => {
          const deg = i * 30;
          const outer = getXY(deg, outerRadius);
          const inner = getXY(deg, outerRadius * 0.92);
          return (
            <Line
              key={`tick-${i}`}
              x1={outer.x} y1={outer.y}
              x2={inner.x} y2={inner.y}
              stroke={colors.border}
              strokeWidth={1}
              opacity={0.5}
            />
          );
        })}

        {/* User ring */}
        <Circle
          cx={center} cy={center} r={userRing}
          fill="none" stroke={colors.primary}
          strokeWidth={0.5} opacity={0.3}
        />

        {/* Friend ring */}
        <Circle
          cx={center} cy={center} r={friendRing}
          fill="none" stroke={colors.secondary}
          strokeWidth={0.5} opacity={0.3}
        />

        {/* Aspect lines between planets */}
        {aspects.map((asp, i) => {
          const deg1 = findDegree(userPlanets, asp.planet1);
          const deg2 = findDegree(friendPlanets, asp.planet2);
          const p1 = getPlanetXY(deg1, userRing);
          const p2 = getPlanetXY(deg2, friendRing);
          const aspColor = ASPECT_COLORS[asp.type] || '#CBD5E0';

          return (
            <Line
              key={`aspect-${i}`}
              x1={p1.x} y1={p1.y}
              x2={p2.x} y2={p2.y}
              stroke={aspColor}
              strokeWidth={asp.orb < 2 ? 2 : 1}
              opacity={asp.orb < 2 ? 0.6 : 0.3}
              strokeDasharray={asp.type === 'opposition' ? '4,3' : undefined}
            />
          );
        })}

        {/* User planets (outer ring - navy) */}
        {userPlanets.map((planet, i) => {
          const pos = getPlanetXY(planet.degree, userRing);
          const symbol = PLANET_SYMBOLS[planet.planet.toLowerCase()] || '•';
          return (
            <G key={`user-${i}`}>
              <Circle
                cx={pos.x} cy={pos.y} r={11}
                fill={colors.surface} stroke={colors.primary}
                strokeWidth={1.5}
              />
              <SvgText
                x={pos.x} y={pos.y}
                fontSize={11} fontWeight="700"
                textAnchor="middle" alignmentBaseline="middle"
                fill={colors.primary}>
                {symbol}
              </SvgText>
            </G>
          );
        })}

        {/* Friend planets (inner ring - purple) */}
        {friendPlanets.map((planet, i) => {
          const pos = getPlanetXY(planet.degree, friendRing);
          const symbol = PLANET_SYMBOLS[planet.planet.toLowerCase()] || '•';
          return (
            <G key={`friend-${i}`}>
              <Circle
                cx={pos.x} cy={pos.y} r={11}
                fill={colors.surface} stroke={colors.secondary}
                strokeWidth={1.5}
              />
              <SvgText
                x={pos.x} y={pos.y}
                fontSize={11} fontWeight="700"
                textAnchor="middle" alignmentBaseline="middle"
                fill={colors.secondary}>
                {symbol}
              </SvgText>
            </G>
          );
        })}

        {/* Center */}
        <Circle cx={center} cy={center} r={20} fill={colors.surface} stroke={colors.border} strokeWidth={1} />
        <SvgText
          x={center} y={center}
          fontSize={14} textAnchor="middle" alignmentBaseline="middle"
          fill={colors.text.tertiary} opacity={0.5}>
          ⚯
        </SvgText>

        {/* Legend dots */}
        <Circle cx={16} cy={size - 16} r={5} fill={colors.primary} />
        <SvgText x={26} y={size - 12} fontSize={9} fill={colors.text.secondary}>You</SvgText>
        <Circle cx={56} cy={size - 16} r={5} fill={colors.secondary} />
        <SvgText x={66} y={size - 12} fontSize={9} fill={colors.text.secondary}>Friend</SvgText>
      </Svg>
    </View>
  );
};
