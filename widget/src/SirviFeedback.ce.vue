<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, useTemplateRef, watch } from 'vue'
import ServingCodeMascot from './ServingCodeMascot.vue'
import { copy } from './copy'
import {
  DEFAULT_ENDPOINT,
  FeedbackChatError,
  FeedbackChatTimeout,
  requestFeedbackTurn,
  sendUsageEvent,
  type ChatContext,
  type FeedbackChatMessage,
  type FeedbackContext,
  type UsageEventType,
} from './feedback-client'
import {
  browserStorage,
  courseStartContext,
  learnerId,
  markAsked,
  moduleCompletedContext,
  newId,
  openConversationContext,
  wasAsked,
  type CourseModule,
} from './feedback-triggers'
import { MODULE_COMPLETED_EVENT, OPEN_EVENT } from './public-api'

const {
  endpoint = DEFAULT_ENDPOINT,
  courseId,
  courseName,
} = defineProps<{
  /** URL of the feedback server chat endpoint. */
  endpoint?: string
  /** Stable course identifier: lowercase letters, digits and dashes. */
  courseId: string
  /** Human-readable course name, used by Sirvi in the conversation. */
  courseName?: string
}>()

const storage = browserStorage()
const messageList = useTemplateRef<HTMLOListElement>('messageList')
const launcher = useTemplateRef<HTMLButtonElement>('launcher')
const panel = useTemplateRef<HTMLElement>('panel')
const input = useTemplateRef<HTMLTextAreaElement>('input')
const course = computed(() => ({ id: courseId, name: courseName }))

const isOpen = ref(false)
const pendingContext = ref<FeedbackContext | undefined>(initialInvitation())
const context = ref<ChatContext>()
const conversation = ref<FeedbackChatMessage[]>([])
const draft = ref('')
const isSending = ref(false)
type ChatError = keyof typeof copy.errors
const chatError = ref<ChatError>()
const feedbackSaved = ref(false)
const isComplete = ref(false)

const teaserText = computed(() =>
  pendingContext.value
    ? withModule(copy.teasers[pendingContext.value.moment], pendingContext.value)
    : '',
)
const canSend = computed(() => draft.value.trim() !== '' && !isSending.value && !isComplete.value)

// Every time an invitation appears, the funnel counts one impression.
watch(
  pendingContext,
  (shown) => {
    if (!shown) return
    // An invitation is offered once per course and browser, even if the student ignores it.
    markAsked(shown, storage)
    track('invitation-shown', shown)
  },
  { immediate: true },
)

onMounted(() => {
  window.addEventListener(MODULE_COMPLETED_EVENT, onModuleCompleted)
  window.addEventListener(OPEN_EVENT, openChat)
})
onBeforeUnmount(() => {
  window.removeEventListener(MODULE_COMPLETED_EVENT, onModuleCompleted)
  window.removeEventListener(OPEN_EVENT, openChat)
})

function initialInvitation(): FeedbackContext | undefined {
  const start = courseStartContext({ id: courseId, name: courseName })
  return wasAsked(start, storage) ? undefined : start
}

function onModuleCompleted(event: Event) {
  const module = (event as CustomEvent<CourseModule | undefined>).detail
  if (!module?.id) return
  const completed = moduleCompletedContext(course.value, module)
  if (!wasAsked(completed, storage) && !isOpen.value) pendingContext.value = completed
}

function openChat() {
  if (pendingContext.value) startConversation(pendingContext.value)
  else if (!context.value || isComplete.value)
    startConversation(openConversationContext(course.value))
  pendingContext.value = undefined
  isOpen.value = true
  if (context.value) track('chat-opened', context.value)
  void scrollToLatest()
  void focusPanel()
}

/** Keyboard users start inside the chat: in the text box, or in the panel once it is finished. */
async function focusPanel() {
  await nextTick()
  if (input.value && !input.value.disabled) input.value.focus()
  else panel.value?.focus()
}

async function closeChat() {
  isOpen.value = false
  await nextTick()
  launcher.value?.focus()
}

function toggleChat() {
  if (isOpen.value) void closeChat()
  else openChat()
}

function dismissTeaser() {
  if (pendingContext.value) {
    markAsked(pendingContext.value, storage)
    track('invitation-dismissed', pendingContext.value)
  }
  pendingContext.value = undefined
}

function startConversation(next: FeedbackContext) {
  markAsked(next, storage)
  context.value = { ...next, conversationId: newId(), learnerId: learnerId(storage) }
  conversation.value = [
    { role: 'assistant', content: withModule(copy.greetings[next.moment], next) },
  ]
  feedbackSaved.value = false
  isComplete.value = false
  chatError.value = undefined
}

