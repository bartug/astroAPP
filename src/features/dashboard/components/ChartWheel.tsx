import React from 'react';
import {View} from 'react-native';
import Svg, {
  Circle,
  Line,
  G,
  Text as SvgText,
  Path,
  Defs,
  LinearGradient,
  Stop,
} from 'react-native-svg';
import {colors} from '../../../theme';

interface PlanetPosition {
  planet: string;
  sign: string;
  degree: number;
  house: number;
}

interface ChartWheelProps {
  planets: PlanetPosition[];
  houses: number[]; // 12 house cusp degrees
  size: number;
}

const ZODIAC_SYMBOLS: Record<string, string> = {
  aries: '♈', taurus: '♉', gemini: '♊', cancer: '♋',
  leo: '♌', virgo: '♍', libra: '♎', scorpio: '♏',
  sagittarius: '♐', capricorn: '♑', aquarius: '♒', pisces: '♓',
};

const PLANET_SYMBOLS: Record<string, string> = {
  sun: '☉', moon: '☽', mercury: '☿', venus: '♀',
  mars: '♂', jupiter: '♃', saturn: '♄', uranus: '♅',
  neptune: '♆', pluto: '♇', north_node: '☊', chiron: '⚷',
};

const ZODIAC_COLORS: string[] = [
  '#E53E3E', '#48BB78', '#ECC94B', '#4299E1',
  '#ED8936', '#48BB78', '#9F7AEA', '#E53E3E',
  '#ED8936', '#48BB78', '#4299E1', '#9F7AEA',
];

export const ChartWheel: React.FC<ChartWheelProps> = ({planets, houses, size}) => {
  const center = size / 2;
  const outerRadius = size * 0.46;
  const zodiacRingOuter = outerRadius;
  const zodiacRingInner = outerRadius * 0.82;
  const houseRingInner = outerRadius * 0.55;
  const innerCircle = outerRadius * 0.35;

  const degToRad = (deg: number) => ((deg - 90) * Math.PI) / 180;

  const getXY = (deg: number, r: number) => ({
    x: center + r * Math.cos(degToRad(deg)),
    y: center + r * Math.sin(degToRad(deg)),
  });

  // Draw zodiac sign arc
  const drawArc = (startDeg: number, endDeg: number, innerR: number, outerR: number) => {
    const s1 = getXY(startDeg, outerR);
    const e1 = getXY(endDeg, outerR);
    const s2 = getXY(endDeg, innerR);
    const e2 = getXY(startDeg, innerR);

    return `M ${s1.x} ${s1.y} A ${outerR} ${outerR} 0 0 1 ${e1.x} ${e1.y} L ${s2.x} ${s2.y} A ${innerR} ${innerR} 0 0 0 ${e2.x} ${e2.y} Z`;
  };

  // Calculate planet degree on the wheel (absolute ecliptic longitude)
  const getPlanetDegree = (planet: PlanetPosition) => {
    const signIndex = Object.keys(ZODIAC_SYMBOLS).indexOf(planet.sign.toLowerCase());
    return signIndex * 30 + planet.degree;
  };

  return (
    <View>
      <Svg width={size} height={size}>
        <Defs>
          <LinearGradient id="wheelGrad" x1="0" y1="0" x2="1" y2="1">
            <Stop offset="0" stopColor={colors.primary} stopOpacity="0.05" />
            <Stop offset="1" stopColor={colors.secondary} stopOpacity="0.08" />
          </LinearGradient>
        </Defs>

        {/* Background */}
        <Circle cx={center} cy={center} r={outerRadius} fill="url(#wheelGrad)" />

        {/* Zodiac Ring - 12 segments */}
        {Array.from({length: 12}, (_, i) => {
          const startDeg = i * 30;
          const endDeg = (i + 1) * 30;
          const midDeg = startDeg + 15;
          const labelPos = getXY(midDeg, (zodiacRingOuter + zodiacRingInner) / 2);
          const signKey = Object.keys(ZODIAC_SYMBOLS)[i];

          return (
            <G key={`zodiac-${i}`}>
              <Path
                d={drawArc(startDeg, endDeg, zodiacRingInner, zodiacRingOuter)}
                fill={ZODIAC_COLORS[i] + '12'}
                stroke={colors.border}
                strokeWidth={0.5}
              />
              <SvgText
                x={labelPos.x}
                y={labelPos.y}
                fontSize={14}
                textAnchor="middle"
                alignmentBaseline="middle"
                fill={ZODIAC_COLORS[i]}
                opacity={0.8}>
                {ZODIAC_SYMBOLS[signKey]}
              </SvgText>
            </G>
          );
        })}

        {/* Inner ring border */}
        <Circle
          cx={center}
          cy={center}
          r={zodiacRingInner}
          fill="none"
          stroke={colors.border}
          strokeWidth={1}
        />

        {/* House lines */}
        {houses.map((cusp, i) => {
          const inner = getXY(cusp, innerCircle);
          const outer = getXY(cusp, zodiacRingInner);
          const isAngular = i === 0 || i === 3 || i === 6 || i === 9;

          return (
            <G key={`house-${i}`}>
              <Line
                x1={inner.x}
                y1={inner.y}
                x2={outer.x}
                y2={outer.y}
                stroke={isAngular ? colors.primary : colors.border}
                strokeWidth={isAngular ? 1.5 : 0.5}
                opacity={isAngular ? 0.7 : 0.4}
              />
              {/* House number */}
              {(() => {
                const nextCusp = houses[(i + 1) % 12];
                let midDeg = (cusp + nextCusp) / 2;
                if (nextCusp < cusp) midDeg = ((cusp + nextCusp + 360) / 2) % 360;
                const numPos = getXY(midDeg, houseRingInner + 12);
                return (
                  <SvgText
                    x={numPos.x}
                    y={numPos.y}
                    fontSize={8}
                    fontWeight="600"
                    textAnchor="middle"
                    alignmentBaseline="middle"
                    fill={colors.text.tertiary}
                    opacity={0.6}>
                    {i + 1}
                  </SvgText>
                );
              })()}
            </G>
          );
        })}

        {/* Inner circle */}
        <Circle
          cx={center}
          cy={center}
          r={innerCircle}
          fill={colors.surface}
          stroke={colors.border}
          strokeWidth={1}
        />

        {/* Planet positions */}
        {planets.map((planet, i) => {
          const deg = getPlanetDegree(planet);
          const pos = getXY(deg, (zodiacRingInner + houseRingInner) / 2);
          const symbol = PLANET_SYMBOLS[planet.planet.toLowerCase()] || '•';

          return (
            <G key={`planet-${i}`}>
              <Circle
                cx={pos.x}
                cy={pos.y}
                r={10}
                fill={colors.surface}
                stroke={colors.primary}
                strokeWidth={1}
                opacity={0.9}
              />
              <SvgText
                x={pos.x}
                y={pos.y}
                fontSize={11}
                fontWeight="700"
                textAnchor="middle"
                alignmentBaseline="middle"
                fill={colors.primary}>
                {symbol}
              </SvgText>
            </G>
          );
        })}

        {/* Center decoration */}
        <SvgText
          x={center}
          y={center}
          fontSize={16}
          textAnchor="middle"
          alignmentBaseline="middle"
          fill={colors.secondary}
          opacity={0.4}>
          ✧
        </SvgText>
      </Svg>
    </View>
  );
};
