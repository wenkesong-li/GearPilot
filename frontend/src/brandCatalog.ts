import { vendorNames, type Vendor } from './types'

type Support = { vendor: Vendor; title: string; keyboard?: string; mouse?: string }
export type Filter = 'all' | 'keyboard' | 'mouse'

export const brands: Support[] = [
  { vendor: 'cherry', title: 'CHERRY', keyboard: 'MX 8.3 TKL 无线接收器支持电量、改键、灯光和宏。MX 8.2 Xaga、MX 10.1、MX 2.0S 和 3.0S 无线版仅监测电量。' },
  { vendor: 'logitech', title: 'Logitech', keyboard: 'MX Keys、MX Mechanical 等提供 HID++ 电量接口的键盘。支持 Bolt、Unifying、LIGHTSPEED 接收器和部分直连。', mouse: 'GPW 至 GPW5（PRO X2 SUPERSTRIKE）、G502、G703 等。GPW2 可切换板载档位。GPW2 和 GPW3 支持切换到主机模式设置 DPI。' },
  { vendor: 'razer', title: 'Razer', keyboard: 'BlackWidow V3 Pro、V3 / V4 Mini、V4 TKL 与低矮版、DeathStalker V2 Pro 和 TKL、Joro、Pro Type Ultra。', mouse: '毒蝰、炼狱蝰蛇、巴塞利斯蛇等。电量、DPI 和回报率因型号而异。' },
  { vendor: 'asus', title: 'ASUS ROG', keyboard: 'Azoth、Azoth X / Extreme、Falchion、Strix Scope II 96、Claymore II 等。OMNI 接收器可分别读取键鼠电量。', mouse: 'Harpe Ace、Keris、Gladius III、Chakram、Spatha X、Pugio II、TUF M4 等，按接口读取电量。' },
  { vendor: 'mchose', title: 'MCHOSE', keyboard: 'G75 V2 有线版接口 3837:2021 支持板载管理。G75 V2、G87 V2、K99 V3、Mix 87-III、G75 Pro V2 等匹配接收器可读电量。K87S 不适用。', mouse: 'A7 Pro、A7 V2 / V3、L7、K7 等部分型号可读电量、DPI 和回报率。部分 A5、G3 仅可读电量。' },
  { vendor: 'aula', title: 'AULA', keyboard: 'F75 有线接口 258A:010C 支持板载管理。F75、F87 Pro、F99 / Pro、F108 Pro、F87 Pro V2C 部分接收器可读电量。' },
  { vendor: 'ajazz', title: 'AJAZZ', keyboard: 'AK820 Pro 美式布局的 2.4G 接收器 0C45:FDFD 支持板载管理。AK820 MAX、AK980 V2 等匹配接收器可读电量。' },
  { vendor: 'keychron', title: 'Keychron', keyboard: 'K5 Max、Q6 Ultra 8K 的部分固件支持 USB 或 Link 电量查询。其他型号可尝试蓝牙连接。', mouse: 'M1、M2 / mini、M3 / mini、M6、M7 的部分 1K Link 接收器可读电量。' },
  { vendor: 'atk', title: 'ATK', keyboard: 'V75X、A87 Pro、A98 Pro、YOGO 75 Pro。', mouse: 'F1、X1、A9 和部分 NANO 接收器可读电量。' },
  { vendor: 'vgn', title: 'VGN', keyboard: 'N75 Pro 的 2.4G 接收器。', mouse: '蜻蜓 F1 Pro 支持切档和自定义 DPI。F2 Master+ 可读 DPI 和回报率。蜻蜓 3、King 等部分型号可读电量。' },
  { vendor: 'vxe', title: 'VXE', mouse: 'R1、R1 Pro / Pro Max、MAD R 等部分型号可读电量。' },
  { vendor: 'steelseries', title: 'SteelSeries', keyboard: 'Apex Pro Mini Wireless 和 Apex Pro TKL Wireless。仅在接收器提供电量报告时显示。', mouse: 'Aerox、Prime 和 Rival 部分型号可读电量和充电状态。' },
  { vendor: 'dareu', title: 'DAREU', keyboard: 'EK75 Pro，有线或无线接收器。', mouse: 'A980 Pro，有线或无线接收器可读电量。' },
  { vendor: 'nuphy', title: 'NuPhy', keyboard: 'Air75 V2、Halo75 V2 的匹配接收器。' },
  { vendor: 'rk', title: 'Royal Kludge', keyboard: 'R75 和部分 RK 2.4G 接收器。' },
  { vendor: 'epomaker', title: 'EPOMAKER', keyboard: 'P75、Galaxy100、TIDE 75。' },
  { vendor: 'lofree', title: 'Lofree', keyboard: 'Flow2。' },
  { vendor: 'redragon', title: 'Redragon', keyboard: 'K742B 和部分 CompX 接收器。' },
  { vendor: 'ikbc', title: 'iKBC', keyboard: 'W200 / W210。使用接收器缓存的电量，换电池后可能需要重新插拔。' },
  { vendor: 'msi', title: 'MSI', keyboard: 'FORGE TKL W、FORGE GK600 TKL。' },
  { vendor: 'monsgeek', title: 'MonsGeek', keyboard: 'M1 V5 VIA。' },
  { vendor: 'cidoo', title: 'CIDOO', keyboard: 'QK104 Pro、QK61。' },
  { vendor: 'weikav', title: 'WEIKAV', keyboard: 'Lucky65 V2、MAX102。' },
  { vendor: 'meletrix', title: 'Meletrix', keyboard: 'Zoom75、Zoom64。' },
  { vendor: 'akko', title: 'Akko', mouse: 'V9 Dash Pro、TAN8 Master 和部分 8K 接收器可读电量。' },
  { vendor: 'generic', title: 'Windows 蓝牙', keyboard: '系统能识别类型并提供电量的其他蓝牙键盘。', mouse: '系统能识别类型并提供电量的其他蓝牙鼠标。' },
]

function normalize(text: string) {
  return text.toLowerCase().replace(/[\s./_-]/g, '')
}

export function findBrands(filter: Filter, query: string) {
  const search = normalize(query)
  return brands.filter(b => {
    if (filter !== 'all' && !b[filter]) return false
    return [b.title, vendorNames[b.vendor], filter !== 'mouse' && b.keyboard, filter !== 'keyboard' && b.mouse]
      .some(v => v && normalize(v).includes(search))
  })
}
