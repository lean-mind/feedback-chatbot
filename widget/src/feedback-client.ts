export type FeedbackMoment = 'course-start' | 'module-completed' | 'open-conversation'

export interface FeedbackContext {
  moment: FeedbackMoment
  courseId: string
  courseName?: string
  moduleId?: string
  moduleName?: string
}

export interface FeedbackChatMessage {
  role: 'user' | 'assistant'
  content: string
}

export interface FeedbackTurn {
  reply: string
  feedback: Record<string, unknown> | null
  conversationComplete: boolean
}

export const DEFAULT_ENDPOINT = '/api/feedback/chat'

export async function requestFeedbackTurn(
  endpoint: string,
  context: FeedbackContext,
  messages: FeedbackChatMessage[],
  fetchImpl: typeof fetch = fetch,
): Promise<FeedbackTurn> {
  const response = await fetchImpl(endpoint, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ context, messages }),
  })
  if (!response.ok) throw new Error(`Feedback chat failed with status ${response.status}`)
  return (await response.json()) as FeedbackTurn
}
