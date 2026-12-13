<script setup lang="ts">
import type { Vendor } from '../types'
import razer from '../assets/razer.svg'
import logitech from '../assets/logitech.svg'
import steelseries from '../assets/steelseries.svg'
import mchose from '../assets/mchose.png'

defineProps<{ vendor: Vendor }>()
const icons: Partial<Record<Vendor, string>> = { razer, logitech, mchose, steelseries }
const initials: Partial<Record<Vendor, string>> = {
  wobkey: 'W', thunderobot: 'TR', keychron: 'K', aula: 'AU', ajazz: 'AJ', epomaker: 'EP', nuphy: 'Nu', ikbc: 'iK',
  lofree: 'Lo', weikav: 'W', cidoo: 'C', monsgeek: 'MG', meletrix: 'M', redragon: 'RD',
  dareu: 'D', asus: 'AS', msi: 'MSI', akko: 'Ak', rk: 'RK',
}
</script>

<template>
  <span class="brand-mark" :class="vendor" aria-hidden="true">
    <svg v-if="vendor === 'cherry'" viewBox="0 0 36 36" focusable="false">
      <rect x="2" y="8" width="32" height="20" rx="4" fill="none" stroke="currentColor" stroke-width="2.5"/>
      <path d="M7 14h1m4 0h1m4 0h1m4 0h1m4 0h1M7 18.5h1m4 0h1m4 0h1m4 0h1m4 0h1M12 23h11"
        stroke="currentColor" stroke-width="2.4" stroke-linecap="round"/>
    </svg>
    <img v-else-if="icons[vendor]" :src="icons[vendor]" alt="">
    <svg v-else-if="vendor === 'generic'" viewBox="0 0 36 36" focusable="false">
      <rect x="3" y="6" width="30" height="24" rx="6" fill="none" stroke="currentColor" stroke-width="2.5"/>
      <path d="M10 18h.1m7.9 0h.1m7.9 0h.1" stroke="currentColor" stroke-width="4" stroke-linecap="round"/>
    </svg>
    <svg v-else-if="initials[vendor]" viewBox="0 0 36 36" focusable="false">
      <rect x="1" y="1" width="34" height="34" rx="9" fill="var(--mc-tint)"/>
      <text class="initial" x="18" y="24" text-anchor="middle">{{ initials[vendor] }}</text>
    </svg>
    <svg v-else viewBox="0 0 36 36" focusable="false">
      <text x="18" y="23" text-anchor="middle" textLength="32" lengthAdjust="spacingAndGlyphs">{{ vendor.toUpperCase() }}</text>
    </svg>
  </span>
</template>

<style scoped>
.brand-mark { width: 1em; height: 1em; display: inline-grid; align-items: center; overflow: hidden; flex: none; }
img { display: block; width: 100%; filter: brightness(0) invert(94%); }
svg { width:100%; fill:currentColor; }
text { font: italic 900 15px 'Segoe UI', sans-serif; letter-spacing:-.5px; }
.initial { fill:var(--mc-accent); font:700 17px 'Segoe UI', sans-serif; }
.msi .initial { font-size:14px; }
.cherry { color:#ff8799; line-height:1; }
.cherry svg { display:block; height:100%; }
:global(html[data-theme=light] .brand-mark.cherry) { color:#be2645; }
.vgn { color:#6adaca; }
.vxe { color:#ff9f81; }
.atk { color:#cbabff; }
:global(html[data-theme=light] .brand-mark.vgn) { color:#087568; }
:global(html[data-theme=light] .brand-mark.vxe) { color:#b64223; }
:global(html[data-theme=light] .brand-mark.atk) { color:#6c46b0; }
.razer img { filter: brightness(0) saturate(100%) invert(88%) sepia(41%) saturate(1080%) hue-rotate(56deg); }
.logitech img { filter: brightness(0) saturate(100%) invert(78%) sepia(51%) saturate(772%) hue-rotate(159deg); }
.mchose img { width: 500%; max-width: none; }
:global(html[data-theme=light] .brand-mark.steelseries img), :global(html[data-theme=light] .brand-mark.mchose img) { filter:none; }
:global(html[data-theme=light] .brand-mark.razer img) { filter:brightness(0) saturate(100%) invert(39%) sepia(67%) saturate(924%) hue-rotate(86deg); }
:global(html[data-theme=light] .brand-mark.logitech img) { filter:brightness(0) saturate(100%) invert(32%) sepia(91%) saturate(1050%) hue-rotate(171deg); }
</style>
