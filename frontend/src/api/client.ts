import type {
  ConfigData, SmsSendData, SmsQueryData, SmsInfo,
  CallQueryData, CallInfo,
  ContactQueryData, ContactAddData, ContactInfo,
  BatteryData, LocationData, WolData,
  SettingsResponse, ServerConfig, ServerHistory,
} from '../types'

const BASE = '/api'

async function request<T>(url: string, body?: unknown): Promise<T> {
  const res = await fetch(BASE + url, {
    method: body ? 'POST' : 'GET',
    headers: body ? { 'Content-Type': 'application/json' } : undefined,
    body: body ? JSON.stringify(body) : undefined,
  })
  if (!res.ok) {
    const err = await res.json().catch(() => ({ message: res.statusText }))
    throw new Error(err.message || `HTTP ${res.status}`)
  }
  return res.json()
}

// 配置相关
export const getSettings = () => request<SettingsResponse>('/settings')
export const saveSettings = (cfg: ServerConfig) => request<{ status: string }>('/settings', cfg)

// 服务端通信
export const queryConfig = () => request<ConfigData>('/config/query')
export const sendSms = (data: SmsSendData) => request<{ result: string }>('/sms/send', data)
export const querySms = (data: SmsQueryData) => request<SmsInfo[]>('/sms/query', data)
export const queryCallLog = (data: CallQueryData) => request<CallInfo[]>('/call/query', data)
export const queryContacts = (data: ContactQueryData) => request<ContactInfo[]>('/contact/query', data)
export const addContact = (data: ContactAddData) => request<{ result: string }>('/contact/add', data)
export const queryBattery = () => request<BatteryData>('/battery/query')
export const queryLocation = () => request<LocationData>('/location/query')
export const sendWol = (data: WolData) => request<{ result: string }>('/wol/send', data)
export const clonePush = (data: unknown) => request<{ result: string }>('/clone/push', data)
export const clonePull = () => request<unknown>('/clone/pull')