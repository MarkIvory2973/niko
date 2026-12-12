<script setup>
import { onMounted, onUnmounted } from 'vue'
// components
import CharacterItem from './components/CharacterItem.vue'
// assets
import './assets/styles/window.css'
import { ToggleSkin, Walk } from '../bindings/niko/internal/services/character.js'

function handleContextmenu(event) {
  event.preventDefault()
}
async function handleMousedown(event) {
  switch (event.button) {
    case 2:
      await ToggleSkin()
      break
  }
}
async function handleKeydown(event) {
  switch (event.key) {
    case 'ArrowUp':
      await Walk(0, -48)
      break

    case 'ArrowDown':
      await Walk(0, 48)
      break

    case 'ArrowLeft':
      await Walk(-48, 0)
      break

    case 'ArrowRight':
      await Walk(48, 0)
      break
  }
}
onMounted(() => {
  window.addEventListener('contextmenu', handleContextmenu)
  window.addEventListener('mousedown', handleMousedown)
  window.addEventListener('keydown', handleKeydown)
})
onUnmounted(() => {
  window.removeEventListener('contextmenu', handleContextmenu)
  window.removeEventListener('mousedown', handleMousedown)
  window.removeEventListener('keydown', handleKeydown)
})
</script>

<template>
  <CharacterItem />
</template>
