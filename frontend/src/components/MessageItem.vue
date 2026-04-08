<template>
  <div class="message" :class="message.role">
    <div class="bubble">
      <div class="content">{{ message.content }}</div>
      <div class="time">{{ formatTime(message.created_at) }}</div>
      <span v-if="message.streaming" class="cursor">▋</span>
    </div>
  </div>
</template>

<script setup lang="ts">
interface Props {
  message: {
    role: 'user' | 'assistant'
    content: string
    created_at: string
    streaming?: boolean
  }
}
defineProps<Props>()

const formatTime = (ts: string) => {
  if (!ts) return ''
  const date = new Date(ts)
  if (isNaN(date.getTime())) return ''
  return date.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit' })
}
</script>

<style scoped>
.message { 
  display: flex; 
  margin: 8px 0; 
}
.message.user { 
  justify-content: flex-end; 
}
.message.assistant { 
  justify-content: flex-start; 
}
.bubble { 
  max-width: 70%; 
  padding: 10px 14px; 
  border-radius: 12px; 
  background: #f0f0f0;
  position: relative;
}
.user .bubble { 
  background: #95ec69; 
}
.content { 
  line-height: 1.6;
  word-wrap: break-word;
}
.time { 
  font-size: 12px; 
  color: #999; 
  margin-top: 4px; 
  text-align: right; 
}
.cursor {
  animation: blink 1s infinite;
  margin-left: 2px;
}
@keyframes blink {
  0%, 100% { opacity: 1; }
  50% { opacity: 0; }
}
</style>