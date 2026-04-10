import React from 'react';
import {View} from 'react-native';
import Svg, {Polygon, Line, Circle, Text as SvgText, G} from 'react-native-svg';
import {colors} from '../../../theme';

interface RadarDataPoint {
  label: string;
  value: number; // 0-1
}

interface RadarChartProps {
  data: RadarDataPoint[];
  size: number;
  color?: string;
  fillColor?: string;
}

export const RadarChart: React.FC<RadarChartProps> = ({
  data,
  size,
  color = colors.primary,
  fillColor = colors.secondary,
}) => {
  const center = size / 2;
  const radius = size * 0.38;
  const levels = 4;
  const angleStep = (2 * Math.PI) / data.length;

  // Generate polygon points for grid levels
  const getGridPoints = (level: number): string => {
    const r = (radius / levels) * (level + 1);
    return data
      .map((_, i) => {
        const angle = angleStep * i - Math.PI / 2;
        const x = center + r * Math.cos(angle);
        const y = center + r * Math.sin(angle);
        return `${x},${y}`;
      })
      .join(' ');
  };

  // Generate data polygon points
  const getDataPoints = (): string => {
    return data
      .map((d, i) => {
        const angle = angleStep * i - Math.PI / 2;
        const r = radius * d.value;
        const x = center + r * Math.cos(angle);
        const y = center + r * Math.sin(angle);
        return `${x},${y}`;
      })
      .join(' ');
  };

  // Label positions
  const getLabelPosition = (i: number) => {
    const angle = angleStep * i - Math.PI / 2;
    const r = radius + 24;
    return {
      x: center + r * Math.cos(angle),
      y: center + r * Math.sin(angle),
    };
  };

  const labelNames: Record<string, string> = {
    physical: 'Physical',
    emotional: 'Emotional',
    mental: 'Mental',
    spiritual: 'Spiritual',
  };

  return (
    <View>
      <Svg width={size} height={size}>
        {/* Grid levels */}
        {Array.from({length: levels}, (_, l) => (
          <Polygon
            key={`grid-${l}`}
            points={getGridPoints(l)}
            fill="none"
            stroke={colors.border}
            strokeWidth={1}
            opacity={0.5}
          />
        ))}

        {/* Axis lines */}
        {data.map((_, i) => {
          const angle = angleStep * i - Math.PI / 2;
          const x2 = center + radius * Math.cos(angle);
          const y2 = center + radius * Math.sin(angle);
          return (
            <Line
              key={`axis-${i}`}
              x1={center}
              y1={center}
              x2={x2}
              y2={y2}
              stroke={colors.border}
              strokeWidth={1}
              opacity={0.3}
            />
          );
        })}

        {/* Data polygon */}
        <Polygon
          points={getDataPoints()}
          fill={fillColor}
          fillOpacity={0.15}
          stroke={color}
          strokeWidth={2}
        />

        {/* Data points */}
        {data.map((d, i) => {
          const angle = angleStep * i - Math.PI / 2;
          const r = radius * d.value;
          const x = center + r * Math.cos(angle);
          const y = center + r * Math.sin(angle);
          return (
            <Circle
              key={`point-${i}`}
              cx={x}
              cy={y}
              r={4}
              fill={color}
            />
          );
        })}

        {/* Labels */}
        {data.map((d, i) => {
          const pos = getLabelPosition(i);
          return (
            <G key={`label-${i}`}>
              <SvgText
                x={pos.x}
                y={pos.y}
                fontSize={11}
                fontWeight="600"
                fill={colors.text.secondary}
                textAnchor="middle"
                alignmentBaseline="middle">
                {labelNames[d.label] || d.label}
              </SvgText>
              <SvgText
                x={pos.x}
                y={pos.y + 14}
                fontSize={10}
                fontWeight="700"
                fill={color}
                textAnchor="middle"
                alignmentBaseline="middle">
                {Math.round(d.value * 100)}%
              </SvgText>
            </G>
          );
        })}
      </Svg>
    </View>
  );
};
