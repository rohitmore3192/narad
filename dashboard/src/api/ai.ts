import { api } from './client'

export interface AIQueryRequest {
  query: string
  context?: string
  task_type?: string
}

export interface AIQueryResponse {
  data: {
    response: string
    provider: string
    task_type: string
    confidence: number
    sources: string[]
  }
}

export async function askAI(query: string, context?: string, taskType = 'infrastructure') {
  return api<AIQueryResponse>('/ai/analyze', {
    method: 'POST',
    body: { query, context, task_type: taskType },
  })
}

export async function searchKnowledgeBase(query: string) {
  return api<AIQueryResponse>('/ai/search', {
    method: 'POST',
    body: { query, task_type: 'knowledge' },
  })
}

export async function getAIHealth() {
  return api('/ai/health')
}
