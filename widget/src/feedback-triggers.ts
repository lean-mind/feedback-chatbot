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
