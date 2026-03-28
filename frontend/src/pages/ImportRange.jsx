import React from 'react'
import { Card, Form, Input, Button, message, Steps, Divider } from 'antd'
import { macAPI } from '../services/api'

const { TextArea } = Input

export function ImportRange() {
  const [form] = Form.useForm()
  const [current, setCurrent] = React.useState(0)
  const [importResult, setImportResult] = React.useState(null)

  const handleImport = async (values) => {
    try {
      const result = await macAPI.importRange(
        values.start_mac,
        values.end_mac,
        values.pms_key_configure_id,
        values.pms_order_id
      )
      setImportResult(result)
      setCurrent(1)
      message.success('号段导入成功')
    } catch (error) {
      message.error('导入失败：' + error.message)
    }
  }

  const validateMAC = (_, value) => {
    if (!value) return Promise.reject('请输入 MAC 地址')
    const macRegex = /^([0-9A-Fa-f]{2}[:-]){5}([0-9A-Fa-f]{2})$/
    if (!macRegex.test(value)) {
      return Promise.reject('MAC 地址格式不正确，应为 XX:XX:XX:XX:XX:XX')
    }
    return Promise.resolve()
  }

  return (
    <div>
      <div className="card">
        <div className="card-title">导入 MAC 号段</div>
        
        <Steps
          current={current}
          items={[
            { title: '填写信息', description: '输入号段范围' },
            { title: '导入完成', description: '查看导入结果' }
          ]}
          style={{ marginBottom: 24 }}
        />

        {current === 0 && (
          <Form form={form} layout="vertical" onFinish={handleImport}>
            <Form.Item
              name="start_mac"
              label="起始 MAC 地址"
              rules={[
                { required: true, message: '请输入起始 MAC 地址' },
                { validator: validateMAC }
              ]}
            >
              <Input placeholder="例如：00:1A:2B:00:00:00" />
            </Form.Item>

            <Form.Item
              name="end_mac"
              label="结束 MAC 地址"
              rules={[
                { required: true, message: '请输入结束 MAC 地址' },
                { validator: validateMAC }
              ]}
            >
              <Input placeholder="例如：00:1A:2B:00:00:FF" />
            </Form.Item>

            <Divider />

            <Form.Item
              name="pms_key_configure_id"
              label="PMS Key 配置 ID（可选）"
            >
              <Input placeholder="例如：key_cfg_001" />
            </Form.Item>

            <Form.Item
              name="pms_order_id"
              label="PMS 订单 ID（可选）"
            >
              <Input placeholder="例如：order_20260313" />
            </Form.Item>

            <Form.Item>
              <Button type="primary" htmlType="submit" size="large">
                开始导入
              </Button>
            </Form.Item>
          </Form>
        )}

        {current === 1 && importResult && (
          <div>
            <Card type="inner" title="导入结果" style={{ marginBottom: 16 }}>
              <p><strong>号段 ID:</strong> {importResult.range_id}</p>
              <p><strong>MAC 范围:</strong> {importResult.start_mac} ~ {importResult.end_mac}</p>
              <p><strong>总数量:</strong> {importResult.total_count.toLocaleString()}</p>
              <p><strong>状态:</strong> {importResult.status}</p>
            </Card>

            <Button onClick={() => {
              setCurrent(0)
              form.resetFields()
              setImportResult(null)
            }}>
              继续导入
            </Button>
          </div>
        )}
      </div>

      <div className="card">
        <div className="card-title">导入说明</div>
        <ul style={{ paddingLeft: 20, color: '#666' }}>
          <li>支持连续 MAC 号段导入</li>
          <li>单次导入建议不超过 100 万个 MAC 地址</li>
          <li>导入后号段状态为「空闲」，需要绑定 PMS 后才能使用</li>
          <li>MAC 地址格式：XX:XX:XX:XX:XX:XX（16 进制，冒号分隔）</li>
        </ul>
      </div>
    </div>
  )
}
