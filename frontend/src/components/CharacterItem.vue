<script setup>
import { reactive, computed, ref, onMounted, onUnmounted } from 'vue'
import { Events } from '@wailsio/runtime'
// assets
import niko from '../assets/metadatas/character/niko'
import en from '../assets/metadatas/character/en'

const character = reactive({
  skin: 'niko',
  walking: false,
  facing: 'front'
})
onMounted(() => {
  Events.On('character.skin', (event) => character.skin = event.data)
  Events.On('character.walking', (event) => character.walking = event.data)
  Events.On('character.facing', (event) => character.facing = event.data)
})
onUnmounted(() => {
  Events.Off('character.skin')
  Events.Off('character.walking')
  Events.Off('character.facing')
})

const metadata = computed(() => {
  switch (character.skin) {
    case 'niko':
      return niko
    
    case 'en':
      return en
  }
})

let player
const index = ref(0)
onMounted(() => {
  player = setInterval(() => {
    if (character.walking) {
      index.value = (index.value + 1) % metadata.value.frames.length
    } else {
      index.value = 0
    }
  }, 200)
})
onUnmounted(() => {
  clearInterval(player)
})

const src = computed(() => `/character/${character.skin}.png`)
const style = computed(() => {
  const frame = metadata.value.frames[index.value]
  const facing = metadata.value.facings[character.facing]
  return {
    transform: `translate(${frame}px, ${facing}px)`,
  }
})
</script>

<template>
  <img :src="src" :style="style" />
</template>
