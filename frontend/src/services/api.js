import axios from 'axios'

const API_BASE = '/api/v1'
const API_KEY = 'mac_dev_key_2026'

const api = axios.create({
  baseURL: API_BASE,
  headers: {
    'X-API-Key': API_KEY,
    'Content-Type': 'application/json'
  }
})

export const macAPI = {
  // 获取号段列表
  listRanges: async () => {
    const response = await api.get('/ranges')
    return response.data
  },

  // 导入号段
  importRange: async (startMac, endMac, pmsKeyConfigureId, pmsOrderId) => {
    const response = await api.post('/ranges/import', {
      start_mac: startMac,
      end_mac: endMac,
      pms_key_configure_id: pmsKeyConfigureId,
      pms_order_id: pmsOrderId
    })
    return response.data
  },

  // 获取号段详情
  getRange: async (rangeId) => {
    const response = await api.get(`/ranges/${rangeId}`)
    return response.data
  },

  // 绑定 PMS
  bindRange: async (rangeId, data) => {
    const response = await api.post(`/ranges/${rangeId}/bind`, data)
    return response.data
  },

  // 回收号段
  recycleRange: async (rangeId, reason, operator) => {
    const response = await api.post(`/ranges/${rangeId}/recycle`, {
      recycle_reason: reason,
      operator
    })
    return response.data
  },

  // 激活 MAC
  activateMAC: async (macAddress, sn) => {
    const response = await api.post('/activate', {
      mac_address: macAddress,
      sn
    })
    return response.data
  },

  // 获取告警列表
  getAlerts: async (status = 'pending') => {
    const response = await api.get('/alerts', { params: { status } })
    return response.data
  },

  // 确认告警
  acknowledgeAlert: async (alertId, operator) => {
    const response = await api.post(`/alerts/${alertId}/acknowledge`, {
      acknowledged_by: operator
    })
    return response.data
  },

  // 健康检查
  healthCheck: async () => {
    const response = await axios.get('/health')
    return response.data
  }
}

export default api
