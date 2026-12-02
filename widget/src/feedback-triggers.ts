import type { FeedbackContext } from './feedback-client'

export interface CourseModule {
  id: string
  name?: string
}

export interface Course {
  id: string
  name?: string
}

export function courseStartContext(course: Course): FeedbackContext {
  return { moment: 'course-start', courseId: course.id, courseName: course.name }
}

export function openConversationContext(course: Course): FeedbackContext {
  return { moment: 'open-conversation', courseId: course.id, courseName: course.name }
}

export function moduleCompletedContext(course: Course, module: CourseModule): FeedbackContext {
  return {
    moment: 'module-completed',
    courseId: course.id,
    courseName: course.name,
    moduleId: module.id,
    moduleName: module.name ?? module.id,
  }
}

/** Each invitation is offered once per course and browser. */
function storageKey(context: FeedbackContext): string {
  const moment =
    context.moment === 'module-completed' ? `module:${context.moduleId}` : context.moment
  return `sirvi-feedback:${context.courseId}:asked:${moment}`
}

export function wasAsked(context: FeedbackContext, storage: Storage | undefined): boolean {
  try {
    return storage?.getItem(storageKey(context)) === 'true'
  } catch {
    return false
  }
}

export function markAsked(context: FeedbackContext, storage: Storage | undefined): void {
  try {
    storage?.setItem(storageKey(context), 'true')
  } catch {
    // Storage can be unavailable (private mode); the invitation may then repeat.
  }
}

export function browserStorage(): Storage | undefined {
  try {
    return window.localStorage
  } catch {
    return undefined
  }
}

const LEARNER_ID_KEY = 'sirvi-feedback:learner-id'
const UUID_PATTERN = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i

/** Random id with no personal data, created once per browser. */
export function learnerId(storage: Storage | undefined): string {
  try {
    const stored = storage?.getItem(LEARNER_ID_KEY)
    // The server only accepts UUIDs: older fallback ids are replaced so the student can still chat.
    if (stored && UUID_PATTERN.test(stored)) return stored
    const created = newId()
    storage?.setItem(LEARNER_ID_KEY, created)
    return created
  } catch {
    return newId()
  }
}

export function newId(): string {
  if (typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function') {
    return crypto.randomUUID()
  }
  // Without crypto.randomUUID (plain http pages, older browsers) build a version 4 UUID by hand.
  const bytes = new Uint8Array(16)
  if (typeof crypto !== 'undefined' && typeof crypto.getRandomValues === 'function') {
    crypto.getRandomValues(bytes)
  } else {
    for (let i = 0; i < bytes.length; i++) bytes[i] = Math.floor(Math.random() * 256)
  }
  bytes[6] = (bytes[6] & 0x0f) | 0x40
  bytes[8] = (bytes[8] & 0x3f) | 0x80
  const hex = Array.from(bytes, (byte) => byte.toString(16).padStart(2, '0')).join('')
  return `${hex.slice(0, 8)}-${hex.slice(8, 12)}-${hex.slice(12, 16)}-${hex.slice(16, 20)}-${hex.slice(20)}`
}
