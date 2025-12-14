<script setup>
import { ref, onMounted } from 'vue'

const apiStatus = ref('checking...')

onMounted(async () => {
  try {
    const response = await fetch('http://localhost:8080/health')
    const data = await response.json()
    apiStatus.value = data.message
  } catch (error) {
    apiStatus.value = 'Backend connection failed'
  }
})
</script>

<template>
  <div id="app">
    <h1>Task Control App</h1>
    <p>Backend Status: {{ apiStatus }}</p>
  </div>
</template>

<style scoped>
#app {
  font-family: Avenir, Helvetica, Arial, sans-serif;
  text-align: center;
  color: #2c3e50;
  margin-top: 60px;
}

h1 {
  color: #42b983;
}
</style>
