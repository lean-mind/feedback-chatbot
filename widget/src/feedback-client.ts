export type FeedbackMoment = 'course-start' | 'module-completed' | 'open-conversation'

export interface FeedbackContext {
  moment: FeedbackMoment
  courseId: string
  courseName?: string
  moduleId?: string
  moduleName?: string
}

/** What the server receives: the moment plus the ids that make reports analysable. */
export interface ChatContext extends FeedbackContext {
  /** New for every conversation: the server keeps the latest report of each one. */
  conversationId: string
  /** Anonymous and kept in this browser: links one learner's conversations. */
  learnerId: string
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

/** The chat endpoint answered with an error status (the request did reach the server). */
export class FeedbackChatError extends Error {
  constructor(readonly status: number) {
    super(`Feedback chat failed with status ${status}`)
  }
}

export async function requestFeedbackTurn(
  endpoint: string,
  context: ChatContext,
  messages: FeedbackChatMessage[],
  fetchImpl: typeof fetch = fetch,
): Promise<FeedbackTurn> {
  const response = await fetchImpl(endpoint, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ context, messages }),
  })
  if (!response.ok) throw new FeedbackChatError(response.status)
  return (await response.json()) as FeedbackTurn
}

export type UsageEventType = 'invitation-shown' | 'invitation-dismissed' | 'chat-opened'

export interface UsageEvent {
  type: UsageEventType
  courseId: string
  learnerId: string
  moment: FeedbackMoment
  moduleId?: string
  conversationId?: string
}

/** Events live next to the chat endpoint: …/api/feedback/chat → …/api/feedback/events. */
export function eventsEndpoint(chatEndpoint: string): string {
  return chatEndpoint.replace(/\/chat\/?$/, '/events')
}

/**
 * Fire-and-forget: usage analytics must never get in the student's way, so failures (offline,
 * ad blockers, server errors) are ignored.
 */
export function sendUsageEvent(
  chatEndpoint: string,
  event: UsageEvent,
  fetchImpl: typeof fetch = fetch,
): void {
  try {
    fetchImpl(eventsEndpoint(chatEndpoint), {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(event),
      keepalive: true,
    }).catch(() => {})
  } catch {
    // fetch itself can throw synchronously in very old or locked-down browsers.
  }
}
