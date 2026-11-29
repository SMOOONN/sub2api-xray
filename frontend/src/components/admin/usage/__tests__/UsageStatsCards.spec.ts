import { afterEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, mount } from '@vue/test-utils'
import { nextTick } from 'vue'

import HelpTooltip from '@/components/common/HelpTooltip.vue'
import UsageStatsCards from '../UsageStatsCards.vue'

enableAutoUnmount(afterEach)

const messages: Record<string, string> = {
  'usage.totalRequests': 'Total Requests',
  'usage.inSelectedRange': 'in selected range',
  'usage.totalTokens': 'Total Tokens',
  'usage.in': 'In',
  'usage.out': 'Out',
  'usage.cacheTotal': 'Cache',
  'usage.cacheBreakdown': 'Cache Token Breakdown',
  'usage.cacheCreationTokensLabel': 'Cache Creation',
  'usage.cacheReadTokensLabel': 'Cache Read',
  'usage.totalCost': 'Total Cost',
  'usage.accountCost': 'Cost',
  'usage.standardCost': 'Standard',
  'usage.avgDuration': 'Avg Duration',
}

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return {
    ...actual,
    useI18n: () => ({
      t: (key: string) => messages[key] ?? key,
    }),
  }
})

const stats = {
  total_requests: 1,
  total_input_tokens: 100,
  total_output_tokens: 50,
  total_cache_tokens: 34,
  total_cache_creation_tokens: 12,
  total_cache_read_tokens: 22,
  total_tokens: 184,
  total_cost: 0.001,
  total_actual_cost: 0.001,
  total_account_cost: 0.001,
  average_duration_ms: 250,
}

function getTooltipElement(): HTMLDivElement {
  const tooltip = document.body.querySelector('[role="tooltip"]')
  if (!(tooltip instanceof HTMLDivElement)) {
    throw new Error('tooltip element not found')
  }
  return tooltip
}

describe('UsageStatsCards', () => {
  afterEach(() => {
    vi.restoreAllMocks()
    vi.unstubAllGlobals()
    document.body.innerHTML = ''
  })

  it('shows cache token breakdown values', () => {
    const wrapper = mount(UsageStatsCards, {
      props: {
        stats,
      },
      global: {
        stubs: {
          Icon: true,
          Teleport: true,
        },
      },
    })

    const text = wrapper.text()
    expect(text).toContain('Cache: 34')
    expect(text).toContain('Cache Token Breakdown')
    expect(text).toContain('Cache Creation')
    expect(text).toContain('12')
    expect(text).toContain('Cache Read')
    expect(text).toContain('22')
    const tooltip = wrapper.get('[role="tooltip"]')
    expect(tooltip.classes()).toContain('w-56')
    expect(tooltip.classes()).toContain('max-w-[calc(100vw-1rem)]')
  })

  it('keeps the cache tooltip out of the layout while it is hidden', () => {
    const wrapper = mount(UsageStatsCards, {
      attachTo: document.body,
      props: {
        stats,
      },
      global: {
        stubs: {
          Icon: true,
        },
      },
    })

    // 浮层挂到 body 且默认 display: none，固定宽度不会撑宽窄屏页面
    const tooltip = getTooltipElement()
    expect(wrapper.element.contains(tooltip)).toBe(false)
    expect(tooltip.classList.contains('fixed')).toBe(true)
    expect(tooltip.style.display).toBe('none')
  })

  it.each([
    { edge: 'left', x: 20, y: 40 },
    { edge: 'right', x: 359, y: 100 },
  ])('keeps the cache tooltip inside a narrow viewport at the $edge edge', async ({ x, y }) => {
    const viewportWidth = 375
    const tooltipWidth = 224
    const tooltipHeight = 80
    vi.stubGlobal('innerWidth', viewportWidth)
    const wrapper = mount(UsageStatsCards, {
      attachTo: document.body,
      props: { stats },
      global: { stubs: { Icon: true } },
    })
    const trigger = wrapper.getComponent(HelpTooltip).get('.group')
    const tooltip = getTooltipElement()
    vi.spyOn(trigger.element, 'getBoundingClientRect').mockReturnValue(new DOMRect(x, y, 16, 16))
    vi.spyOn(tooltip, 'getBoundingClientRect').mockReturnValue(new DOMRect(0, 0, tooltipWidth, tooltipHeight))

    await trigger.trigger('mouseenter')
    await nextTick()

    expect(tooltip.style.display).not.toBe('none')
    const left = Number.parseFloat(tooltip.style.left)
    const top = Number.parseFloat(tooltip.style.top)
    expect(left).toBeGreaterThanOrEqual(8)
    expect(left + tooltipWidth).toBeLessThanOrEqual(viewportWidth - 8)
    expect(top).toBeGreaterThanOrEqual(8)
    expect(top + tooltipHeight).toBeLessThanOrEqual(window.innerHeight - 8)
  })
})
