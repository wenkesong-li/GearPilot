import { expect, test } from 'bun:test'
import { brands, findBrands } from '../src/brandCatalog'
import { vendorNames } from '../src/types'
import { isSnapshot } from '../src/api'
import { deviceReport } from '../src/display'
import { device, snapshot } from './fixtures'

test('品牌搜索支持中英文、大小写和设备类型，目录覆盖全部品牌', () => {
  expect(brands.map(b => b.vendor).sort()).toEqual(Object.keys(vendorNames).sort())
  expect(findBrands('keyboard', 'F 75').map(b => b.vendor)).toContain('aula')
  expect(findBrands('keyboard', '黑爵').map(b => b.vendor)).toEqual(['ajazz'])
  expect(findBrands('keyboard', 'mx keys').map(b => b.vendor)).toEqual(['logitech'])
  expect(findBrands('mouse', 'MX Keys')).toEqual([])
  expect(findBrands('mouse', 'Keris').map(b => b.vendor)).toContain('asus')
  expect(findBrands('keyboard', 'GPW')).toEqual([])
  for (const model of ['GPW1', 'GPW2', 'GPW3', 'GPW4', 'GPW5']) {
    expect(findBrands('mouse', model).map(b => b.vendor)).toContain('logitech')
  }
  for (const model of ['雷神', 'ThundeRobot', 'ML9 Mini', 'X7s']) {
    expect(findBrands('mouse', model).map(b => b.vendor)).toContain('thunderobot')
  }
  expect(findBrands('keyboard', 'VIC68 SE').map(b => b.vendor)).toContain('thunderobot')
})

test('混合键盘报告只接收只读电量，未知蓝牙 VID 不推断品牌或板载管理', () => {
  const keys = brands.filter(b => b.keyboard).map(({ vendor }) => {
    const d = device(vendor)
    d.vendor = vendor
    d.kind = 'keyboard'
    d.dpi.x = d.dpi.y = d.rate.hz = null
    d.vid = d.pid = 0
    d.capabilities.dpiRanges = []
    d.capabilities.pollRates = []
    d.capabilities.dpiReadOnly = d.capabilities.rateReadOnly = true
    return d
  })
  expect(isSnapshot(snapshot([device(), ...keys]))).toBe(true)
  const d = keys.find(k => k.vendor === 'generic')!
  expect(deviceReport(d).fields[1]?.value).toBe('系统未提供')
  d.vid = 0x046a
  d.pid = 0x01db
  expect(JSON.stringify(deviceReport(d))).not.toContain('MX 8.3')
  d.capabilities.dpiReadOnly = false
  expect(isSnapshot(snapshot([d]))).toBe(false)
})

test('新增型号、USB 标识与设备类型筛选', () => {
  expect(findBrands('mouse', '373B:127E').map(b => b.vendor)).toEqual(['atk'])
  expect(findBrands('mouse', 'R1SE+ Silent')[0]?.mouse).toContain('VXE R1SE+ Silent')
  expect(findBrands('keyboard', 'Kick75 IO').map(b => b.vendor)).toEqual(['nuphy'])
  expect(findBrands('keyboard', '373B:127E')).toEqual([])
})
