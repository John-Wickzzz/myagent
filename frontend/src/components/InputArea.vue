<template>
  <div class="input-area">
    <el-input
      v-model="input"
      placeholder="输入消息..."
      :disabled="loading"
      @keyup.enter="handleSend"
      type="textarea"
      :rows="2"
      resize="none"
    />
    <el-button 
      type="primary" 
      :loading="loading" 
      @click="handleSend" 
      :disabled="!input.trim()"
    >
      发送
    </el-button>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'

const props = defineProps<{ loading: boolean }>()
const emit = defineEmits<{ send: [content: string] }>()

const input = ref('')

const handleSend = () => {
  const content = input.value.trim()
  if (content && !props.loading) {
    emit('send', content)
    input.value = ''
  }
}
</script>

<style scoped>
.input-area { 
  display: flex; 
  gap: 12px; 
  padding: 16px; 
  border-top: 1px solid #eee; 
  background: #fff; 
}
.input-area :deep(.el-input__wrapper) {
  border-radius: 12px;
}
.el-button {
  min-width: 80px;
  border-radius: 12px;
}
</style>