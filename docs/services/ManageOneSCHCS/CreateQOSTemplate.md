# CreateQOSTemplate

创建QoS规格。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/orchestration/v3.0/fcvpc/qostemplates`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Language
    optional    string    header    语言信息。
  --accept_average_bandwidth
    required    integer    body    接收平均带宽。参数范围：1-10000。单位：Mbit/s。
  --accept_burst_size
    required    integer    body    接收突发大小。参数范围：1-10000。单位：Mbit/s。
  --accept_max_bandwidth
    required    integer    body    接收峰值带宽。参数范围：accept_average_bandwidth参数值-10000。单位：Mbit/s。
  --name
    required    string    body    QoS规格名称。
  --priority
    required    integer    body    发送优先级。参数范围：7（低），5（中），2（高） 默认：5。
  --send_average_bandwidth
    required    integer    body    发送平均带宽。参数范围：1-10000。单位：Mbit/s。
  --send_burst_size
    required    integer    body    发送突发大小。参数范围：1-10000。单位：Mbit/s。
  --send_max_bandwidth
    required    integer    body    发送峰值带宽。参数范围：send_average_bandwidth参数值-10000。单位：Mbit/s。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS CreateQOSTemplate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS CreateQOSTemplate --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "accept_average_bandwidth": 1,
    "accept_burst_size": 1,
    "accept_max_bandwidth": 1,
    "name": "value",
    "priority": 1,
    "send_average_bandwidth": 1,
    "send_burst_size": 1,
    "send_max_bandwidth": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS CreateQOSTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "qos_template_id": "2"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
