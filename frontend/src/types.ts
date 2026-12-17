import type { KeyboardCommand, KeyboardState } from './keyboard'
import type { Board, BoardCommand, BoardReply } from './board75'
export const vendorNames = {
  wobkey: 'WOBKEY', thunderobot: '雷神', cherry: '樱桃', razer: '雷蛇', logitech: '罗技', mchose: '迈从', steelseries: '赛睿',
  lamzu: '兰族', vgn: 'VGN', vxe: 'VXE', atk: 'ATK', asus: '华硕', keychron: 'Keychron', aula: '狼蛛',
  ajazz: '黑爵', dareu: '达尔优', nuphy: 'NuPhy', rk: 'RK', epomaker: 'EPOMAKER',
  ikbc: 'iKBC', lofree: '洛斐', redragon: '红龙', msi: '微星', akko: 'Akko',
  monsgeek: 'MonsGeek', cidoo: 'CIDOO', weikav: 'WEIKAV', meletrix: 'Meletrix', generic: '通用',
} as const
export type Vendor = keyof typeof vendorNames
export interface DPIRange { min: number; max: number; step: number }
export interface Capabilities {
  controlMode?: 'host' | 'onboard'
  dpiStages?: number[]
  battery: boolean
  dpiRanges: DPIRange[]
  separateAxes: boolean
  pollRates: number[]
  dpiReadOnly: boolean
  rateReadOnly: boolean
  batteryReason: string
  dpiReason: string
  rateReason: string
}
export interface MouseDevice {
  board?: Board
  kind?: 'mouse' | 'keyboard'
  id: string
  name: string
  vendor: Vendor
  connection: string
  vid: number
  pid: number
  status: 'online' | 'unavailable' | 'identified'
  battery: {
    percent: number | null
    level: string
    voltageMV: number | null
    charging: boolean | null
    chargeText: string
    error: string
  }
  dpi: { x: number | null; y: number | null; error: string }
  rate: { hz: number | null; error: string }
  capabilities: Capabilities
  notes: string[]
}
export interface Snapshot { resolved?: { from: string; to: string }; version: string; scannedAt: string; devices: MouseDevice[] }
export interface Mutation { message: string; changed: boolean; device: MouseDevice }
export interface Appearance {
  theme: 'system' | 'light' | 'dark'
  accent: 'ocean' | 'orange' | 'violet' | 'jade'
  style: 'minimal' | 'soft'
}
export interface Preferences extends Appearance {
  dpiPresets?: number[] | null
  startup: boolean
  tray: boolean
  taskbar: boolean
  keepTaskbar: boolean
  autoUpdate: boolean
  strip: 'off' | 'auto' | 'left' | 'right'
  stripAll: boolean
  trayEach: boolean
  trayNumber: boolean
  badge: boolean
  progress: boolean
  refresh: boolean
  threshold: number
  close: 'minimize' | 'ask' | 'tray' | 'exit'
}
export type UpdateAction = 'updateStatus' | 'checkUpdate' | 'downloadUpdate' | 'cancelUpdate' | 'installUpdate' | 'openReleases'
export type ShellCommand = UpdateAction | 'preferences' | 'savePreferences' | 'openAuthor' | 'openRepository' | 'monitor' | 'hide' | 'minimize' | 'exit'
export interface ProfileValues { x: number; y: number; rate: number }
export interface MouseProfile extends ProfileValues { note: string; savedAt: string }
export type ProfileAction = 'profiles' | 'saveProfile' | 'editProfile' | 'deleteProfile'
export interface MouseAPI {
  onboard?(deviceId: string, board: BoardCommand): Promise<BoardReply>
  keyboard?(deviceId: string, keyboard: KeyboardCommand): Promise<KeyboardState>
  history?(deviceId: string, action: ProfileAction, profile?: ProfileValues, note?: string): Promise<MouseProfile[]>
  restoreProfile?(deviceId: string, profile: ProfileValues): Promise<Mutation>
  shell?(action: ShellCommand, preferences?: Preferences, deviceId?: string): Promise<unknown>
  setMode?(deviceId: string, mode: 'host' | 'onboard'): Promise<Snapshot>
  scan(): Promise<Snapshot>
  setDPI(deviceId: string, x: number, y: number): Promise<Mutation>
  setRate(deviceId: string, rate: number): Promise<Mutation>
  dispose?(): void
}
export type MouseRequest =
  | { id: string; action: 'onboard'; deviceId: string; board: BoardCommand }
  | { id:string; action:'keyboard'; deviceId:string; keyboard:KeyboardCommand }
  | { id: string; action: ProfileAction | 'restoreProfile'; deviceId: string; profile?: ProfileValues & { note?: string } }
  | { id: string; action: ShellCommand; preferences?: Preferences; deviceId?: string }
  | { id: string; action: 'hostMode' | 'onboardMode'; deviceId: string }
  | { id: string; action: 'scan' }
  | { id: string; action: 'setDPI'; deviceId: string; x: number; y: number }
  | { id: string; action: 'setRate'; deviceId: string; rate: number }
export interface NativeResponse { id: string; result?: unknown; error?: string }
declare global {
  interface Window { mouseNativeSubmit?: (request: MouseRequest) => Promise<boolean> }
}
