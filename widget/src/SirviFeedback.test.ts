import { cleanup, fireEvent, render, screen } from '@testing-library/vue'
import { nextTick } from 'vue'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import SirviFeedback from './SirviFeedback.ce.vue'
import { defineSirviFeedback } from './define'
import { moduleCompleted, openFeedback } from './public-api'

const course = { courseId: 'agentes-java', courseName: 'Agentes en Java' }
const openLabel = 'Abrir el chat de feedback con Sirvi'

type FetchCall = [string, RequestInit]

const isEventCall = (url: string) => url.endsWith('/events')

/** Chat calls answer with the given turn; usage events answer 204. */
function replyWith(turn: object) {
  const fetchMock = vi.fn(async (url: string) =>
    isEventCall(url)
      ? new Response(null, { status: 204 })
      : new Response(JSON.stringify(turn), { status: 200 }),
  )
  vi.stubGlobal('fetch', fetchMock)
  return fetchMock
}

function chatCalls(fetchMock: { mock: { calls: unknown[][] } }): FetchCall[] {
  return (fetchMock.mock.calls as FetchCall[]).filter(([url]) => !isEventCall(url))
}

function sentEvents(fetchMock: { mock: { calls: unknown[][] } }) {
  return (fetchMock.mock.calls as FetchCall[])
    .filter(([url]) => isEventCall(url))
    .map(([url, init]) => ({ url, ...JSON.parse(init.body as string) }))
}

async function openAndSend(text: string) {
  await fireEvent.click(screen.getByRole('button', { name: openLabel }))
  await fireEvent.update(screen.getByLabelText('Tu mensaje para Sirvi'), text)
  await fireEvent.click(screen.getByRole('button', { name: 'Enviar' }))
}

beforeEach(() => {
  window.localStorage.clear()
  vi.stubGlobal(
    'fetch',
    vi.fn(async () => new Response(null, { status: 204 })),
  )
})
afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
  document.body.innerHTML = ''
})

