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

/** Random id with no personal data, created once per browser. */
export function learnerId(storage: Storage | undefined): string {
  try {
    const stored = storage?.getItem(LEARNER_ID_KEY)
    if (stored) return stored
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
  return `${Date.now().toString(36)}-${Math.random().toString(36).slice(2, 12)}`
}
