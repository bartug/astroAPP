import React from 'react';
import {View, StyleSheet, ViewStyle, StatusBar} from 'react-native';
import {useSafeAreaInsets} from 'react-native-safe-area-context';
import {colors} from '../../theme';

interface ScreenProps {
  children: React.ReactNode;
  style?: ViewStyle;
  edges?: ('top' | 'bottom')[];
}

export const Screen: React.FC<ScreenProps> = ({
  children,
  style,
  edges = ['top'],
}) => {
  const insets = useSafeAreaInsets();

  return (
    <View
      style={[
        styles.container,
        edges.includes('top') && {paddingTop: insets.top},
        edges.includes('bottom') && {paddingBottom: insets.bottom},
        style,
      ]}>
      <StatusBar barStyle="dark-content" backgroundColor={colors.background} />
      {children}
    </View>
  );
};

const styles = StyleSheet.create({
  container: {
    flex: 1,
    backgroundColor: colors.background,
  },
});
