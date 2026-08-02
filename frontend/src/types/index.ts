// 与服务端通信的数据模型

export interface BaseRequest<T> {
  data: T
  timestamp: number
  sign?: string
}

export interface BaseResponse<T> {
  code: number
  msg: string
  data?: T
  timestamp: number
  sign?: string
}

export interface SimInfo {
  simSlotIndex: number
  mSubscriptionId: number
  carrierName: string
  displayNumber: string
  imsi: string
}

export interface ConfigData {
  enableApiClone: boolean
  enableApiSmsSend: boolean
  enableApiSmsQuery: boolean
  enableApiCallQuery: boolean
  enableApiContactQuery: boolean
  enableApiContactAdd: boolean
  enableApiBatteryQuery: boolean
  enableApiWol: boolean
  enableApiLocation: boolean
  extraDeviceMark: string
  extraSim1: string
  extraSim2: string
  simInfoList: SimInfo[]
  versionCode: number
  versionName: string
}

export interface SmsSendData {
  simSlot: number
  phoneNumbers: string[]
  msgContent: string
}

export interface SmsQueryData {
  type: string
  pageNum: number
  pageSize: number
  keyword: string
}

export interface SmsInfo {
  id: number
  address: string
  body: string
  date: number
  type: number
  simSlot: number
  simDisplay: string
}

export interface CallQueryData {
  pageNum: number
  pageSize: number
}

export interface CallInfo {
  id: number
  name: string
  number: string
  date: number
  duration: number
  type: number
}

export interface ContactQueryData {
  keyword: string
  limit: number
  offset: number
}

export interface ContactAddData {
  name: string
  phone: string
}

export interface ContactInfo {
  id: number
  name: string
  phone: string
  phoneType: number
}

export interface BatteryData {
  level: number
  temperature: number
  status: string
  voltage: number
}

export interface LocationData {
  latitude: number
  longitude: number
  address: string
  timestamp: number
}

export interface WolData {
  macAddress: string
  broadcastAddr: string
  port: number
}

export interface ServerConfig {
  address: string
  safetyMeasures: number
  signKey: string
  timeTolerance: number
}

export interface ServerHistory {
  address: string
  deviceMark: string
  signKey: string
  safetyMeasures: number
}

export interface SettingsResponse {
  current: ServerConfig
  histories: ServerHistory[]
}