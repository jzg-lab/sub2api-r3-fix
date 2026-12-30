import { describe, expect, it } from 'vitest'
import { buildAuthErrorMessage, isCreateAccountRecoveryError } from '@/utils/authError'

it('only offers account binding for structured recovery states', () => {
  expect(isCreateAccountRecoveryError(null)).toBe(false)
  expect(isCreateAccountRecoveryError('email_exists')).toBe(false)
  expect(isCreateAccountRecoveryError({ message: 'bind_login', code: 409 })).toBe(false)
  expect(isCreateAccountRecoveryError({ response: { data: { intent: ' BIND_LOGIN ' } } })).toBe(true)
  expect(isCreateAccountRecoveryError({ step: 'existing_account_binding_required' })).toBe(true)
})

describe('buildAuthErrorMessage', () => {
  it('prefers response detail message when available', () => {
    const message = buildAuthErrorMessage(
      {
        response: {
          data: {
            detail: 'detailed message',
            message: 'plain message'
          }
        },
      },
      { fallback: 'fallback' }
    )
    expect(message).toBe('detailed message')
  })

  it('falls back to response message when detail is unavailable', () => {
    const message = buildAuthErrorMessage(
      {
        response: {
          data: {
            message: 'plain message'
          }
        },
      },
      { fallback: 'fallback' }
    )
    expect(message).toBe('plain message')
  })

  it('falls back to error.message when response payload is unavailable', () => {
    const message = buildAuthErrorMessage(
      {
        message: 'error message'
      },
      { fallback: 'fallback' }
    )
    expect(message).toBe('error message')
  })

  it('uses fallback when no message can be extracted', () => {
    expect(buildAuthErrorMessage({}, { fallback: 'fallback' })).toBe('fallback')
  })
})
