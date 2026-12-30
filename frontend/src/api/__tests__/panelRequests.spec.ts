import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { apiClient } from '../client'
import { enterpriseAPI, type Partner } from '../enterprise'
import { mcpAPI } from '../mcp'
import * as adminKeys from '../admin/adminAccessKeys'
import { getCallRisk, getCallRiskObservations, reviewCallRisk } from '../admin/callRisk'

// Inspect the serialized request after Axios applies the panel interceptors.
const original = apiClient.defaults.adapter
const adapter = vi.fn()
function reply(data: unknown) {
  adapter.mockImplementationOnce(async config => ({ config, status: 200, data: { code: 0, data } }))
}
function last(method: string, url: string, admin = false) {
  const [request] = adapter.mock.calls.at(-1)!
  expect(request).toMatchObject({ method, url })
  expect(request.headers[admin ? 'X-Admin-UI-Request' : 'X-User-UI-Request']).toBe('1')
  return request
}
beforeEach(() => {
  adapter.mockReset()
  apiClient.defaults.adapter = adapter
})
afterEach(() => { apiClient.defaults.adapter = original })

it('submits only editable partner fields with the fetched revision and surfaces a conflict', async () => {
  const partner: Partner = {
    user_id: 72, email: 'partner@example.com', name: 'Partner', balance: '1.200000',
    status: 'active', revision: 9, group_ids: [2, 3], api_enabled: true, bonus_rate: 10, has_token: true
  }
  reply([partner])
  const [draft] = await enterpriseAPI.list('Partner', 73)
  expect(last('get', '/admin/enterprises', true).params).toMatchObject({ q: 'Partner', cursor: 73 })
  adapter.mockRejectedValueOnce({ response: { status: 409, data: { reason: 'REVISION_CONFLICT' } } })
  await expect(enterpriseAPI.save({ ...draft, api_enabled: false, group_ids: [] })).rejects.toMatchObject({ status: 409 })
  expect(JSON.parse(last('put', '/admin/enterprises/72', true).data)).toEqual({
    revision: 9, name: 'Partner', bonus_rate: 10, api_enabled: false, group_ids: []
  })
  expect(adapter).toHaveBeenCalledTimes(2)
})

it('keeps receipt cursors opaque and preserves decimal strings in the enterprise ledger', async () => {
  const period = { start: '2026-09-01', end: '2026-10-01' }
  const cursor = '9007199254740993+/='
  const amount = '1234567890.00000001'
  reply({ requests: 1, actual_cost: amount })
  expect((await enterpriseAPI.summary(period)).actual_cost).toBe(amount)
  expect(last('get', '/enterprise/usage/summary').params).toMatchObject(period)
  for (const endpoint of ['usage', 'credits'] as const) {
    const page = { items: [{ id: '9007199254740993', [endpoint === 'usage' ? 'actual_cost' : 'amount']: amount }], next_cursor: cursor }
    reply(page)
    expect(await enterpriseAPI[endpoint](period, cursor)).toEqual(page)
    const request = last('get', '/enterprise/' + endpoint)
    expect(request.params).toMatchObject({ ...period, cursor, limit: 51 })
    expect(new URL(apiClient.getUri(request), location.origin).searchParams.get('cursor')).toBe(cursor)
  }
  expect(period).toEqual({ start: '2026-09-01', end: '2026-10-01' })
})

it('uses account reads and explicit issue/revoke requests for the enterprise token', async () => {
  reply({ has_token: false })
  expect(await enterpriseAPI.account()).toEqual({ has_token: false })
  last('get', '/enterprise/account')
  reply({ token: 'fixture-only' })
  expect(await enterpriseAPI.issue()).toBe('fixture-only')
  last('post', '/enterprise/token')
  reply({})
  await enterpriseAPI.revoke()
  last('delete', '/enterprise/token')
})

