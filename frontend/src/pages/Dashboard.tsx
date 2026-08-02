import { useLocation, useNavigate } from 'react-router-dom'
import { useEffect, useState } from 'react'
import type { ConfigData } from '../types'

interface Feature {
  key: string
  label: string
  icon: string
  path: string
  enabled: boolean
}

export default function Dashboard() {
  const navigate = useNavigate()
  const location = useLocation()
  const [configData, setConfigData] = useState<ConfigData | null>(null)

  useEffect(() => {
    const state = location.state as { configData?: ConfigData } | null
    if (state?.configData) {
      setConfigData(state.configData)
    } else {
      // 尝试从 sessionStorage 恢复
      const saved = sessionStorage.getItem('configData')
      if (saved) {
        setConfigData(JSON.parse(saved))
      } else {
        navigate('/')
      }
    }
  }, [location, navigate])

  useEffect(() => {
    if (configData) {
      sessionStorage.setItem('configData', JSON.stringify(configData))
    }
  }, [configData])

  if (!configData) return null

  const features: Feature[] = [
    { key: 'clone', label: '一键克隆', icon: '📋', path: '/clone', enabled: configData.enableApiClone },
    { key: 'sms-send', label: '发短信', icon: '✉️', path: '/sms-send', enabled: configData.enableApiSmsSend },
    { key: 'sms-query', label: '查短信', icon: '📨', path: '/sms-query', enabled: configData.enableApiSmsQuery },
    { key: 'call-log', label: '查通话', icon: '📞', path: '/call-log', enabled: configData.enableApiCallQuery },
    { key: 'contacts', label: '查话簿', icon: '👥', path: '/contacts', enabled: configData.enableApiContactQuery },
    { key: 'contact-add', label: '加话簿', icon: '➕', path: '/contact-add', enabled: configData.enableApiContactAdd },
    { key: 'battery', label: '查电量', icon: '🔋', path: '/battery', enabled: configData.enableApiBatteryQuery },
    { key: 'wol', label: 'WOL 唤醒', icon: '💻', path: '/wol', enabled: configData.enableApiWol },
    { key: 'location', label: '查定位', icon: '📍', path: '/location', enabled: configData.enableApiLocation },
  ]

  const enabledFeatures = features.filter(f => f.enabled)

  return (
    <div style={styles.container}>
      <div style={styles.header}>
        <button style={styles.backBtn} onClick={() => navigate('/')}>← 返回</button>
        <div>
          <h2 style={styles.title}>📱 {configData.extraDeviceMark}</h2>
          <p style={styles.version}>v{configData.versionName}</p>
        </div>
      </div>

      <div style={styles.simInfo}>
        <span>📶 {configData.extraSim1}</span>
        <span>📶 {configData.extraSim2}</span>
      </div>

      <div style={styles.grid}>
        {enabledFeatures.map(f => (
          <div
            key={f.key}
            style={styles.card}
            onClick={() => navigate(f.path)}
          >
            <div style={styles.icon}>{f.icon}</div>
            <div style={styles.cardLabel}>{f.label}</div>
          </div>
        ))}
      </div>

      {enabledFeatures.length === 0 && (
        <p style={{ textAlign: 'center', color: '#999', marginTop: 40 }}>
          服务端未启用任何功能，请先在服务端配置中开启
        </p>
      )}
    </div>
  )
}

const styles: Record<string, React.CSSProperties> = {
  container: { minHeight: '100vh', background: '#f5f5f5', padding: 16 },
  header: { display: 'flex', alignItems: 'center', gap: 12, marginBottom: 16 },
  backBtn: {
    background: 'none', border: 'none', fontSize: 16, cursor: 'pointer', color: '#667eea',
    padding: '8px 12px', borderRadius: 8,
  },
  title: { margin: 0, fontSize: 20 },
  version: { margin: '2px 0 0', fontSize: 12, color: '#999' },
  simInfo: {
    display: 'flex', gap: 12, marginBottom: 20, fontSize: 14, color: '#666',
    background: '#fff', padding: '10px 16', borderRadius: 10,
  },
  grid: {
    display: 'grid',
    gridTemplateColumns: 'repeat(3, 1fr)',
    gap: 12,
  },
  card: {
    background: '#fff',
    borderRadius: 12,
    padding: '20px 12px',
    textAlign: 'center',
    cursor: 'pointer',
    boxShadow: '0 2px 8px rgba(0,0,0,0.06)',
    transition: 'transform 0.1s',
  },
  icon: { fontSize: 32, marginBottom: 8 },
  cardLabel: { fontSize: 13, fontWeight: 500, color: '#333' },
}