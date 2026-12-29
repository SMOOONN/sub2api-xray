import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, shallowMount } from '@vue/test-utils'
import DataTable from '@/components/common/DataTable.vue'
import Pagination from '@/components/common/Pagination.vue'
import SearchInput from '@/components/common/SearchInput.vue'
import Select from '@/components/common/Select.vue'
import UserAccountsView from '../UserAccountsView.vue'

const { list, showError } = vi.hoisted(() => ({ list: vi.fn(), showError: vi.fn() }))

vi.mock('vue-router', () => ({ useRouter: () => ({}) }))
vi.mock('vue-i18n', async () => ({
  ...await vi.importActual<typeof import('vue-i18n')>('vue-i18n'),
  useI18n: () => ({ t: (key: string) => key }),
}))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ showError }) }))
vi.mock('@/api/myResources', () => ({
  myResourcesApi: {
    groups: { list: async () => ({ items: [] }) },
    proxies: { list: async () => ({ items: [] }) },
    accounts: { list },
  },
}))

function accountPage(page: number, total: number) {
  const start = (page - 1) * 20
  const count = Math.max(0, Math.min(20, total - start))
  const items = Array.from({ length: count }, (_, index) => ({ id: start + index + 1 }))
  return { page, total, items, page_size: 20, pages: Math.ceil(total / 20) }
}

async function mountAccounts() {
  const wrapper = shallowMount(UserAccountsView, {
    global: {
      stubs: {
        AppLayout: { template: '<section><slot /></section>' },
        TablePageLayout: false,
      },
    },
  })
  await flushPromises()
  return wrapper
}

enableAutoUnmount(afterEach)
beforeEach(() => {
  showError.mockClear()
  list.mockReset().mockImplementation(async ({ page }) => accountPage(page, 21))
})

describe('private account pagination', () => {
  it('returns to the first page when a search reduces 21 results to 20', async () => {
    const wrapper = await mountAccounts()
    const pager = wrapper.getComponent(Pagination)
    pager.vm.$emit('update:page', 2)
    await flushPromises()
    expect(wrapper.getComponent(DataTable).props('data')).toHaveLength(1)

    list.mockImplementationOnce(async ({ page }) => accountPage(page, 20))
    const search = wrapper.getComponent(SearchInput)
    search.vm.$emit('update:modelValue', 'fixture')
    search.vm.$emit('search', 'fixture')
    await flushPromises()
    expect(list).toHaveBeenLastCalledWith(expect.objectContaining({ page: 1, search: 'fixture' }))
    expect(pager.props()).toMatchObject({ page: 1, total: 20 })
    expect(wrapper.getComponent(DataTable).props('data')).toHaveLength(20)
  })

  it.each([
    { key: 'platform', value: 'gemini', index: 0 },
    { key: 'type', value: 'apikey', index: 1 },
    { key: 'status', value: 'active', index: 2 },
    { key: 'group_id', value: '7', index: 3 },
  ])('resets the page on a $key filter change', async ({ key, value, index }) => {
    const wrapper = await mountAccounts()
    const pager = wrapper.getComponent(Pagination)
    pager.vm.$emit('update:page', 2)
    await flushPromises()
    const select = wrapper.findAllComponents(Select)[index]
    select.vm.$emit('update:modelValue', value)
    select.vm.$emit('change', value, null)
    await flushPromises()
    expect(list).toHaveBeenLastCalledWith(expect.objectContaining({ page: 1, [key]: value }))
    expect(pager.props('page')).toBe(1)
  })

  it('ignores a late page response after a newer filter result', async () => {
    const wrapper = await mountAccounts()
    let resolveOld!: (page: ReturnType<typeof accountPage>) => void
    list.mockReturnValueOnce(new Promise<ReturnType<typeof accountPage>>(resolve => { resolveOld = resolve }))
    wrapper.getComponent(Pagination).vm.$emit('update:page', 2)
    list.mockResolvedValueOnce(accountPage(1, 3))
    const search = wrapper.getComponent(SearchInput)
    search.vm.$emit('update:modelValue', 'new')
    search.vm.$emit('search', 'new')
    await flushPromises()
    resolveOld(accountPage(2, 21))
    await flushPromises()
    expect(wrapper.getComponent(Pagination).props()).toMatchObject({ page: 1, total: 3 })
    expect(wrapper.getComponent(DataTable).props('data')).toHaveLength(3)
    expect(showError).not.toHaveBeenCalled()
  })

  it('refetches the last valid page when refreshing a page that disappeared', async () => {
    const wrapper = await mountAccounts()
    const pager = wrapper.getComponent(Pagination)
    pager.vm.$emit('update:page', 2)
    await flushPromises()
    list.mockImplementation(async ({ page }) => accountPage(page, 20))
    await wrapper.get('button[title="common.refresh"]').trigger('click')
    await flushPromises()
    expect(list.mock.calls.slice(-2).map(([query]) => query.page)).toEqual([2, 1])
    expect(pager.props()).toMatchObject({ page: 1, total: 20 })
    expect(wrapper.getComponent(DataTable).props('data')).toHaveLength(20)
  })
})
