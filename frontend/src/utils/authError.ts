interface APIErrorLike {
  message?: string
  response?: {
    data?: {
      detail?: string
      message?: string
    }
  }
}

function extractErrorMessage(error: unknown): string {
  const err = (error || {}) as APIErrorLike
  return err.response?.data?.detail || err.response?.data?.message || err.message || ''
}

export function buildAuthErrorMessage(
  error: unknown,
  options: {
    fallback: string
  }
): string {
  const { fallback } = options
  const message = extractErrorMessage(error)
  return message || fallback
}

export function isCreateAccountRecoveryError(error: unknown): boolean {
  if (!error || typeof error !== 'object') return false
  const err = error as { response?: { data?: Record<string, unknown> } }
  const data = (err.response?.data ?? error) as Record<string, unknown>
  const bindStates = [
    'email_exists', 'bind_login_required', 'bind_login', 'adopt_existing_user_by_email',
    'existing_account_required', 'existing_account_binding_required'
  ]
  return [data.reason, data.error, data.code, data.step, data.intent].some(
    value => typeof value === 'string' && bindStates.includes(value.trim().toLowerCase())
  )
}