async function send() {
  const text = draft.value.trim()
  if (!canSend.value || !context.value) return

  conversation.value.push({ role: 'user', content: text })
  draft.value = ''
  isSending.value = true
  chatError.value = undefined
  // Send is disabled while waiting: keep the focus in the text box so it is not lost.
  input.value?.focus()
  void scrollToLatest()
  try {
    const turn = await requestFeedbackTurn(endpoint, context.value, [...conversation.value])
    conversation.value.push({ role: 'assistant', content: turn.reply })
    if (turn.feedback) feedbackSaved.value = true
    isComplete.value = turn.conversationComplete
    if (isComplete.value) void focusPanel()
  } catch (error) {
    // Give the message back to the input: resending it must not duplicate it in the history.
    conversation.value.pop()
    if (draft.value.trim() === '') draft.value = text
    chatError.value = errorKind(error)
  } finally {
    isSending.value = false
    void scrollToLatest()
  }
}

function errorKind(error: unknown): ChatError {
  if (error instanceof FeedbackChatTimeout) return 'timeout'
  if (!(error instanceof FeedbackChatError)) return 'network'
  return error.status === 429 ? 'busy' : 'server'
}

/** Enter sends; Enter that confirms an IME composition (Japanese, Chinese…) must not. */
function onEnter(event: KeyboardEvent) {
  if (event.isComposing) return
  event.preventDefault()
  void send()
}

function track(type: UsageEventType, target: FeedbackContext | ChatContext) {
  sendUsageEvent(endpoint, {
    type,
    courseId: target.courseId,
    learnerId: learnerId(storage),
    moment: target.moment,
    moduleId: target.moduleId,
    conversationId: 'conversationId' in target ? target.conversationId : undefined,
  })
}

function withModule(template: string, target: FeedbackContext): string {
  return template.replace('{module}', target.moduleName ?? '')
}

async function scrollToLatest() {
  await nextTick()
  const list = messageList.value
  if (list) list.scrollTop = list.scrollHeight
}
</script>

<template>
  <div class="feedback-chat" :class="{ 'is-open': isOpen }">
    <section
      v-if="isOpen"
      id="feedback-chat-panel"
      ref="panel"
      class="chat-panel"
      role="dialog"
      tabindex="-1"
      :aria-label="copy.panelLabel"
      @keydown.esc="closeChat"
    >
      <header class="chat-header">
        <span class="avatar"><ServingCodeMascot /></span>
        <span class="bot-identity"
          ><strong>{{ copy.botName }}</strong
          ><small>{{ copy.botRole }}</small></span
        >
        <button type="button" class="icon-button" :aria-label="copy.closeLabel" @click="closeChat">
          <span aria-hidden="true">×</span>
        </button>
      </header>
      <ol
        ref="messageList"
        class="message-list"
        aria-live="polite"
        :aria-label="copy.conversationLabel"
        tabindex="0"
      >
        <li
          v-for="(message, index) in conversation"
          :key="index"
          class="message"
          :class="`is-${message.role}`"
        >
          <span class="visually-hidden"
            >{{ message.role === 'user' ? copy.you : copy.botName }}: </span
          >{{ message.content }}
        </li>
        <li v-if="isSending" class="message is-assistant is-typing">{{ copy.typing }}</li>
      </ol>
      <p v-if="chatError" class="chat-status is-error" role="alert">
        <span aria-hidden="true">⚠</span> {{ copy.errors[chatError] }}
      </p>
      <p v-if="feedbackSaved" class="chat-status is-saved">
        <span aria-hidden="true">✓</span> {{ copy.feedbackSaved }}
      </p>
      <p v-if="isComplete" class="chat-status">{{ copy.conversationComplete }}</p>
      <form class="composer" @submit.prevent="send">
        <label class="visually-hidden" for="feedback-chat-input">{{ copy.inputLabel }}</label>
        <textarea
          id="feedback-chat-input"
          ref="input"
          v-model="draft"
          rows="2"
          maxlength="2000"
          :placeholder="copy.inputPlaceholder"
          :disabled="isComplete"
          @keydown.enter.exact="onEnter"
        ></textarea>
        <button type="submit" class="send-button" :disabled="!canSend">{{ copy.send }}</button>
      </form>
    </section>

    <div v-else-if="pendingContext" class="teaser">
      <button type="button" class="teaser-text" @click="openChat">{{ teaserText }}</button>
      <button
        type="button"
        class="icon-button"
        :aria-label="copy.dismissTeaserLabel"
        @click="dismissTeaser"
      >
        <span aria-hidden="true">×</span>
      </button>
    </div>

    <button
      type="button"
      ref="launcher"
      class="launcher"
      :aria-label="copy.launcherLabel"
      :aria-expanded="isOpen"
      :aria-controls="isOpen ? 'feedback-chat-panel' : undefined"
      @click="toggleChat"
    >
      <ServingCodeMascot :framed="false" />
      <span v-if="pendingContext" class="badge" aria-hidden="true"></span>
    </button>
  </div>
</template>

<style src="./tokens.css"></style>
<style src="./SirviFeedback.css"></style>