it('keeps MCP preview separate from a read-only consent or a denial and revokes one grant', async () => {
  const resource = 'https://panel.example/api/v1/mcp'
  const authorization = {
    response_type: 'code', client_id: 'desktop', redirect_uri: 'https://client.example/return?q=a&b=c',
    scope: 'mcp', state: 'a+/=', code_challenge: 'fixture', code_challenge_method: 'S256', resource
  }
  reply({ resource })
  expect(await mcpAPI.getConnectionConfig()).toEqual({ resource })
  last('get', '/user/mcp/config')
  reply({ client_name: 'Desktop', resource })
  expect((await mcpAPI.previewAuthorization(authorization)).client_name).toBe('Desktop')
  const preview = last('get', '/user/mcp/authorize')
  const params = new URL(apiClient.getUri(preview), location.origin).searchParams
  for (const [key, value] of Object.entries(authorization)) expect(params.get(key)).toBe(value)
  for (const approved of [false, true]) {
    const decision = { approved, read_only: true, scope: 'user' as const, authorization }
    const redirect = approved ? '/approved' : '/denied'
    reply({ redirect_url: redirect })
    expect((await mcpAPI.authorize(decision)).redirect_url).toBe(redirect)
    expect(JSON.parse(last('post', '/user/mcp/authorize').data)).toEqual(decision)
  }
  reply([{ id: 'a/b?' }])
  const [grant] = await mcpAPI.listGrants()
  last('get', '/user/mcp/grants')
  reply({})
  await mcpAPI.revokeGrant(grant.id)
  last('delete', '/user/mcp/grants/a%2Fb%3F')
})

it('preserves a restricted policy through editing and distinguishes rotation, revocation and record deletion', async () => {
  const base = '/admin/settings/admin-api-keys'
  const input = {
    name: 'ops', description: 'read', expires_at: null, enabled: true, allowed_ips: ['127.0.0.1'],
    policy: { global_permissions: [], rules: [{ permissions: ['accounts.read'], group_ids: [3],
      all_groups: false, include_ungrouped: false, account_types: ['apikey'], platforms: ['openai'] }] }
  }
  const item = { id: 'item/#1', ...input }
  reply({ items: [item], permissions: [] })
  const { items } = await adminKeys.list()
  last('get', base, true)
  reply({ item, key: 'first' })
  expect((await adminKeys.create(input)).key).toBe('first')
  expect(JSON.parse(last('post', base, true).data)).toEqual(input)
  const id = items[0].id
  const path = base + '/item%2F%231'
  const edit = { ...input, enabled: false }
  reply({ ...item, ...edit })
  expect((await adminKeys.update(id, edit)).enabled).toBe(false)
  expect(JSON.parse(last('put', path, true).data)).toEqual(edit)
  reply({ item, key: 'replacement' })
  expect((await adminKeys.rotate(id)).key).toBe('replacement')
  last('post', path + '/rotate', true)
  reply({})
  await adminKeys.revoke(id)
  last('delete', path, true)
  reply({})
  await adminKeys.deleteRecord(id)
  last('delete', path + '/record', true)
})

it('scopes review to the selected risk queue and excludes the queue from historical counts', async () => {
  const filter = { scope: 'activity', campaign_id: 7, group_id: 9, queue: 'handled' } as const
  const controller = new AbortController()
  const base = '/admin/risk-control/calls'
  reply({ signals: [{ id: 'case' }] })
  const report = await getCallRisk(filter, controller.signal)
  const query = last('get', base, true)
  expect(query.params).toMatchObject(filter)
  expect(query.signal).toBe(controller.signal)
  reply({})
  await reviewCallRisk(filter, report.signals[0].id, 'restore')
  const review = last('post', base + '/review', true)
  expect(review.params).toEqual(filter)
  expect(JSON.parse(review.data)).toEqual({ id: 'case', action: 'restore' })
  reply([{ high: 2 }])
  expect(await getCallRiskObservations(filter, controller.signal)).toEqual([{ high: 2 }])
  const history = last('get', base + '/observations', true)
  expect(history.params).toMatchObject({ scope: 'activity', campaign_id: 7, group_id: 9 })
  expect(history.params).not.toHaveProperty('queue')
  expect(history.signal).toBe(controller.signal)
  controller.abort()
  await expect(getCallRisk(filter, controller.signal)).rejects.toMatchObject({ code: 'ERR_CANCELED' })
  expect(adapter).toHaveBeenCalledTimes(3)
})
