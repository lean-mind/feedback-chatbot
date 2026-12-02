import { defineCustomElement } from 'vue'
import SirviFeedback from './SirviFeedback.ce.vue'
import { TAG_NAME } from './public-api'

export const SirviFeedbackElement = defineCustomElement(SirviFeedback)

/** Registers <sirvi-feedback> once, so loading the script twice is harmless. */
export function defineSirviFeedback(): void {
  if (!customElements.get(TAG_NAME)) customElements.define(TAG_NAME, SirviFeedbackElement)
}
