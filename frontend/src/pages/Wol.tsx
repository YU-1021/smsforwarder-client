import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { sendWol } from '../api/client'

export default function Wol() {
  const navigate = useNavigate()
  const [macAddress, setMacAddress] = useState('')
  const [broadcastAddr, setBroadcastAddr] = useState('192.168.1.255')
  const [port, setPort] = useState(9)
  const [result, setResult] = useState('')
  const [loading, setLoading] = useState(false)

  const handleSend = async () => {
    if (!macAddress.trim()) return
    setLoading(true)
    setResult('')
    try {
      const res = await sendWol({ macAddress, broadcastAddr, port })
      setResult(`✅ WOL 已发送: ${res.result}`)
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
        <h2 style={styles.title}>💻 WOL 网络唤醒</h2>
      </div>

      <div style={styles.card}>
        <label style={styles.label}>MAC 地址</label>
        <input
          style={styles.input}
          value={macAddress}
          onChange={e => setMacAddress(e.target.value)}
          placeholder="AA:BB:CC:DD:EE:FF"
        />

        <label style={styles.label}>广播地址</label>
        <input
          style={styles.input}
          value={broadcastAddr}
          onChange={e => setBroadcastAddr(e.target.value)}
          placeholder="192.168.1.255"
        />

        <label style={styles.label}>端口</label>
        <input
          style={styles.input}
          type="number"
          value={port}
          onChange={e => setPort(parseInt(e.target.value) || 9)}
          placeholder="9"
        />

        <button style={styles.button} onClick={handleSend} disabled={loading}>
          {loading ? '发送中...' : '⚡ 发送 WOL 唤醒包'}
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
  input: { width: '100%', padding: '10px 12px', border: '1px solid #ddd', borderRadius: 8, fontSize: 14, fontFamily: 'monospace' },
  button: { width: '100%', padding: '12px 0', background: '#667eea', color: '#fff', border: 'none', borderRadius: 8, fontSize: 16, fontWeight: 600, cursor: 'pointer', marginTop: 16 },
  result: { marginTop: 12, padding: 12, borderRadius: 8, fontSize: 14, background: '#f0fdf4', color: '#166534' },
}