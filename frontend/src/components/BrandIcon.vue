<script setup lang="ts">
import type { Vendor } from '../types'
import razer from '../assets/razer.svg'
import logitech from '../assets/logitech.svg'
import mchose from '../assets/mchose.png'

defineProps<{ vendor: Vendor }>()
const icons = { razer, logitech, mchose }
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
</style>
