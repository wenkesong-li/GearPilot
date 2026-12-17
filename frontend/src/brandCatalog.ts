import lamzuModels from '../../go/lamzu_models.json'
import atkPowerModels from '../../go/atk_power_models.json'
import { vendorNames, type Vendor } from './types'

type Support = { vendor: Vendor; title: string; keyboard?: string; mouse?: string }
export type Filter = 'all' | 'keyboard' | 'mouse'

export const brands: Support[] = [
  { vendor: 'cherry', title: 'CHERRY', keyboard: 'MX 8.3 TKL 无线接收器支持电量、改键、灯光和宏。MX 8.2 Xaga、MX 10.1、MX 2.0S 和 3.0S 无线版仅监测电量。' },
  { vendor: 'wobkey', title: 'WOBKEY', keyboard: 'Rainy75 V2 有线与 2.4G 接收器，实验性电量监测。' },
  { vendor: 'thunderobot', title: 'ThundeRobot', keyboard: 'VIC68 SE 8K、VIC68 SE Pro 8K 和带雷神标识的 USB 键盘可识别。蓝牙电量取决于 Windows。', mouse: 'ML6 Lite、ML6 Pro、ML8 / ML8 4K、ML9 Mini 8K 实验性电量读取。X7s、X7s Pro、X7s Pro Ultra、MLX 凌、ML9 Air 仅识别。' },
  { vendor: 'logitech', title: 'Logitech', keyboard: 'MX Keys、MX Mechanical 等提供 HID++ 电量接口的键盘。支持 Bolt、Unifying、LIGHTSPEED 接收器和部分直连。', mouse: 'GPW1（G PRO Wireless）、GPW2（PRO X SUPERLIGHT）、GPW3（SUPERLIGHT 2）、GPW4（PRO 2 LIGHTSPEED、SUPERLIGHT 2c、SUPERLIGHT 2 DEX）、GPW5（PRO X2 SUPERSTRIKE）、G502、G703 等。GPW2 可切换板载档位。GPW1 至 GPW4 需确认型号和模式接口后才能切换到主机模式。GPW5 只读。' },
  { vendor: 'razer', title: 'Razer', keyboard: 'BlackWidow V3 Pro、V3 / V4 Mini、V4 TKL 与低矮版、DeathStalker V2 Pro 和 TKL、Joro、Pro Type Ultra。', mouse: '毒蝰、炼狱蝰蛇、巴塞利斯蛇等。电量、DPI 和回报率因型号而异。' },
  { vendor: 'asus', title: 'ASUS ROG', keyboard: 'Azoth、Azoth X / Extreme、Falchion、Strix Scope II 96、Claymore II 等。OMNI 接收器可分别读取键鼠电量。', mouse: 'Harpe Ace、Keris、Gladius III、Chakram、Spatha X、Pugio II、TUF M4 等，按接口读取电量。' },
  { vendor: 'mchose', title: 'MCHOSE', keyboard: 'G75 V2 有线版接口 3837:2021 支持板载管理。G75 V2、G87 V2、K99 V3、Mix 87-III、G75 Pro V2 等匹配接收器可读电量。K87S 不适用。', mouse: 'A7 Pro、A7 V2 / V3、L7、K7 等部分型号可读电量、DPI 和回报率。部分 A5、G3 仅可读电量。' },
  { vendor: 'aula', title: 'AULA', keyboard: 'F75 有线接口 258A:010C 支持板载管理。F75、F87 Pro、F99 / Pro、F108 Pro、F87 Pro V2C 部分接收器可读电量。' },
  { vendor: 'ajazz', title: 'AJAZZ', keyboard: 'AK820 Pro 美式布局的 2.4G 接收器 0C45:FDFD 支持板载管理。AK820 MAX、AK980 V2 等匹配接收器可读电量。' },
  { vendor: 'keychron', title: 'Keychron', keyboard: 'K5 Max、Q6 Ultra 8K 的部分固件支持 USB 或 Link 电量查询。其他型号可尝试蓝牙连接。', mouse: 'M1、M2 / mini、M3 / mini、M6、M7 的部分 1K Link 接收器可读电量。' },
  { vendor: 'atk', title: 'ATK', keyboard: 'V75X、A87 Pro、A98 Pro、YOGO 75 Pro。', mouse: 'A9 Air 大师版+ 支持电量查询，匹配的接口可设置 DPI 和回报率。F1、X1、Z1、U2、A9、Y9、ZERO 和部分 8K 接收器可查电量。' },
  { vendor: 'lamzu', title: 'LAMZU', mouse: '玛雅 Maya、Maya X、Maya M、亚特兰蒂斯 Atlantis、荆棘 Thorn、保罗 Paro、Inca、Tachi、Orcus 等系列。指定 USB 有线和 1K / 4K / 8K 接收器可读电量与充电状态。通过设备和配置校验后，可修改当前档位 DPI 和回报率。可选范围取决于型号和连接方式。' },
  { vendor: 'vgn', title: 'VGN', keyboard: 'N75 Pro、S99、V98 Pro / V2、VXE75 / V2 有线与无线版。V98 Pro V3、V87 V2、N75 V2、V108 接收器。', mouse: '蜻蜓 F1 Pro 支持切档和自定义 DPI。F2 Master+ 可读 DPI 和回报率，F2 Ultra+ 可查电量。蜻蜓 3、King 等部分型号可读电量。' },
  { vendor: 'vxe', title: 'VXE', keyboard: 'V75X、V87 / V87 RGB，按产品名和接口识别。', mouse: 'G1 / G2 3311 NearLink、R1 Ultra 实验性电量读取。R1 SE、R1 SE+ 指定 2.4G 接收器可调 DPI 和回报率。R1、R1 Pro / Pro Max、MAD R、R1 NK、R1SE+ Silent 和 V3 NK 等部分型号可读电量。' },
  { vendor: 'steelseries', title: 'SteelSeries', keyboard: 'Apex Pro Mini Wireless 和 Apex Pro TKL Wireless。仅在接收器提供电量报告时显示。', mouse: 'Aerox、Prime 和 Rival 部分型号可读电量和充电状态。' },
  { vendor: 'dareu', title: 'DAREU', keyboard: 'EK75 Pro，有线或无线接收器。', mouse: 'A980 Pro，有线或无线接收器可读电量。' },
  { vendor: 'nuphy', title: 'NuPhy', keyboard: 'Air75 V2、Halo75 V2、Kick75 IO 的匹配接收器，以及 WH80 的有线和接收器接口可查电量。' },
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
  { vendor: 'generic', title: '通用键鼠', keyboard: 'SONiX 接口的 NUT65、Spade65、IO Custom 68、Essential75、Linky87 / RS 8、W-SOFLE、Vortex NS75、SKN Qinglong 和 Lemokey Link。Windows 蓝牙支持系统能识别类型并提供电量的其他蓝牙键盘。', mouse: '系统能识别类型并提供电量的其他蓝牙鼠标。' },
]

