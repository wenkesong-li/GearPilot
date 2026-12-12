<script setup lang="ts">
import type { Vendor } from '../types'
import razer from '../assets/razer.svg'
import logitech from '../assets/logitech.svg'
import steelseries from '../assets/steelseries.svg'
import mchose from '../assets/mchose.png'

defineProps<{ vendor: Vendor }>()
const icons = { razer, logitech, mchose, steelseries }
</script>

<template>
  <span class="brand-mark" :class="vendor" aria-hidden="true"><img :src="icons[vendor]" alt=""></span>
</template>

<style scoped>
.brand-mark { width: 1em; height: 1em; display: inline-grid; align-items: center; overflow: hidden; flex: none; }
img { display: block; width: 100%; filter: brightness(0) invert(94%); }
.razer img { filter: brightness(0) saturate(100%) invert(88%) sepia(41%) saturate(1080%) hue-rotate(56deg); }
.logitech img { filter: brightness(0) saturate(100%) invert(78%) sepia(51%) saturate(772%) hue-rotate(159deg); }
.mchose img { width: 500%; max-width: none; }
:global(html[data-theme=light] .brand-mark.steelseries img), :global(html[data-theme=light] .brand-mark.mchose img) { filter:none; }
:global(html[data-theme=light] .brand-mark.razer img) { filter:brightness(0) saturate(100%) invert(39%) sepia(67%) saturate(924%) hue-rotate(86deg); }
:global(html[data-theme=light] .brand-mark.logitech img) { filter:brightness(0) saturate(100%) invert(32%) sepia(91%) saturate(1050%) hue-rotate(171deg); }
</style>
