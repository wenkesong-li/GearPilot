import type { GlobalThemeOverrides } from 'naive-ui'

export const mouseTheme: GlobalThemeOverrides = {
  common: {
    fontFamily: '"Mouse UI Sans", "Microsoft YaHei UI", sans-serif',
    fontFamilyMono: '"Mouse UI Sans", "Microsoft YaHei UI", sans-serif',
    fontSize: '14px', fontSizeMini: '12px', fontSizeTiny: '12px', fontSizeSmall: '14px', fontSizeMedium: '14px',
    primaryColor: '#ff9966', primaryColorHover: '#ffb48c', primaryColorPressed: '#f88047', primaryColorSuppl: '#ff9966',
    successColor: '#79dba8', warningColor: '#efbd79', errorColor: '#f19c98', infoColor: '#ff9966',
    textColorBase: '#fafafa', textColor1: '#fafafa', textColor2: '#dedee1', textColor3: '#a1a1aa',
    bodyColor: '#111112', cardColor: '#19191b', modalColor: '#19191b', popoverColor: '#202023',
    inputColor: '#171719', tableColor: '#19191b', actionColor: '#111112', borderColor: '#39393e', dividerColor: '#2a2a2d',
    hoverColor: '#3a291f', borderRadius: '6px', borderRadiusSmall: '4px',
    heightMini: '24px', heightTiny: '28px', heightSmall: '32px', heightMedium: '38px', heightLarge: '44px',
  },
  Button: { fontWeight: '500', borderRadiusMedium: '6px', borderRadiusSmall: '6px', textColorPrimary: '#211309', textColorHoverPrimary: '#211309', textColorPressedPrimary: '#211309', textColorFocusPrimary: '#211309', colorDisabledPrimary: '#28282b', textColorDisabledPrimary: '#a1a1aa', borderDisabledPrimary: '1px solid #39393e', opacityDisabled: '1' },
  Input: { fontSizeSmall: '16px', fontSizeMedium: '17px', borderRadius: '6px', boxShadowFocus: '0 0 0 2px #ff996622' },
  Radio: { fontSizeSmall: '14px', buttonColorActive: '#3a291f', buttonTextColorActive: '#ff9966', buttonBorderColorActive: '#ff9966' },
  Card: { paddingSmall: '16px', titleFontSizeSmall: '16px', titleFontWeight: '600', borderRadius: '9px', boxShadow: 'none' },
  Popover: { padding: '12px', borderRadius: '8px', boxShadow: '0 6px 24px #0004' },
  Tag: { heightSmall: '22px', fontSizeSmall: '12px', borderRadius: '4px' },
  Pagination: { fontSizeSmall: '12px', itemSizeSmall: '28px' },
  Progress: { fillColor: '#ff9966', railColor: '#39423f' },
}
