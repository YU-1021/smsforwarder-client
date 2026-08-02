import { useState, useEffect } from 'react'
import { useNavigate } from 'react-router-dom'
import { getSettings, saveSettings, queryConfig } from '../api/client'
import type { ServerConfig, ServerHistory, ConfigData } from '../types'

const SAFETY_OPTIONS = [
  { value: 0, label: '无加密' },
  { value: 1, label: '签名密钥 (HmacSHA256)' },
  { value: 2, label: 'RSA 非对称加密' },
  { value: 3, label: 'SM4 对称加密' },
]

export default function Login() {
  const navigate = useNavigate()
  const [address, setAddress] = useState('http://192.168.1.100:9090')
  const [safetyMeasures, setSafetyMeasures] = useState(0)
  const [signKey, setSignKey] = useState('')
  const [configData, setConfigData] = useState<ConfigData | null>(null)
  const [histories, setHistories] = useState<ServerHistory[]>([])
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')
  const [connected, setConnected] = useState(false)

  useEffect(() => {
    getSettings().then(res => {
      setAddress(res.current.address)
      setSafetyMeasures(res.current.safetyMeasures)
      setSignKey(res.current.signKey)
      setHistories(res.histories)
    }).catch(() => {})
  }, [])

  const handleTest = async () => {
    setLoading(true)
    setError('')
    setConfigData(null)
    setConnected(false)

    try {
      await saveSettings({ address, safetyMeasures, signKey, timeTolerance: 600 })
      const cfg = await queryConfig()
      setConfigData(cfg)
      setConnected(true)
      // 刷新历史记录
      const settings = await getSettings()
      setHistories(settings.histories)
    } catch (e: any) {
      setError(e.message || '连接失败')
    } finally {
      setLoading(false)
    }
  }

  const handleEnter = () => {
    if (configData) {
      navigate('/dashboard', { state: { configData } })
    }
  }

  const selectHistory = (h: ServerHistory) => {
    setAddress(h.address)
    setSafetyMeasures(h.safetyMeasures)
    setSignKey(h.signKey)
  }

  return (
    <div style={styles.container}>
      <div style={styles.card}>
        <h1 style={styles.title}>📱 SmsForwarder</h1>
        <p style={styles.subtitle}>主动控制·客户端</p>

        <div style={styles.formGroup}>
          <label style={styles.label}>服务端地址</label>
          <input
            style={styles.input}
            value={address}
            onChange={e => setAddress(e.target.value)}
            placeholder="http://192.168.1.100:9090"
          />
        </div>

        <div style={styles.formGroup}>
          <label style={styles.label}>安全措施</label>
          <div style={styles.radioGroup}>
            {SAFETY_OPTIONS.map(opt => (
              <label key={opt.value} style={styles.radio}>
                <input
                  type="radio"
                  checked={safetyMeasures === opt.value}
                  onChange={() => setSafetyMeasures(opt.value)}
                />
                {opt.label}
              </label>
            ))}
          </div>
        </div>

        {safetyMeasures > 0 && (
          <div style={styles.formGroup}>
            <label style={styles.label}>
              {safetyMeasures === 1 ? '签名密钥' : safetyMeasures === 2 ? 'RSA 公钥' : 'SM4 密钥'}
            </label>
            <textarea
              style={{ ...styles.input, minHeight: 60, fontFamily: 'monospace' }}
              value={signKey}
              onChange={e => setSignKey(e.target.value)}
              placeholder="输入密钥..."
            />
          </div>
        )}

        <button
          style={{ ...styles.button, opacity: loading ? 0.6 : 1 }}
          onClick={handleTest}
          disabled={loading}
        >
          {loading ? '连接中...' : '🔗 测试连接'}
        </button>

        {error && <div style={styles.error}>❌ {error}</div>}

        {configData && (
          <div style={styles.success}>
            <p>✅ 连接成功！</p>
            <p>设备: {configData.extraDeviceMark}</p>
            <p>版本: {configData.versionName}</p>
            <p>SIM: {configData.extraSim1} / {configData.extraSim2}</p>
            <button style={styles.button} onClick={handleEnter}>
              🚀 进入控制台
            </button>
          </div>
        )}

        {histories.length > 0 && (
          <div style={styles.history}>
            <h3 style={{ margin: '12px 0 8px', fontSize: 14, color: '#666' }}>历史记录</h3>
            {histories.map((h, i) => (
              <div
                key={i}
                style={styles.historyItem}
                onClick={() => selectHistory(h)}
              >
                <span>📌 {h.deviceMark || h.address}</span>
                <span style={{ fontSize: 12, color: '#999' }}>
                  {['无加密', '签名', 'RSA', 'SM4'][h.safetyMeasures] || '未知'}
                </span>
              </div>
            ))}
          </div>
        )}
      </div>
    </div>
  )
}

const styles: Record<string, React.CSSProperties> = {
  container: {
    minHeight: '100vh',
    background: 'linear-gradient(135deg, #667eea 0%, #764ba2 100%)',
    display: 'flex',
    justifyContent: 'center',
    alignItems: 'center',
    padding: 20,
  },
  card: {
    background: '#fff',
    borderRadius: 16,
    padding: 32,
    maxWidth: 480,
    width: '100%',
    boxShadow: '0 8px 32px rgba(0,0,0,0.2)',
  },
  title: { textAlign: 'center', marginBottom: 4, fontSize: 28 },
  subtitle: { textAlign: 'center', color: '#666', marginBottom: 24, fontSize: 14 },
  formGroup: { marginBottom: 16 },
  label: { display: 'block', marginBottom: 6, fontWeight: 600, fontSize: 14 },
  input: {
    width: '100%',
    padding: '10px 12px',
    border: '1px solid #ddd',
    borderRadius: 8,
    fontSize: 14,
    outline: 'none',
  },
  radioGroup: { display: 'flex', flexDirection: 'column', gap: 4 },
  radio: { fontSize: 14, cursor: 'pointer', padding: '4px 0' },
  button: {
    width: '100%',
    padding: '12px 0',
    background: '#667eea',
    color: '#fff',
    border: 'none',
    borderRadius: 8,
    fontSize: 16,
    fontWeight: 600,
    cursor: 'pointer',
    marginTop: 8,
  },
  error: {
    background: '#fff0f0',
    color: '#d32f2f',
    padding: 12,
    borderRadius: 8,
    marginTop: 12,
    fontSize: 14,
  },
  success: {
    background: '#f0fdf4',
    color: '#166534',
    padding: 16,
    borderRadius: 8,
    marginTop: 12,
    fontSize: 14,
  },
  history: { marginTop: 16, borderTop: '1px solid #eee', paddingTop: 4 },
  historyItem: {
    padding: '8px 12px',
    cursor: 'pointer',
    borderRadius: 6,
    display: 'flex',
    justifyContent: 'space-between',
    alignItems: 'center',
    fontSize: 13,
  },
}