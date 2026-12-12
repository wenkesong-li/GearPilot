import type { GlobalThemeOverrides } from 'naive-ui'

export const mouseTheme: GlobalThemeOverrides = {
  common: {
    fontFamily: '"Mouse UI Sans", "Microsoft YaHei UI", sans-serif',
    fontFamilyMono: '"Mouse UI Sans", "Microsoft YaHei UI", sans-serif',
    fontSize: '14px', fontSizeMini: '12px', fontSizeTiny: '12px', fontSizeSmall: '14px', fontSizeMedium: '14px',
    primaryColor: '#87baff', primaryColorHover: '#a4ceff', primaryColorPressed: '#619efb', primaryColorSuppl: '#87baff',
    successColor: '#65dfbf', warningColor: '#efbd79', errorColor: '#f19c98', infoColor: '#87baff',
    textColorBase: '#f2f6ff', textColor1: '#f2f6ff', textColor2: '#d5e2f5', textColor3: '#a6b7cf',
    bodyColor: '#0d1526', cardColor: '#162238', modalColor: '#162238', popoverColor: '#1c2d49',
    inputColor: '#0e192d', tableColor: '#162238', actionColor: '#0d1526', borderColor: '#354967', dividerColor: '#2b3b56',
    hoverColor: '#203b65', borderRadius: '6px', borderRadiusSmall: '4px',
    heightMini: '24px', heightTiny: '28px', heightSmall: '32px', heightMedium: '38px', heightLarge: '44px',
  },
  Button: { fontWeight: '500', borderRadiusMedium: '6px', borderRadiusSmall: '6px', textColorPrimary: '#071934', textColorHoverPrimary: '#071934', textColorPressedPrimary: '#071934', textColorFocusPrimary: '#071934', colorDisabledPrimary: '#24344e', textColorDisabledPrimary: '#a6b7cf', borderDisabledPrimary: '1px solid #354967', opacityDisabled: '1' },
  Input: { fontSizeSmall: '16px', fontSizeMedium: '17px', borderRadius: '6px', boxShadowFocus: '0 0 0 2px #87baff22' },
  Radio: { fontSizeSmall: '14px', buttonColorActive: '#203b65', buttonTextColorActive: '#87baff', buttonBorderColorActive: '#87baff' },
  Card: { paddingSmall: '16px', titleFontSizeSmall: '16px', titleFontWeight: '600', borderRadius: '9px', boxShadow: 'none' },
  Popover: { padding: '12px', borderRadius: '8px', boxShadow: '0 6px 24px #0004' },
  Tag: { heightSmall: '22px', fontSizeSmall: '12px', borderRadius: '4px' },
  Pagination: { fontSizeSmall: '12px', itemSizeSmall: '28px' },
  Progress: { fillColor: '#87baff', railColor: '#39423f' },
}
