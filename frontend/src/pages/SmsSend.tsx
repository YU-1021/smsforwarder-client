import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { sendSms } from '../api/client'

export default function SmsSend() {
  const navigate = useNavigate()
  const [simSlot, setSimSlot] = useState(1)
  const [phones, setPhones] = useState('')
  const [content, setContent] = useState('')
  const [result, setResult] = useState('')
  const [loading, setLoading] = useState(false)

  const handleSend = async () => {
    if (!phones.trim() || !content.trim()) return
    setLoading(true)
    setResult('')
    try {
      const phoneNumbers = phones.split(/[\n,，、\s]+/).filter(Boolean)
      const res = await sendSms({ simSlot, phoneNumbers, msgContent: content })
      setResult(`✅ 发送成功: ${res.result}`)
      setContent('')
    } catch (e: any) {
      setResult(`❌ 发送失败: ${e.message}`)
    } finally {
      setLoading(false)
    }
  }

  return (
    <div style={styles.container}>
      <div style={styles.header}>
        <button style={styles.backBtn} onClick={() => navigate('/dashboard')}>← 返回</button>
        <h2 style={styles.title}>✉️ 发送短信</h2>
      </div>

      <div style={styles.card}>
        <label style={styles.label}>发送卡槽</label>
        <div style={styles.radioGroup}>
          <label style={styles.radio}>
            <input type="radio" checked={simSlot === 1} onChange={() => setSimSlot(1)} /> SIM 1
          </label>
          <label style={styles.radio}>
            <input type="radio" checked={simSlot === 2} onChange={() => setSimSlot(2)} /> SIM 2
          </label>
        </div>

        <label style={styles.label}>接收号码（多个用换行/逗号分隔）</label>
        <textarea
          style={styles.textarea}
          value={phones}
          onChange={e => setPhones(e.target.value)}
          placeholder="13800138000"
          rows={3}
        />

        <label style={styles.label}>短信内容</label>
        <textarea
          style={styles.textarea}
          value={content}
          onChange={e => setContent(e.target.value)}
          placeholder="输入短信内容..."
          rows={5}
        />

        <button
          style={{ ...styles.button, opacity: loading ? 0.6 : 1 }}
          onClick={handleSend}
          disabled={loading}
        >
          {loading ? '发送中...' : '📤 发送'}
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
  radioGroup: { display: 'flex', gap: 16 },
  radio: { fontSize: 14, cursor: 'pointer' },
  textarea: {
    width: '100%', padding: 10, border: '1px solid #ddd', borderRadius: 8,
    fontSize: 14, fontFamily: 'inherit', resize: 'vertical',
  },
  button: {
    width: '100%', padding: '12px 0', background: '#667eea', color: '#fff',
    border: 'none', borderRadius: 8, fontSize: 16, fontWeight: 600, cursor: 'pointer', marginTop: 16,
  },
  result: { marginTop: 12, padding: 12, borderRadius: 8, fontSize: 14, background: '#f0fdf4', color: '#166534' },
}