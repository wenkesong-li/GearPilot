import type { GlobalThemeOverrides } from 'naive-ui'
import type { Appearance } from './types'

export const defaults: Appearance = { theme: 'system', style: 'minimal', accent: 'ocean' }
export const accents = {
  ocean: { name: '海蓝', dark: '#79c5ff', light: '#0965b6' },
  violet: { name: '鸢尾', dark: '#bba1ff', light: '#7044c2' },
  jade: { name: '青竹', dark: '#6ddbbc', light: '#00785e' },
  orange: { name: '暖橙', dark: '#ff9966', light: '#b4470b' },
}
const night = {
  bg: '#111112', rail: '#171719', panel: '#1b1b1e', ink: '#fafafa', text: '#dedee1', muted: '#aaaab4',
  line: '#2c2c30', border: '#404047', hover: '#252528', track: '#38383d', disabled: '#29292d',
  success: '#79dba8', warning: '#ffb481', error: '#ff9696',
}
const day = {
  bg: '#fdfdfd', rail: '#f4f5f7', panel: '#ffffff', ink: '#18191f', text: '#31343d', muted: '#5c6370',
  line: '#e0e2e7', border: '#c9cdd5', hover: '#e9ecf0', track: '#dfe3e8', disabled: '#eff1f4',
  success: '#087858', warning: '#a5490d', error: '#b72339',
}

export function mouseTheme(a: Appearance, dark: boolean) {
  const soft = a.style === 'soft'
  const base = dark ? night : day
  const accent = accents[a.accent][dark ? 'dark' : 'light']
  const radius = soft ? '12px' : '5px'
  const colors = { ...base, accent, radius, tint: accent + (dark ? '24' : '14') }
  const primaryText = dark ? '#111216' : '#ffffff'
  const overrides: GlobalThemeOverrides = {
    common: {
      fontFamily: '"Mouse UI Sans", "Microsoft YaHei UI", sans-serif',
      fontFamilyMono: '"Mouse UI Sans", "Microsoft YaHei UI", sans-serif',
      fontSizeMini: '12px', fontSizeTiny: '12px', fontSizeSmall: '14px',
      primaryColor: accent, primaryColorHover: accent, primaryColorPressed: accent, primaryColorSuppl: accent,
      successColor: base.success, warningColor: base.warning, errorColor: base.error, infoColor: accent,
      textColorBase: base.ink, textColor1: base.ink, textColor2: base.text, textColor3: base.muted,
      bodyColor: soft ? base.rail : base.bg, cardColor: base.panel, modalColor: base.panel, popoverColor: base.panel,
      inputColor: base.rail, tableColor: base.panel, actionColor: base.bg, borderColor: base.border, dividerColor: base.line,
      hoverColor: colors.tint, borderRadius: radius, borderRadiusSmall: radius,
      heightMini: '24px', heightTiny: '28px', heightSmall: '32px', heightMedium: '38px', heightLarge: '44px',
    },
    Button: { fontWeight: '500', borderRadiusMedium: radius, borderRadiusSmall: radius, textColorPrimary: primaryText,
      textColorHoverPrimary: primaryText, textColorPressedPrimary: primaryText, textColorFocusPrimary: primaryText,
      colorDisabledPrimary: base.disabled, textColorDisabledPrimary: base.muted, borderDisabledPrimary: '1px solid ' + base.border, opacityDisabled: '1' },
    Input: { fontSizeSmall: '16px', fontSizeMedium: '17px', borderRadius: radius, boxShadowFocus: '0 0 0 2px ' + colors.tint },
    Radio: { fontSizeSmall: '14px', buttonColorActive: colors.tint, buttonTextColorActive: accent, buttonBorderColorActive: accent },
    Card: { paddingSmall: '16px', titleFontSizeSmall: '16px', titleFontWeight: '600', borderRadius: soft ? '18px' : '9px', boxShadow: 'none' },
    Tag: { heightSmall: '22px', fontSizeSmall: '12px', borderRadius: radius },
    Pagination: { fontSizeSmall: '12px', itemSizeSmall: '28px' },
  }
  return { colors, overrides }
}
