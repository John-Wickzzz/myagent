<template>
  <div class="app">
    <header class="header">🤖 MyAgent 智能助手</header>
    <main class="main">
      <ChatWindow />
    </main>
  </div>
</template>

<script setup lang="ts">
import ChatWindow from './components/ChatWindow.vue'
</script>

<style>
* { margin: 0; padding: 0; box-sizing: border-box; }
body { font-family: sans-serif; }
.app { 
  display: flex; 
  flex-direction: column; 
  height: 100vh; 
}
.header { 
  background: #409eff; 
  color: #fff; 
  padding: 16px 24px; 
  font-size: 18px; 
  font-weight: 600;
  text-align: center;
}
.main { 
  flex: 1; 
  overflow: hidden; 
}
</style>