import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import ImportDataModal from '../ImportDataModal.vue'

const { adminImport, userImport, showError, showSuccess } = vi.hoisted(() => ({
  adminImport: vi.fn(), userImport: vi.fn(), showError: vi.fn(), showSuccess: vi.fn()
}))

vi.mock('@/api/admin', () => ({ adminAPI: { accounts: { importData: adminImport } } }))
vi.mock('@/api/myResources', () => ({ myResourcesApi: { accounts: { import: userImport } } }))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ showError, showSuccess, showWarning: vi.fn() }) }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))

const emptyResult = () => ({
  proxy_created: 0, proxy_reused: 0, proxy_failed: 0,
  account_created: 0, account_failed: 0, errors: []
})
const userResult = (overrides = {}) => ({
  created: [], created_count: 0, failed_count: 0,
  proxy_created_count: 0, proxy_failed_count: 0, errors: [], ...overrides
})
const exportedFile = (name: string) => new File([
  JSON.stringify({ version: 1, proxies: [{ id: 7, name }], accounts: [{ name, proxy_id: 7 }] })
], name + '.json', { type: 'application/json' })

async function openModal(scope?: 'admin' | 'user') {
  const wrapper = mount(ImportDataModal, {
    props: { show: false, ...(scope ? { scope } : {}) },
    global: { stubs: { BaseDialog: { template: '<div><slot /><slot name="footer" /></div>' } } }
  })
  await wrapper.setProps({ show: true })
  return wrapper
}

async function selectFiles(wrapper: Awaited<ReturnType<typeof openModal>>, files: File[]) {
  const input = wrapper.get('input[type="file"]')
  Object.defineProperty(input.element, 'files', { configurable: true, value: files })
  await input.trigger('change')
}

describe('account data import scopes', () => {
  beforeEach(() => {
    vi.resetAllMocks()
    adminImport.mockResolvedValue(emptyResult())
    userImport.mockResolvedValue(userResult())
  })

  it('keeps the default administrator import request and multi-file merge', async () => {
    const wrapper = await openModal()
    await selectFiles(wrapper, [exportedFile('one'), exportedFile('two')])
    await wrapper.get('form').trigger('submit')
    await vi.waitFor(() => expect(adminImport).toHaveBeenCalledOnce())
    expect(adminImport.mock.calls[0][0]).toMatchObject({
      skip_default_group_bind: true,
      data: { accounts: [{ name: 'one' }, { name: 'two' }] }
    })
    expect(userImport).not.toHaveBeenCalled()
    expect(wrapper.emitted('imported')).toHaveLength(1)
    wrapper.unmount()
  })

  it('imports private exports separately and reports partial proxy/account failures', async () => {
    userImport.mockResolvedValueOnce(userResult({ proxy_created_count: 1, created_count: 1 }))
      .mockResolvedValueOnce(userResult({
        failed_count: 2, proxy_failed_count: 1, errors: ['proxy 1: rejected', 'account 1: rejected']
      }))
    const wrapper = await openModal('user')
    await selectFiles(wrapper, [exportedFile('one'), exportedFile('two')])
    await wrapper.get('form').trigger('submit')
    await vi.waitFor(() => expect(userImport).toHaveBeenCalledTimes(2))
    await flushPromises()
    expect(userImport.mock.calls.map(([payload]) => payload.accounts)).toEqual([
      [{ name: 'one', proxy_id: 7 }], [{ name: 'two', proxy_id: 7 }]
    ])
    expect(adminImport).not.toHaveBeenCalled()
    expect(wrapper.text()).toContain('proxy 1: rejected')
    expect(wrapper.text()).toContain('account 1: rejected')
    expect(showError).toHaveBeenCalledWith('admin.accounts.dataImportCompletedWithErrors')
    expect(wrapper.emitted('imported')).toBeUndefined()
    await wrapper.findAll('button').find(button => button.text() === 'common.cancel')!.trigger('click')
    expect(wrapper.emitted('imported')).toHaveLength(1)
    wrapper.unmount()
  })

  it('validates every file before sending a private import', async () => {
    const wrapper = await openModal('user')
    await selectFiles(wrapper, [exportedFile('valid'), new File(['{}'], 'invalid.json')])
    await wrapper.get('form').trigger('submit')
    await vi.waitFor(() => expect(showError).toHaveBeenCalledWith('admin.accounts.dataImportInvalidFile'))
    expect(userImport).not.toHaveBeenCalled()
    expect(adminImport).not.toHaveBeenCalled()
    wrapper.unmount()
  })

  it('refreshes private resources after an earlier file succeeded and a later request failed', async () => {
    userImport.mockResolvedValueOnce(userResult({ proxy_created_count: 1 }))
      .mockRejectedValueOnce(new Error('request failed'))
    const wrapper = await openModal('user')
    await selectFiles(wrapper, [exportedFile('one'), exportedFile('two')])
    await wrapper.get('form').trigger('submit')
    await vi.waitFor(() => expect(showError).toHaveBeenCalledWith('request failed'))
    await wrapper.findAll('button').find(button => button.text() === 'common.cancel')!.trigger('click')
    expect(wrapper.emitted('imported')).toHaveLength(1)
    expect(wrapper.emitted('close')).toHaveLength(1)
    expect(adminImport).not.toHaveBeenCalled()
    wrapper.unmount()
  })
})
