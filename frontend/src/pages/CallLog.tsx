import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { queryCallLog } from '../api/client'
import type { CallInfo } from '../types'

export default function CallLog() {
  const navigate = useNavigate()
  const [pageNum, setPageNum] = useState(1)
  const [list, setList] = useState<CallInfo[]>([])
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')

  const handleQuery = async () => {
    setLoading(true)
    setError('')
    try {
      const data = await queryCallLog({ pageNum, pageSize: 20 })
      setList(data)
    } catch (e: any) {
      setError(e.message)
    } finally {
      setLoading(false)
    }
  }

  const formatDate = (ts: number) => {
    const d = new Date(ts)
    return `${d.getFullYear()}-${String(d.getMonth()+1).padStart(2,'0')}-${String(d.getDate()).padStart(2,'0')} ${String(d.getHours()).padStart(2,'0')}:${String(d.getMinutes()).padStart(2,'0')}`
  }

  const formatDuration = (s: number) => {
    const m = Math.floor(s / 60)
    const sec = s % 60
    return m > 0 ? `${m}分${sec}秒` : `${sec}秒`
  }

  const typeIcon = (t: number) => t === 1 ? '📞' : t === 2 ? '📤' : '📴'

  return (
    <div style={styles.container}>
      <div style={styles.header}>
        <button style={styles.backBtn} onClick={() => navigate('/dashboard')}>← 返回</button>
        <h2 style={styles.title}>📞 通话记录</h2>
      </div>

      <div style={styles.card}>
        <button style={styles.button} onClick={handleQuery} disabled={loading}>
          {loading ? '查询中...' : '🔍 查询通话记录'}
        </button>

        {error && <div style={styles.error}>❌ {error}</div>}

        <div style={styles.list}>
          {list.map(item => (
            <div key={item.id} style={styles.item}>
              <div style={styles.itemHeader}>
                <span>{typeIcon(item.type)}</span>
                <span style={{ fontWeight: 600 }}>{item.name || item.number}</span>
                <span style={{ fontSize: 12, color: '#999' }}>{formatDate(item.date)}</span>
              </div>
              <div style={{ fontSize: 13, color: '#666' }}>
                {item.number} · {formatDuration(item.duration)}
              </div>
            </div>
          ))}
          {list.length === 0 && !loading && <p style={{ color: '#999', textAlign: 'center' }}>暂无数据</p>}
        </div>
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
  button: {
    width: '100%', padding: '10px 0', background: '#667eea', color: '#fff',
    border: 'none', borderRadius: 8, fontSize: 15, fontWeight: 600, cursor: 'pointer',
  },
  error: { background: '#fff0f0', color: '#d32f2f', padding: 12, borderRadius: 8, marginTop: 12, fontSize: 14 },
  list: { marginTop: 16 },
  item: { padding: '12px 0', borderBottom: '1px solid #f0f0f0' },
  itemHeader: { display: 'flex', alignItems: 'center', gap: 8, marginBottom: 4 },
}