function normalize(text: string) {
  return text.toLowerCase().replace(/[\s./_-]/g, '')
}

export function findBrands(filter: Filter, query: string) {
  const search = normalize(query)
  const matches = filter === 'keyboard' || !search ? [] : Object.entries(atkPowerModels)
    .filter(([pid, name]) => normalize(name).includes(search) || search === pid || search === '373b:' + pid)
    .map(([, name]) => name)
  if (filter !== 'keyboard' && search && search !== 'lamzu') {
    for (const model of lamzuModels) {
      const ids = [...(model.wired ?? []), ...(model.receivers ?? [])]
      const name = 'LAMZU ' + model.name
      if (normalize(name).includes(search) || ids.some(id => id === search || id.slice(5) === search)) {
        matches.push(name)
      }
    }
  }
  return brands.map(b => {
    const models = [...new Set(matches.filter(name => name.toLowerCase().startsWith(b.vendor + ' ')))]
    if (!models.length || search === b.vendor) return b
    const list = models.slice(0, 5).join('、')
    return { ...b, mouse: b.mouse + ' 匹配型号：' + list + (models.length > 5 ? ' 等 ' + models.length + ' 款。' : '。') }
  }).filter(b => {
    if (filter !== 'all' && !b[filter]) return false
    return matches.some(name => name.toLowerCase().startsWith(b.vendor + ' ')) || [b.title, vendorNames[b.vendor], filter !== 'mouse' && b.keyboard, filter !== 'keyboard' && b.mouse]
      .some(v => v && normalize(v).includes(search))
  })
}
