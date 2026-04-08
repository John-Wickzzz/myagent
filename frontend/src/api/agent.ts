import axios from 'axios'

const api = axios.create({
  baseURL: '/api',
  timeout: 30000,
})

export interface Message {
  id: number
  role: 'user' | 'assistant'
  content: string
  created_at: string
}

export const sendMessage = (sessionId: number, content: string) => 
  api.post(`/sessions/${sessionId}/messages`, { content, role: 'user' })

export const getSessionMessages = (sessionId: number) => 
  api.get(`/sessions/${sessionId}/messages`)

export const createSession = (title?: string) => 
  api.post('/sessions', { title })

// 发送消息（流式模式）
export const sendMessageSSE = (
  sessionId: number, 
  content: string,
  callbacks: {
    onToken?: (token: string) => void
    onDone?: (messageId: number, content: string) => void
    onError?: (error: string) => void
  }
) => {
  // 使用 fetch + ReadableStream 实现 SSE（EventSource 不支持 POST 和自定义 headers）
  return fetch(`/api/sessions/${sessionId}/messages/sse`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ content, role: 'user' }),
  }).then(async response => {
    const reader = response.body?.getReader()
    const decoder = new TextDecoder()
    
    while (true) {
      const { done, value } = await reader!.read()
      if (done) break
      
      const chunk = decoder.decode(value)
      const lines = chunk.split('\n')
      
      for (const line of lines) {
        if (line.startsWith('data: ')) {
          const data = JSON.parse(line.slice(6))
          
          if (data.type === 'token' && callbacks.onToken) {
            callbacks.onToken(data.content)
          } else if (data.type === 'done' && callbacks.onDone) {
            callbacks.onDone(data.message_id, data.content)
          } else if (data.type === 'error' && callbacks.onError) {
            callbacks.onError(data.message)
          }
        }
      }
    }
  })
}