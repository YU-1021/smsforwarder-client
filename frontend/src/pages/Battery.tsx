import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { queryBattery } from '../api/client'
import type { BatteryData } from '../types'

export default function Battery() {
  const navigate = useNavigate()
  const [data, setData] = useState<BatteryData | null>(null)
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')

  const handleQuery = async () => {
    setLoading(true)
    setError('')
    try {
      const d = await queryBattery()
      setData(d)
    } catch (e: any) {
      setError(e.message)
    } finally {
      setLoading(false)
    }
  }

  return (
    <div style={styles.container}>
      <div style={styles.header}>
        <button style={styles.backBtn} onClick={() => navigate('/dashboard')}>← 返回</button>
        <h2 style={styles.title}>🔋 电池信息</h2>
      </div>

      <div style={styles.card}>
        <button style={styles.button} onClick={handleQuery} disabled={loading}>
          {loading ? '查询中...' : '🔄 刷新'}
        </button>

        {error && <div style={styles.error}>❌ {error}</div>}

        {data && (
          <div style={styles.info}>
            <div style={styles.row}>
              <span>电量</span>
              <span style={{ fontSize: 24, fontWeight: 700, color: data.level > 20 ? '#22c55e' : '#ef4444' }}>
                {data.level}%
              </span>
            </div>
            <div style={styles.row}>
              <span>温度</span>
              <span>{data.temperature}℃</span>
            </div>
            <div style={styles.row}>
              <span>状态</span>
              <span>{data.status === 'charging' ? '充电中' : data.status === 'full' ? '已充满' : '未充电'}</span>
            </div>
            <div style={styles.row}>
              <span>电压</span>
              <span>{data.voltage}V</span>
            </div>
          </div>
        )}
      </div>
    </div>
  )
}

const styles: Record<string, React.CSSProperties> = {
  container: { minHeight: '100vh', background: '#f5f5f5', padding: 16 },
  header: { display: 'flex', alignItems: 'center', gap: 12, marginBottom: 16 },
  backBtn: { background: 'none', border: 'none', fontSize: 16, cursor: 'pointer', color: '#667eea' },
  title: { margin: 0, fontSize: 20 },
  card: { background: '#fff', borderRadius: 12, padding: 20, boxShadow: '0 2px 8px rgba(0,0,0,0.06)' },
  button: { width: '100%', padding: '10px 0', background: '#667eea', color: '#fff', border: 'none', borderRadius: 8, fontSize: 15, fontWeight: 600, cursor: 'pointer' },
  error: { background: '#fff0f0', color: '#d32f2f', padding: 12, borderRadius: 8, marginTop: 12, fontSize: 14 },
  info: { marginTop: 20 },
  row: { display: 'flex', justifyContent: 'space-between', alignItems: 'center', padding: '12px 0', borderBottom: '1px solid #f0f0f0', fontSize: 15 },
}