import {Platform} from 'react-native';

const fontFamily = {
  spaceGrotesk: {
    bold: Platform.select({ios: 'SpaceGrotesk-Bold', android: 'SpaceGrotesk-Bold'})!,
    semiBold: Platform.select({ios: 'SpaceGrotesk-SemiBold', android: 'SpaceGrotesk-SemiBold'})!,
    medium: Platform.select({ios: 'SpaceGrotesk-Medium', android: 'SpaceGrotesk-Medium'})!,
    regular: Platform.select({ios: 'SpaceGrotesk-Regular', android: 'SpaceGrotesk-Regular'})!,
  },
  inter: {
    bold: Platform.select({ios: 'Inter-Bold', android: 'Inter-Bold'})!,
    semiBold: Platform.select({ios: 'Inter-SemiBold', android: 'Inter-SemiBold'})!,
    medium: Platform.select({ios: 'Inter-Medium', android: 'Inter-Medium'})!,
    regular: Platform.select({ios: 'Inter-Regular', android: 'Inter-Regular'})!,
  },
};

export const typography = {
  h1: {
    fontFamily: fontFamily.spaceGrotesk.bold,
    fontSize: 28,
    lineHeight: 34,
  },
  h2: {
    fontFamily: fontFamily.spaceGrotesk.semiBold,
    fontSize: 22,
    lineHeight: 28,
  },
  h3: {
    fontFamily: fontFamily.spaceGrotesk.medium,
    fontSize: 18,
    lineHeight: 24,
  },
  h4: {
    fontFamily: fontFamily.spaceGrotesk.medium,
    fontSize: 16,
    lineHeight: 22,
  },
  body: {
    fontFamily: fontFamily.inter.regular,
    fontSize: 16,
    lineHeight: 24,
  },
  bodyMedium: {
    fontFamily: fontFamily.inter.medium,
    fontSize: 16,
    lineHeight: 24,
  },
  bodySmall: {
    fontFamily: fontFamily.inter.regular,
    fontSize: 14,
    lineHeight: 20,
  },
  caption: {
    fontFamily: fontFamily.inter.medium,
    fontSize: 12,
    lineHeight: 16,
  },
  label: {
    fontFamily: fontFamily.inter.semiBold,
    fontSize: 14,
    lineHeight: 20,
  },
  button: {
    fontFamily: fontFamily.inter.semiBold,
    fontSize: 16,
    lineHeight: 22,
  },
} as const;

export {fontFamily};
export type Typography = typeof typography;
