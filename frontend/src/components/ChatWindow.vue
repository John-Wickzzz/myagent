<template>
  <div class="chat">
    <div class="messages" ref="listRef">
      <MessageItem 
        v-for="msg in messages" 
        :key="msg.id" 
        :message="msg" 
      />
      <div v-if="loading" class="thinking">
        <span></span><span></span><span></span>
      </div>
    </div>
    <InputArea :loading="loading" @send="handleSend" />
  </div>
</template>

<script setup lang="ts">
import { ref, nextTick, onMounted } from 'vue'
import { sendMessage, getSessionMessages } from '@/api/agent'
import MessageItem from './MessageItem.vue'
import InputArea from './InputArea.vue'

const sessionId = ref(2)  // MVP 阶段固定会话 ID，后续可从路由参数获取
const messages = ref<any[]>([])
const loading = ref(false)
const listRef = ref<HTMLElement | null>(null)

// 滚动到底部
const scrollToBottom = async () => {
  await nextTick()
  if (listRef.value) {
    listRef.value.scrollTop = listRef.value.scrollHeight
  }
}

// 加载历史消息
const loadHistory = async () => {
  try {
    const res = await getSessionMessages(sessionId.value)
    console.log('📥 历史消息响应:', res.data)
    
    // 兼容不同后端返回格式
    const allMessages = res.data?.data || res.data || []
    console.log('📋 历史消息数量:', allMessages.length)
    
    messages.value = allMessages.map((msg: any) => ({
      ...msg,
      streaming: false,
    }))
    await scrollToBottom()
  } catch (error) {
    console.error('❌ 加载历史消息失败:', error)
  }
}

// 发送消息
const handleSend = async (content: string) => {
  console.log('📤 发送消息:', content)
  
  // 1. 立即显示用户消息（乐观更新）
  const userMsg = {
    id: Date.now(),
    role: 'user' as const,
    content,
    created_at: new Date().toISOString(),
    streaming: false,
  }
  messages.value.push(userMsg)
  await scrollToBottom()
  
  // 2. 设置加载状态
  loading.value = true
  
  // 3. 发送消息到后端（后端异步处理）
  try {
    await sendMessage(sessionId.value, content)
    console.log('✅ 消息发送成功，开始轮询 AI 回复...')
  } catch (error) {
    console.error('❌ 发送消息失败:', error)
    loading.value = false
    return
  }
  
  // 4. 轮询获取 AI 回复（简化方案，后续可升级为 SSE）
  let attempts = 0
  const maxAttempts = 30  // 最多轮询 30 秒
  const pollInterval = 1000  // 1 秒轮询一次
  
  while (attempts < maxAttempts) {
    await new Promise(resolve => setTimeout(resolve, pollInterval))
    attempts++
    
    try {
      const res = await getSessionMessages(sessionId.value)
      const allMessages = res.data?.data || res.data || []
      
      // 找最后一条 assistant 消息（按 created_at 倒序）
      const assistantMessages = allMessages.filter((m: any) => m.role === 'assistant')
      assistantMessages.sort((a: any, b: any) => 
        new Date(b.created_at).getTime() - new Date(a.created_at).getTime()
      )
      const aiMsg = assistantMessages.length > 0 ? assistantMessages[0] : null
      
      if (aiMsg && aiMsg.content && aiMsg.content.trim()) {
        console.log('✅ 找到 AI 回复:', aiMsg.content.substring(0, 50) + '...', 'ID:', aiMsg.id)
        
        // 检查是否已存在（避免重复添加）
        const existingIndex = messages.value.findIndex(m => m.id === aiMsg.id)
        if (existingIndex >= 0) {
          // 更新已存在的消息（响应式更新）
          messages.value[existingIndex] = {
            ...aiMsg,
            streaming: false,
          }
        } else {
          // 添加新消息
          messages.value.push({
            ...aiMsg,
            streaming: false,
          })
        }
        
        loading.value = false
        await scrollToBottom()
        break
      }
    } catch (error) {
      console.error('⚠️ 轮询出错:', error)
    }
  }
  
  // 超时处理
  if (attempts >= maxAttempts) {
    console.warn('⚠️ 轮询超时，未获取到完整 AI 回复')
    loading.value = false
  }
}

// 组件挂载时加载历史
onMounted(() => {
  loadHistory()
})
</script>

<style scoped>
.chat { 
  display: flex; 
  flex-direction: column; 
  height: calc(100vh - 60px); /* 减去 header 高度 */
  background: #f5f5f5; 
}

.messages { 
  flex: 1; 
  overflow-y: auto; 
  padding: 16px; 
  scroll-behavior: smooth;
}

.thinking {
  display: flex;
  gap: 4px;
  padding: 12px;
  justify-content: flex-start;
}

.thinking span {
  width: 8px;
  height: 8px;
  background: #999;
  border-radius: 50%;
  animation: bounce 1.4s infinite;
}

.thinking span:nth-child(2) {
  animation-delay: 0.2s;
}

.thinking span:nth-child(3) {
  animation-delay: 0.4s;
}

@keyframes bounce {
  0%, 100% { transform: translateY(0); }
  50% { transform: translateY(-10px); }
}

/* 滚动条样式（可选） */
.messages::-webkit-scrollbar {
  width: 6px;
}

.messages::-webkit-scrollbar-track {
  background: #f1f1f1;
  border-radius: 3px;
}

.messages::-webkit-scrollbar-thumb {
  background: #ccc;
  border-radius: 3px;
}

.messages::-webkit-scrollbar-thumb:hover {
  background: #aaa;
}
</style>