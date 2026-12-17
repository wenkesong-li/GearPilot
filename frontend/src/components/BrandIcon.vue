<script setup lang="ts">
import type { Vendor } from '../types'
import razer from '../assets/razer.svg'
import logitech from '../assets/logitech.svg'
import steelseries from '../assets/steelseries.svg'
import mchose from '../assets/mchose.png'
import lamzu from '../assets/brands/lamzu.png'
import wobkey from '../assets/brands/wobkey.png'
import thunderobot from '../assets/brands/thunderobot.png'
import cherry from '../assets/brands/cherry.svg'
import vgn from '../assets/brands/vgn.png'
import vxe from '../assets/brands/vxe.png'
import atk from '../assets/brands/atk.png'
import asus from '../assets/brands/asus.svg'
import keychron from '../assets/brands/keychron.png'
import aula from '../assets/brands/aula.svg'
import ajazz from '../assets/brands/ajazz.png'
import dareu from '../assets/brands/dareu.png'
import nuphy from '../assets/brands/nuphy.png'
import rk from '../assets/brands/rk.png'
import epomaker from '../assets/brands/epomaker.svg'
import ikbc from '../assets/brands/ikbc.png'
import lofree from '../assets/brands/lofree.png'
import redragon from '../assets/brands/redragon.png'
import msi from '../assets/brands/msi.svg'
import akko from '../assets/brands/akko.png'
import monsgeek from '../assets/brands/monsgeek.svg'
import cidoo from '../assets/brands/cidoo.png'
import weikav from '../assets/brands/weikav.png'
import meletrix from '../assets/brands/meletrix.png'

defineProps<{ vendor: Vendor }>()
const icons: Record<Exclude<Vendor, 'generic'>, string> = {
  razer, logitech, mchose, steelseries,
  lamzu, wobkey, thunderobot, cherry, vgn, vxe, atk, asus, keychron, aula, ajazz, dareu,
  nuphy, rk, epomaker, ikbc, lofree, redragon, msi, akko, monsgeek, cidoo, weikav, meletrix,
}
</script>

<template>
  <span class="brand-mark" :class="vendor" aria-hidden="true">
    <img v-if="vendor !== 'generic'" :src="icons[vendor]" alt="">
    <svg v-else viewBox="0 0 36 36" focusable="false">
      <rect x="3" y="6" width="30" height="24" rx="6" fill="none" stroke="currentColor" stroke-width="2.5"/>
      <path d="M10 18h.1m7.9 0h.1m7.9 0h.1" stroke="currentColor" stroke-width="4" stroke-linecap="round"/>
    </svg>
  </span>
</template>

<style scoped>
.brand-mark { width:1em; height:1em; display:inline-flex; align-items:center; overflow:hidden; flex:none; }
img, svg { display:block; width:100%; flex:none; }
img { max-height:100%; object-fit:contain; }
.mchose img { width:500%; max-width:none; max-height:none; }
.cherry { justify-content:flex-end; }
.cherry img { width:540%; margin-right:4%; max-width:none; max-height:none; }
.monsgeek img { width:740%; max-width:none; max-height:none; margin-left:-31%; }
.thunderobot img { margin-left:9%; width:675%; max-width:none; }
:global(html[data-theme=light] .brand-mark.thunderobot img) { filter:brightness(.68); }
.vxe { justify-content:center; }
.vxe img { width:330%; max-width:none; filter:contrast(1.6); mix-blend-mode:screen; }
:global(html[data-theme=light] .brand-mark.vxe img) { filter:contrast(1.6) invert(1); mix-blend-mode:multiply; }
.akko img { filter:brightness(1.75); }
:global(html[data-theme=light] .brand-mark.akko img) { filter:none; }
.nuphy img { border-radius:20%; }
:is(.steelseries,.mchose,.asus,.vgn,.ikbc,.monsgeek,.epomaker,.lamzu,.aula) img {
  filter:brightness(0) invert(94%);
}
:global(html[data-theme=light] .brand-mark:is(.steelseries,.mchose,.asus,.vgn,.ikbc,.monsgeek,.epomaker,.lamzu,.aula) img) {
  filter:brightness(0) invert(15%);
}
.cherry img, .redragon img, .msi img, .cidoo img, .ajazz img { filter:brightness(1.35); }
:global(html[data-theme=light] .brand-mark:is(.cherry,.redragon,.msi,.cidoo,.ajazz) img) { filter:none; }
.razer img { filter: brightness(0) saturate(100%) invert(88%) sepia(41%) saturate(1080%) hue-rotate(56deg); }
.logitech img { filter: brightness(0) saturate(100%) invert(78%) sepia(51%) saturate(772%) hue-rotate(159deg); }
:global(html[data-theme=light] .brand-mark.razer img) { filter:brightness(0) saturate(100%) invert(39%) sepia(67%) saturate(924%) hue-rotate(86deg); }
:global(html[data-theme=light] .brand-mark.logitech img) { filter:brightness(0) saturate(100%) invert(32%) sepia(91%) saturate(1050%) hue-rotate(171deg); }
</style>
