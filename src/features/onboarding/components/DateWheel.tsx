import React, {useCallback, useRef} from 'react';
import {
  View,
  Text,
  StyleSheet,
  FlatList,
  Dimensions,
  NativeSyntheticEvent,
  NativeScrollEvent,
} from 'react-native';
import {colors, typography, spacing} from '../../../theme';

interface DateWheelProps {
  items: string[];
  selectedIndex: number;
  onSelect: (index: number) => void;
  itemHeight?: number;
  visibleItems?: number;
  width?: number;
}

const ITEM_HEIGHT = 48;
const VISIBLE_ITEMS = 5;

export const DateWheel: React.FC<DateWheelProps> = ({
  items,
  selectedIndex,
  onSelect,
  itemHeight = ITEM_HEIGHT,
  visibleItems = VISIBLE_ITEMS,
  width = 100,
}) => {
  const flatListRef = useRef<FlatList>(null);
  const containerHeight = itemHeight * visibleItems;
  const paddingItems = Math.floor(visibleItems / 2);

  // Pad items with empty values at start and end for centering
  const paddedItems = [
    ...Array(paddingItems).fill(''),
    ...items,
    ...Array(paddingItems).fill(''),
  ];

  const onMomentumScrollEnd = useCallback(
    (event: NativeSyntheticEvent<NativeScrollEvent>) => {
      const offsetY = event.nativeEvent.contentOffset.y;
      const index = Math.round(offsetY / itemHeight);
      const clampedIndex = Math.max(0, Math.min(index, items.length - 1));
      onSelect(clampedIndex);
    },
    [itemHeight, items.length, onSelect],
  );

  const renderItem = ({item, index}: {item: string; index: number}) => {
    const actualIndex = index - paddingItems;
    const isSelected = actualIndex === selectedIndex;
    const distance = Math.abs(actualIndex - selectedIndex);

    let opacity = 1;
    if (distance === 1) opacity = 0.5;
    if (distance === 2) opacity = 0.25;
    if (distance > 2) opacity = 0.1;

    return (
      <View style={[styles.item, {height: itemHeight, width}]}>
        <Text
          style={[
            styles.itemText,
            isSelected && styles.itemTextSelected,
            {opacity: item === '' ? 0 : opacity},
          ]}>
          {item}
        </Text>
      </View>
    );
  };

  return (
    <View style={[styles.container, {height: containerHeight, width}]}>
      {/* Selection highlight */}
      <View
        style={[
          styles.selectionHighlight,
          {
            top: (containerHeight - itemHeight) / 2,
            height: itemHeight,
            width,
          },
        ]}
      />

      <FlatList
        ref={flatListRef}
        data={paddedItems}
        renderItem={renderItem}
        keyExtractor={(_, i) => `wheel-${i}`}
        showsVerticalScrollIndicator={false}
        snapToInterval={itemHeight}
        decelerationRate="fast"
        onMomentumScrollEnd={onMomentumScrollEnd}
        initialScrollIndex={selectedIndex}
        getItemLayout={(_, index) => ({
          length: itemHeight,
          offset: itemHeight * index,
          index,
        })}
        contentContainerStyle={{
          paddingTop: 0,
          paddingBottom: 0,
        }}
      />
    </View>
  );
};

// Convenience component for Date selection (Day/Month/Year)
interface DatePickerWheelProps {
  date: Date;
  onDateChange: (date: Date) => void;
}

const MONTHS = [
  'January', 'February', 'March', 'April', 'May', 'June',
  'July', 'August', 'September', 'October', 'November', 'December',
];

export const DatePickerWheel: React.FC<DatePickerWheelProps> = ({
  date,
  onDateChange,
}) => {
  const currentYear = new Date().getFullYear();
  const years = Array.from({length: 100}, (_, i) => String(currentYear - i));
  const days = Array.from({length: 31}, (_, i) => String(i + 1).padStart(2, '0'));

  const selectedDay = date.getDate() - 1;
  const selectedMonth = date.getMonth();
  const selectedYear = currentYear - date.getFullYear();

  const handleDayChange = (index: number) => {
    const newDate = new Date(date);
    newDate.setDate(index + 1);
    onDateChange(newDate);
  };

  const handleMonthChange = (index: number) => {
    const newDate = new Date(date);
    newDate.setMonth(index);
    onDateChange(newDate);
  };

  const handleYearChange = (index: number) => {
    const newDate = new Date(date);
    newDate.setFullYear(currentYear - index);
    onDateChange(newDate);
  };

  return (
    <View style={styles.datePickerContainer}>
      <DateWheel
        items={days}
        selectedIndex={selectedDay}
        onSelect={handleDayChange}
        width={60}
      />
      <DateWheel
        items={MONTHS}
        selectedIndex={selectedMonth}
        onSelect={handleMonthChange}
        width={140}
      />
      <DateWheel
        items={years}
        selectedIndex={selectedYear}
        onSelect={handleYearChange}
        width={80}
      />
    </View>
  );
};

// Time picker wheel (Hour/Minute)
interface TimePickerWheelProps {
  hour: number;
  minute: number;
  onTimeChange: (hour: number, minute: number) => void;
}

export const TimePickerWheel: React.FC<TimePickerWheelProps> = ({
  hour,
  minute,
  onTimeChange,
}) => {
  const hours = Array.from({length: 24}, (_, i) => String(i).padStart(2, '0'));
  const minutes = Array.from({length: 60}, (_, i) => String(i).padStart(2, '0'));

  return (
    <View style={styles.datePickerContainer}>
      <DateWheel
        items={hours}
        selectedIndex={hour}
        onSelect={(h) => onTimeChange(h, minute)}
        width={80}
      />
      <Text style={styles.timeSeparator}>:</Text>
      <DateWheel
        items={minutes}
        selectedIndex={minute}
        onSelect={(m) => onTimeChange(hour, m)}
        width={80}
      />
    </View>
  );
};

const styles = StyleSheet.create({
  container: {
    overflow: 'hidden',
    position: 'relative',
  },
  item: {
    justifyContent: 'center',
    alignItems: 'center',
  },
  itemText: {
    ...typography.h3,
    color: colors.text.secondary,
  },
  itemTextSelected: {
    ...typography.h2,
    color: colors.primary,
    fontWeight: '700',
  },
  selectionHighlight: {
    position: 'absolute',
    left: 0,
    right: 0,
    backgroundColor: colors.primary + '08',
    borderTopWidth: 1,
    borderBottomWidth: 1,
    borderColor: colors.primary + '20',
    zIndex: -1,
  },
  datePickerContainer: {
    flexDirection: 'row',
    alignItems: 'center',
    justifyContent: 'center',
    gap: spacing.sm,
  },
  timeSeparator: {
    ...typography.h1,
    color: colors.primary,
    marginBottom: 2,
  },
});
