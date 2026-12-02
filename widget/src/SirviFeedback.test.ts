import { cleanup, fireEvent, render, screen } from '@testing-library/vue'
import { nextTick } from 'vue'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import SirviFeedback from './SirviFeedback.ce.vue'
import { defineSirviFeedback } from './define'
import { moduleCompleted, openFeedback } from './public-api'

const course = { courseId: 'agentes-java', courseName: 'Agentes en Java' }
const openLabel = 'Abrir el chat de feedback con Sirvi'

function replyWith(turn: object) {
  const fetchMock = vi.fn(async () => new Response(JSON.stringify(turn), { status: 200 }))
  vi.stubGlobal('fetch', fetchMock)
  return fetchMock
}

async function openAndSend(text: string) {
  await fireEvent.click(screen.getByRole('button', { name: openLabel }))
  await fireEvent.update(screen.getByLabelText('Tu mensaje para Sirvi'), text)
  await fireEvent.click(screen.getByRole('button', { name: 'Enviar' }))
}

beforeEach(() => window.localStorage.clear())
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
    const [url, init] = fetchMock.mock.calls[0] as unknown as [string, RequestInit]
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

    const contexts = fetchMock.mock.calls.map(
      (call) => JSON.parse((call as unknown as [string, RequestInit])[1].body as string).context,
    )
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
    expect((fetchMock.mock.calls[0] as unknown as [string])[0]).toBe('/api/feedback/chat')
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
    const fetchMock = vi
      .fn()
      .mockResolvedValueOnce(new Response('{}', { status: 502 }))
      .mockResolvedValueOnce(
        new Response(
          JSON.stringify({ reply: '¿Algo más?', feedback: null, conversationComplete: false }),
          { status: 200 },
        ),
      )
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
    const retried = JSON.parse((fetchMock.mock.calls[1] as [string, RequestInit])[1].body as string)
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
    const body = JSON.parse(
      (fetchMock.mock.calls[0] as unknown as [string, RequestInit])[1].body as string,
    )
    expect(body.context).toMatchObject({
      moment: 'module-completed',
      moduleId: 'modelos',
      moduleName: 'Modelos',
    })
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
