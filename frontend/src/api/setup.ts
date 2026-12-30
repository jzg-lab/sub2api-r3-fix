/**
 * Setup API endpoints
 */
import axios from 'axios'
import { buildGatewayUrl } from './url'
import type { ApiResponse } from '@/types'
import { i18n } from '@/i18n'

// Create a separate client for setup endpoints (not under /api/v1)
const setupClient = axios.create({
  baseURL: buildGatewayUrl('/').replace(/\/+$/, ''),
  timeout: 30000,
  headers: {
    'Content-Type': 'application/json'
  }
})

export interface SetupStatus {
  needs_setup: boolean
  step: string
}

export interface DatabaseConfig {
  host: string
  port: number
  user: string
  password: string
  dbname: string
  sslmode: string
}

export interface RedisConfig {
  host: string
  port: number
  username: string
  password: string
  db: number
  enable_tls: boolean
}

export interface AdminConfig {
  email: string
  password: string
}

export interface ServerConfig {
  host: string
  port: number
  mode: string
}

export interface InstallRequest {
  database: DatabaseConfig
  redis: RedisConfig
  admin: AdminConfig
  server: ServerConfig
}

export interface InstallResponse {
  message: string
  restart: boolean
}

/**
 * Get setup status
 */
export async function getSetupStatus(): Promise<SetupStatus> {
  const { data } = await setupClient.get<ApiResponse<SetupStatus>>('/setup/status')
  if (data?.code !== 0 || typeof data.data?.needs_setup !== 'boolean') {
    throw new Error(i18n.global.t('setup.status.invalidResponse'))
  }
  return data.data
}

async function checkConnection(path: string, config: DatabaseConfig | RedisConfig) {
  const { data } = await setupClient.post<ApiResponse<{ message: string }>>(path, config)
  if (data?.code !== 0 || typeof data.data?.message !== 'string' || !data.data.message.trim()) {
    throw new Error(i18n.global.t('setup.status.invalidResponse'))
  }
}

/**
 * Test database connection
 */
export async function testDatabase(config: DatabaseConfig): Promise<void> {
  await checkConnection('/setup/test-db', config)
}

/**
 * Test Redis connection
 */
export async function testRedis(config: RedisConfig): Promise<void> {
  await checkConnection('/setup/test-redis', config)
}

/**
 * Perform installation
 */
export async function install(config: InstallRequest): Promise<InstallResponse> {
  const { data } = await setupClient.post<ApiResponse<InstallResponse>>('/setup/install', config)
  if (data?.code !== 0 || data.data?.restart !== true) {
    throw new Error(i18n.global.t('setup.status.invalidResponse'))
  }
  return data.data
}