describe('SirviFeedback', () => {
  it('invites a new student to share their expectations', () => {
    render(SirviFeedback, { props: course })

    expect(screen.getByText('¡Hola! ¿Me cuentas qué esperas de este curso?')).toBeTruthy()
    expect(screen.getByTestId('serving-code-mascot')).toBeTruthy()
  })

  it('opens the conversation with the course-start greeting', async () => {
    render(SirviFeedback, { props: course })
    await fireEvent.click(screen.getByRole('button', { name: openLabel }))

    expect(screen.getByRole('dialog', { name: 'Chat de feedback del curso' })).toBeTruthy()
    expect(screen.getByText(/qué esperas de este curso\. ¿Qué te gustaría/)).toBeTruthy()
  })

  it('sends the course context to the configured endpoint and shows the reply', async () => {
    const fetchMock = replyWith({
      reply: '¿Y qué te preocupa?',
      feedback: { summary: 'Quiere construir agentes' },
      conversationComplete: false,
    })
    render(SirviFeedback, {
      props: { ...course, endpoint: 'https://feedback.example.com/api/feedback/chat' },
    })
    await openAndSend('Quiero hacer agentes')

    expect(await screen.findByText('¿Y qué te preocupa?')).toBeTruthy()
    expect(screen.getByText(/Feedback registrado/)).toBeTruthy()
    const [url, init] = chatCalls(fetchMock)[0]
    expect(url).toBe('https://feedback.example.com/api/feedback/chat')
    const body = JSON.parse(init.body as string)
    expect(body.context).toEqual({
      moment: 'course-start',
      courseId: 'agentes-java',
      courseName: 'Agentes en Java',
      conversationId: expect.stringMatching(/^[A-Za-z0-9-]{8,64}$/),
      learnerId: expect.stringMatching(/^[A-Za-z0-9-]{8,64}$/),
    })
    expect(body.messages.at(-1)).toEqual({ role: 'user', content: 'Quiero hacer agentes' })
  })

  it('keeps one anonymous learner id and starts a new conversation id each time', async () => {
    const fetchMock = replyWith({ reply: 'Vale', feedback: null, conversationComplete: true })
    const first = render(SirviFeedback, { props: course })
    await openAndSend('Primera')
    await screen.findByText('Vale')
    first.unmount()

    render(SirviFeedback, { props: course })
    await openAndSend('Segunda')
    await screen.findByText('Vale')

    const contexts = chatCalls(fetchMock).map(([, init]) => JSON.parse(init.body as string).context)
    expect(contexts).toHaveLength(2)
    expect(contexts[0].learnerId).toBe(contexts[1].learnerId)
    expect(contexts[0].learnerId).toBe(window.localStorage.getItem('sirvi-feedback:learner-id'))
    expect(contexts[0].conversationId).not.toBe(contexts[1].conversationId)
  })

  it('uses the same-origin endpoint by default', async () => {
    const fetchMock = replyWith({ reply: 'Hola', feedback: null, conversationComplete: false })
    render(SirviFeedback, { props: course })
    await openAndSend('Hola')

    await screen.findByText('Hola', { selector: '.is-assistant' })
    expect(chatCalls(fetchMock)[0][0]).toBe('/api/feedback/chat')
  })

  it('disables the input when the bot closes the conversation', async () => {
    replyWith({ reply: '¡Gracias!', feedback: null, conversationComplete: true })
    render(SirviFeedback, { props: course })
    await openAndSend('Nada más')

    expect(await screen.findByText(/Conversación terminada/)).toBeTruthy()
    expect((screen.getByLabelText('Tu mensaje para Sirvi') as HTMLTextAreaElement).disabled).toBe(
      true,
    )
  })

  it('shows an error when the chat service is unavailable', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(async () => new Response('{}', { status: 503 })),
    )
    render(SirviFeedback, { props: course })
    await openAndSend('Hola')

    expect((await screen.findByRole('alert')).textContent).toContain('No he podido conectar')
  })

  it('gives a failed message back to the input so resending does not duplicate it', async () => {
    let chatAttempts = 0
    const fetchMock = vi.fn(async (url: string) => {
      if (isEventCall(url)) return new Response(null, { status: 204 })
      chatAttempts++
      return chatAttempts === 1
        ? new Response('{}', { status: 502 })
        : new Response(
            JSON.stringify({ reply: '¿Algo más?', feedback: null, conversationComplete: false }),
            { status: 200 },
          )
    })
    vi.stubGlobal('fetch', fetchMock)
    render(SirviFeedback, { props: course })
    await openAndSend('Quiero hacer agentes')

    await screen.findByRole('alert')
    const input = screen.getByLabelText('Tu mensaje para Sirvi') as HTMLTextAreaElement
    expect(input.value).toBe('Quiero hacer agentes')
    expect(screen.queryByText('Quiero hacer agentes', { selector: '.is-user' })).toBeNull()

    await fireEvent.click(screen.getByRole('button', { name: 'Enviar' }))
    await screen.findByText('¿Algo más?')
    expect(screen.getAllByText('Quiero hacer agentes', { selector: '.is-user' })).toHaveLength(1)
    expect(screen.queryByRole('alert')).toBeNull()
    const retried = JSON.parse(chatCalls(fetchMock)[1][1].body as string)
    expect(retried.messages.filter((m: { role: string }) => m.role === 'user')).toHaveLength(1)
  })

  it('does not repeat a dismissed invitation for the same course', async () => {
    const first = render(SirviFeedback, { props: course })
    await fireEvent.click(screen.getByRole('button', { name: 'Descartar la invitación' }))
    first.unmount()

    render(SirviFeedback, { props: course })
    expect(screen.queryByText(/qué esperas de este curso/)).toBeNull()
    cleanup()

    render(SirviFeedback, { props: { courseId: 'otro-curso' } })
    expect(screen.getByText(/qué esperas de este curso/)).toBeTruthy()
  })

  it('invites feedback about a module when the page reports it as completed', async () => {
    window.localStorage.setItem('sirvi-feedback:agentes-java:asked:course-start', 'true')
    const fetchMock = replyWith({
      reply: 'Cuéntame más',
      feedback: null,
      conversationComplete: false,
    })
    render(SirviFeedback, { props: course })
    expect(screen.queryByText(/Has terminado/)).toBeNull()

    moduleCompleted({ id: 'modelos', name: 'Modelos' })
    await nextTick()
    expect(screen.getByText('¡Has terminado «Modelos»! ¿Qué tal te ha ido?')).toBeTruthy()

    await openAndSend('Muy bien')
    await screen.findByText('Cuéntame más')
    const body = JSON.parse(chatCalls(fetchMock)[0][1].body as string)
    expect(body.context).toMatchObject({
      moment: 'module-completed',
      moduleId: 'modelos',
      moduleName: 'Modelos',
    })
  })

  it('reports the usage funnel: invitation shown, dismissed and chat opened', async () => {
    const fetchMock = replyWith({ reply: 'Hola', feedback: null, conversationComplete: false })
    window.localStorage.setItem('sirvi-feedback:learner-id', 'learner-0001')
    render(SirviFeedback, {
      props: { ...course, endpoint: 'https://feedback.example.com/api/feedback/chat' },
    })
    await nextTick()
    moduleCompleted({ id: 'modelos', name: 'Modelos' })
    await nextTick()
    await fireEvent.click(screen.getByRole('button', { name: 'Descartar la invitación' }))
    await openAndSend('Hola')
    await screen.findByText('Hola', { selector: '.is-assistant' })

    const events = sentEvents(fetchMock)
    expect(events.map((event) => event.type)).toEqual([
      'invitation-shown',
      'invitation-shown',
      'invitation-dismissed',
      'chat-opened',
    ])
    expect(events[0]).toEqual({
      url: 'https://feedback.example.com/api/feedback/events',
      type: 'invitation-shown',
      courseId: 'agentes-java',
      learnerId: 'learner-0001',
      moment: 'course-start',
    })
    expect(events[2]).toMatchObject({ moment: 'module-completed', moduleId: 'modelos' })
    const chatContext = JSON.parse(chatCalls(fetchMock)[0][1].body as string).context
    expect(events[3]).toMatchObject({
      moment: 'open-conversation',
      conversationId: chatContext.conversationId,
      learnerId: 'learner-0001',
    })
  })

  it('keeps chatting when usage events cannot be sent', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(async (url: string) => {
        if (isEventCall(url)) throw new TypeError('blocked by an ad blocker')
        return new Response(
          JSON.stringify({ reply: 'Sigo aquí', feedback: null, conversationComplete: false }),
          { status: 200 },
        )
      }),
    )
    render(SirviFeedback, { props: course })
    await openAndSend('Hola')

    expect(await screen.findByText('Sigo aquí')).toBeTruthy()
    expect(screen.queryByRole('alert')).toBeNull()
  })

  it('opens on demand through the public API', async () => {
    render(SirviFeedback, { props: course })
    openFeedback()
    await nextTick()

    expect(screen.getByRole('dialog', { name: 'Chat de feedback del curso' })).toBeTruthy()
  })
})

describe('<sirvi-feedback> custom element', () => {
  it('renders inside its own shadow root with its styles from plain HTML attributes', async () => {
    defineSirviFeedback()
    defineSirviFeedback()
    document.body.innerHTML =
      '<sirvi-feedback course-id="agentes-java" course-name="Agentes en Java"></sirvi-feedback>'
    await nextTick()

    const root = document.querySelector('sirvi-feedback')?.shadowRoot
    expect(root?.querySelector(`button[aria-label="${openLabel}"]`)).toBeTruthy()
    expect(root?.textContent).toContain('¿Me cuentas qué esperas de este curso?')
    expect(root?.querySelector('style')?.textContent).toContain('--sirvi-accent')
  })
})
