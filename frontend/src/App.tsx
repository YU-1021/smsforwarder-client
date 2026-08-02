import { BrowserRouter, Routes, Route } from 'react-router-dom'
import Login from './pages/Login'
import Dashboard from './pages/Dashboard'
import SmsSend from './pages/SmsSend'
import SmsQuery from './pages/SmsQuery'
import CallLog from './pages/CallLog'
import Contacts from './pages/Contacts'
import ContactAdd from './pages/ContactAdd'
import Battery from './pages/Battery'
import Location from './pages/Location'
import Wol from './pages/Wol'
import Clone from './pages/Clone'

export default function App() {
  return (
    <BrowserRouter>
      <Routes>
        <Route path="/" element={<Login />} />
        <Route path="/dashboard" element={<Dashboard />} />
        <Route path="/sms-send" element={<SmsSend />} />
        <Route path="/sms-query" element={<SmsQuery />} />
        <Route path="/call-log" element={<CallLog />} />
        <Route path="/contacts" element={<Contacts />} />
        <Route path="/contact-add" element={<ContactAdd />} />
        <Route path="/battery" element={<Battery />} />
        <Route path="/location" element={<Location />} />
        <Route path="/wol" element={<Wol />} />
        <Route path="/clone" element={<Clone />} />
      </Routes>
    </BrowserRouter>
  )
}