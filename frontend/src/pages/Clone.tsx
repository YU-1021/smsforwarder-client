import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { clonePush, clonePull } from '../api/client'

export default function Clone() {
  const navigate = useNavigate()
  const [result, setResult] = useState('')
  const [loading, setLoading] = useState<string | null>(null)

  const handlePush = async () => {
    setLoading('push')
    setResult('')
    try {
      const res = await clonePush({})
      setResult(`✅ 配置已推送: ${res.result}`)
    } catch (e: any) {
      setResult(`❌ 推送失败: ${e.message}`)
    } finally {
      setLoading(null)
    }
  }

  const handlePull = async () => {
    setLoading('pull')
    setResult('')
    try {
      const data = await clonePull()
      setResult(`✅ 配置已拉取，共 ${JSON.stringify(data).length} 字节`)
    } catch (e: any) {
      setResult(`❌ 拉取失败: ${e.message}`)
    } finally {
      setLoading(null)
    }
  }

  return (
    <div style={styles.container}>
      <div style={styles.header}>
        <button style={styles.backBtn} onClick={() => navigate('/dashboard')}>← 返回</button>
        <h2 style={styles.title}>📋 一键克隆</h2>
      </div>

      <div style={styles.card}>
        <p style={{ fontSize: 14, color: '#666', marginBottom: 20, lineHeight: 1.6 }}>
          一键克隆可以将本机的配置（发送通道、转发规则、Frpc 配置等）推送到服务端，
          或从服务端拉取配置到本机。
        </p>

        <div style={{ display: 'flex', gap: 12 }}>
          <button
            style={{ ...styles.button, flex: 1, opacity: loading === 'push' ? 0.6 : 1 }}
            onClick={handlePush}
            disabled={loading !== null}
          >
            {loading === 'push' ? '推送中...' : '📤 推送配置'}
          </button>
          <button
            style={{ ...styles.button, flex: 1, background: '#22c55e', opacity: loading === 'pull' ? 0.6 : 1 }}
            onClick={handlePull}
            disabled={loading !== null}
          >
            {loading === 'pull' ? '拉取中...' : '📥 拉取配置'}
          </button>
        </div>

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
  button: { padding: '12px 0', background: '#667eea', color: '#fff', border: 'none', borderRadius: 8, fontSize: 15, fontWeight: 600, cursor: 'pointer' },
  result: { marginTop: 16, padding: 12, borderRadius: 8, fontSize: 14, background: '#f0fdf4', color: '#166534' },
}