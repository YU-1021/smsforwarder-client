import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { queryLocation } from '../api/client'
import type { LocationData } from '../types'

export default function Location() {
  const navigate = useNavigate()
  const [data, setData] = useState<LocationData | null>(null)
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')

  const handleQuery = async () => {
    setLoading(true)
    setError('')
    try {
      const d = await queryLocation()
      setData(d)
    } catch (e: any) {
      setError(e.message)
    } finally {
      setLoading(false)
    }
  }

  const formatDate = (ts: number) => {
    if (!ts) return '未知'
    const d = new Date(ts)
    return `${d.getFullYear()}-${String(d.getMonth()+1).padStart(2,'0')}-${String(d.getDate()).padStart(2,'0')} ${String(d.getHours()).padStart(2,'0')}:${String(d.getMinutes()).padStart(2,'0')}`
  }

  return (
    <div style={styles.container}>
      <div style={styles.header}>
        <button style={styles.backBtn} onClick={() => navigate('/dashboard')}>← 返回</button>
        <h2 style={styles.title}>📍 定位信息</h2>
      </div>

      <div style={styles.card}>
        <button style={styles.button} onClick={handleQuery} disabled={loading}>
          {loading ? '查询中...' : '🔄 获取定位'}
        </button>

        {error && <div style={styles.error}>❌ {error}</div>}

        {data && (
          <div style={styles.info}>
            <div style={styles.row}>
              <span>纬度</span>
              <span style={{ fontFamily: 'monospace' }}>{data.latitude}</span>
            </div>
            <div style={styles.row}>
              <span>经度</span>
              <span style={{ fontFamily: 'monospace' }}>{data.longitude}</span>
            </div>
            {data.address && (
              <div style={styles.row}>
                <span>地址</span>
                <span>{data.address}</span>
              </div>
            )}
            <div style={styles.row}>
              <span>更新时间</span>
              <span>{formatDate(data.timestamp)}</span>
            </div>
            {data.latitude && data.longitude && (
              <a
                href={`https://www.google.com/maps?q=${data.latitude},${data.longitude}`}
                target="_blank"
                rel="noopener noreferrer"
                style={styles.mapLink}
              >
                🗺️ 查看地图
              </a>
            )}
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
  mapLink: { display: 'block', textAlign: 'center', marginTop: 16, padding: 10, background: '#f0fdf4', borderRadius: 8, color: '#166534', textDecoration: 'none', fontWeight: 600 },
}