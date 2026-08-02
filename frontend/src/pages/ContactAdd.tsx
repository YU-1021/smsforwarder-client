import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { addContact } from '../api/client'

export default function ContactAdd() {
  const navigate = useNavigate()
  const [name, setName] = useState('')
  const [phone, setPhone] = useState('')
  const [result, setResult] = useState('')
  const [loading, setLoading] = useState(false)

  const handleAdd = async () => {
    if (!name.trim() || !phone.trim()) return
    setLoading(true)
    setResult('')
    try {
      const res = await addContact({ name, phone })
      setResult(`✅ 添加成功: ${res.result}`)
      setName('')
      setPhone('')
    } catch (e: any) {
      setResult(`❌ 添加失败: ${e.message}`)
    } finally {
      setLoading(false)
    }
  }

  return (
    <div style={styles.container}>
      <div style={styles.header}>
        <button style={styles.backBtn} onClick={() => navigate('/contacts')}>← 返回</button>
        <h2 style={styles.title}>➕ 添加联系人</h2>
      </div>

      <div style={styles.card}>
        <label style={styles.label}>姓名</label>
        <input style={styles.input} value={name} onChange={e => setName(e.target.value)} placeholder="输入姓名" />

        <label style={styles.label}>手机号</label>
        <input style={styles.input} value={phone} onChange={e => setPhone(e.target.value)} placeholder="输入手机号" />

        <button style={styles.button} onClick={handleAdd} disabled={loading}>
          {loading ? '添加中...' : '💾 保存'}
        </button>

        {result && <div style={styles.result}>{result}</div>}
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
  label: { display: 'block', marginBottom: 6, fontWeight: 600, fontSize: 14, marginTop: 12 },
  input: { width: '100%', padding: '10px 12px', border: '1px solid #ddd', borderRadius: 8, fontSize: 14 },
  button: { width: '100%', padding: '12px 0', background: '#667eea', color: '#fff', border: 'none', borderRadius: 8, fontSize: 16, fontWeight: 600, cursor: 'pointer', marginTop: 16 },
  result: { marginTop: 12, padding: 12, borderRadius: 8, fontSize: 14, background: '#f0fdf4', color: '#166534' },
}