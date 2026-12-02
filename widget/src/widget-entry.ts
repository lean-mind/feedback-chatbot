// Entry point of the standalone bundle (dist-widget/sirvi-feedback.js).
import { defineSirviFeedback } from './define'
import { moduleCompleted, openFeedback } from './public-api'

defineSirviFeedback()

declare global {
  interface Window {
    SirviFeedback?: { moduleCompleted: typeof moduleCompleted; open: typeof openFeedback }
  }
}

window.SirviFeedback = { moduleCompleted, open: openFeedback }
