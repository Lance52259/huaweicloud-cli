# SetQosThreshold

该接口用于设置QoS告警阈值。仅旗舰版企业/标准版企业的企业管理员有权限设置。
> 仪表盘的QoS统计功能需要申请才能开通。请联系华为销售人员，并提供华为云会议企业ID。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`POST /v1/metrics/conference/threshold`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Access-Token
    required    string    header    Access Token。通过[[执行App ID鉴权](https://support.huaweicloud.com/api-meeting/meeting_21_0311.html)](tag:hws) [[执行App ID鉴权](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0311.html)](tag:hk)接口返回的accessToken。
  --thresholdType
    required    string    query    阈值类型：
    * AUDIO：音频相关阈值
    * VIDEO：视频相关阈值
    * SCREEN：屏幕共享相关阈值
    * CPU：CPU相关阈值
  --clientCpuMax.cpu
    optional    integer    body    CPU阈值设定值，单位为百分比(%)。
    取值范围：0 - 100。
  --jitter.receiving
    optional    integer    body    接收方向阈值设定值，单位为毫秒(ms)。
    取值范围：0 - 10000。
  --jitter.sending
    optional    integer    body    发送方向阈值设定值，单位为毫秒(ms)。
    取值范围：0 - 10000。
  --latency.receiving
    optional    integer    body    接收方向阈值设定值，单位为毫秒(ms)。
    取值范围：0 - 10000。
  --latency.sending
    optional    integer    body    发送方向阈值设定值，单位为毫秒(ms)。
    取值范围：0 - 10000。
  --packetLoss.receiving
    optional    integer    body    接收方向阈值设定值，单位为百分比(%)。
    取值范围：0 - 100。
  --packetLoss.sending
    optional    integer    body    发送方向阈值设定值，单位为百分比(%)。
    取值范围：0 - 100。
  --systemCpuMax.cpu
    optional    integer    body    CPU阈值设定值，单位为百分比(%)。
    取值范围：0 - 100。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Meeting SetQosThreshold --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting SetQosThreshold --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "clientCpuMax": {
      "cpu": 50
    },
    "jitter": {
      "receiving": 50,
      "sending": 50
    },
    "latency": {
      "receiving": 50,
      "sending": 50
    },
    "packetLoss": {
      "receiving": 50,
      "sending": 50
    },
    "systemCpuMax": {
      "cpu": 50
    }
  },
  "query": {
    "thresholdType": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Meeting SetQosThreshold --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    返回码
  message
    string    返回信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "0",
  "message": "OK"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "MBI.104000001",
  "error_msg": "The mandatory parameter is missing."
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "MBI.0000000004",
  "error_msg": "Illegal request."
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "MBI.104030001",
  "error_msg": "Insufficient permissions, non-flagship enterprise."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "MBI.105000001",
  "error_msg": "The server is busy."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
