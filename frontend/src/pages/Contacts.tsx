import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { queryContacts } from '../api/client'
import type { ContactInfo } from '../types'

export default function Contacts() {
  const navigate = useNavigate()
  const [keyword, setKeyword] = useState('')
  const [list, setList] = useState<ContactInfo[]>([])
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')

  const handleQuery = async () => {
    setLoading(true)
    setError('')
    try {
      const data = await queryContacts({ keyword, limit: 50, offset: 0 })
      setList(data)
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
        <h2 style={styles.title}>👥 联系人</h2>
      </div>

      <div style={styles.card}>
        <div style={{ display: 'flex', gap: 8, marginBottom: 12 }}>
          <input
            style={{ ...styles.input, flex: 1 }}
            value={keyword}
            onChange={e => setKeyword(e.target.value)}
            placeholder="搜索联系人..."
            onKeyDown={e => e.key === 'Enter' && handleQuery()}
          />
          <button style={styles.smallBtn} onClick={handleQuery} disabled={loading}>
            {loading ? '...' : '🔍'}
          </button>
        </div>

        <button style={styles.linkBtn} onClick={() => navigate('/contact-add')}>
          ➕ 添加联系人
        </button>

        {error && <div style={styles.error}>❌ {error}</div>}

        <div style={styles.list}>
          {list.map(item => (
            <div key={item.id} style={styles.item}>
              <div style={{ fontWeight: 600 }}>{item.name}</div>
              <div style={{ fontSize: 13, color: '#666' }}>{item.phone}</div>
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
  input: { padding: '10px 12px', border: '1px solid #ddd', borderRadius: 8, fontSize: 14 },
  smallBtn: { padding: '10px 16px', background: '#667eea', color: '#fff', border: 'none', borderRadius: 8, cursor: 'pointer', fontSize: 16 },
  linkBtn: { background: 'none', border: '1px dashed #667eea', color: '#667eea', padding: '8px 16px', borderRadius: 8, cursor: 'pointer', fontSize: 14, width: '100%', marginBottom: 12 },
  error: { background: '#fff0f0', color: '#d32f2f', padding: 12, borderRadius: 8, marginTop: 12, fontSize: 14 },
  list: { marginTop: 12 },
  item: { padding: '10px 0', borderBottom: '1px solid #f0f0f0' },
}