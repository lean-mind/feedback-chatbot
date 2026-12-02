import type { CourseModule } from './feedback-triggers'

export const TAG_NAME = 'sirvi-feedback'
export const MODULE_COMPLETED_EVENT = 'sirvi-feedback:module-completed'
export const OPEN_EVENT = 'sirvi-feedback:open'

/** Tells every <sirvi-feedback> on the page that the student finished a module. */
export function moduleCompleted(module: CourseModule): void {
  window.dispatchEvent(new CustomEvent<CourseModule>(MODULE_COMPLETED_EVENT, { detail: module }))
}

/** Opens the chat, for example from a "Give feedback" link of the course. */
export function openFeedback(): void {
  window.dispatchEvent(new CustomEvent(OPEN_EVENT))
}
