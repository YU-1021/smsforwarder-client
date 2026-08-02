import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { querySms } from '../api/client'
import type { SmsInfo } from '../types'

const TYPES = [
  { value: 'all', label: '全部' },
  { value: 'inbox', label: '收件箱' },
  { value: 'sent', label: '发件箱' },
]

export default function SmsQuery() {
  const navigate = useNavigate()
  const [type, setType] = useState('all')
  const [keyword, setKeyword] = useState('')
  const [pageNum, setPageNum] = useState(1)
  const [list, setList] = useState<SmsInfo[]>([])
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')

  const handleQuery = async () => {
    setLoading(true)
    setError('')
    try {
      const data = await querySms({ type, pageNum, pageSize: 20, keyword })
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

  return (
    <div style={styles.container}>
      <div style={styles.header}>
        <button style={styles.backBtn} onClick={() => navigate('/dashboard')}>← 返回</button>
        <h2 style={styles.title}>📨 查询短信</h2>
      </div>

      <div style={styles.card}>
        <div style={styles.filterRow}>
          {TYPES.map(t => (
            <button
              key={t.value}
              style={{ ...styles.filterBtn, background: type === t.value ? '#667eea' : '#eee', color: type === t.value ? '#fff' : '#333' }}
              onClick={() => { setType(t.value); setPageNum(1) }}
            >{t.label}</button>
          ))}
        </div>

        <input
          style={styles.input}
          value={keyword}
          onChange={e => setKeyword(e.target.value)}
          placeholder="搜索关键词..."
          onKeyDown={e => e.key === 'Enter' && handleQuery()}
        />

        <button style={styles.button} onClick={handleQuery} disabled={loading}>
          {loading ? '查询中...' : '🔍 查询'}
        </button>

        {error && <div style={styles.error}>❌ {error}</div>}

        <div style={styles.list}>
          {list.map(item => (
            <div key={item.id} style={styles.item}>
              <div style={styles.itemHeader}>
                <span style={{ fontWeight: 600 }}>{item.address}</span>
                <span style={{ fontSize: 12, color: '#999' }}>{formatDate(item.date)}</span>
              </div>
              <div style={styles.itemBody}>{item.body}</div>
              <div style={{ fontSize: 12, color: '#999' }}>
                {item.type === 1 ? '收件' : '发件'} · {item.simDisplay}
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
  filterRow: { display: 'flex', gap: 8, marginBottom: 12 },
  filterBtn: { padding: '6px 16px', border: 'none', borderRadius: 16, cursor: 'pointer', fontSize: 13, fontWeight: 500 },
  input: {
    width: '100%', padding: '10px 12px', border: '1px solid #ddd', borderRadius: 8,
    fontSize: 14, marginBottom: 12,
  },
  button: {
    width: '100%', padding: '10px 0', background: '#667eea', color: '#fff',
    border: 'none', borderRadius: 8, fontSize: 15, fontWeight: 600, cursor: 'pointer',
  },
  error: { background: '#fff0f0', color: '#d32f2f', padding: 12, borderRadius: 8, marginTop: 12, fontSize: 14 },
  list: { marginTop: 16 },
  item: { padding: '12px 0', borderBottom: '1px solid #f0f0f0' },
  itemHeader: { display: 'flex', justifyContent: 'space-between', marginBottom: 4 },
  itemBody: { fontSize: 14, color: '#333', marginBottom: 4, lineHeight: 1.5, wordBreak: 'break-all' },
}