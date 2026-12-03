import { cleanup, render } from '@testing-library/vue'
import { afterEach, describe, expect, it } from 'vitest'
import ServingCodeMascot from './ServingCodeMascot.vue'

// The mascot is the official Sirviendo Código robot: one drawing with the eyes and the </> glyph
// cut out of it, so it needs no colours besides currentColor.
describe('ServingCodeMascot', () => {
  afterEach(cleanup)

  it('draws the robot and its ring in the current colour only', () => {
    const { getByTestId } = render(ServingCodeMascot)
    const svg = getByTestId('serving-code-mascot')

    const paths = svg.querySelectorAll('path')
    expect(paths).toHaveLength(2)
    paths.forEach((path) => expect(path.getAttribute('fill')).toBe('currentColor'))
    expect(svg.querySelectorAll('circle, g')).toHaveLength(0)
    expect(svg.innerHTML).not.toContain('--mascot-detail')
    expect(svg.getAttribute('aria-hidden')).toBe('true')
  })

  it('leaves the ring out when it is not framed', () => {
    const { getByTestId } = render(ServingCodeMascot, { props: { framed: false } })

    expect(getByTestId('serving-code-mascot').querySelectorAll('path')).toHaveLength(1)
  })

  it('keeps the ring inside the drawing area so it is not cropped', () => {
    const { getByTestId } = render(ServingCodeMascot)
    const [x, y, width, height] = getByTestId('serving-code-mascot')
      .getAttribute('viewBox')!
      .split(' ')
      .map(Number)

    expect(width).toBe(height)
    expect(x).toBeLessThanOrEqual(0)
    expect(y).toBeLessThanOrEqual(0)
    expect(x + width).toBeGreaterThanOrEqual(104)
    expect(y + height).toBeGreaterThanOrEqual(106.2)
  })
})
