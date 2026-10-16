# ShowQosThreshold

该接口用于查询QoS告警阈值。仅旗舰版企业/标准版企业的企业管理员有权限查询。
> 该接口用于查询QoS告警阈值。仅旗舰版企业/标准版企业的企业管理员有权限查询。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`GET /v1/metrics/conference/threshold`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Access-Token
    required    string    header    Access Token。通过[[执行App ID鉴权](https://support.huaweicloud.com/api-meeting/meeting_21_0311.html)](tag:hws) [[执行App ID鉴权](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0311.html)](tag:hk)接口返回的accessToken。
  --thresholdType
    required    string    query    阈值类型。
    * AUDIO：音频告警阈值
    * VIDEO：视频告警阈值
    * SCREEN：屏幕共享告警阈值
    * CPU：CPU告警阈值
```

## 请求示例

```bash
hcloud Meeting ShowQosThreshold --cli-profile=profileName --X-Access-Token=value --thresholdType=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  latency.receiving
    integer    自定义接收方向阈值，单位为毫秒(ms)
  latency.receivingDefault
    integer    默认接收方向阈值，单位为毫秒(ms)
  latency.sending
    integer    自定义发送方向阈值，单位为毫秒(ms)
  latency.sendingDefault
    integer    默认发送方向阈值，单位为毫秒(ms)
  jitter.receiving
    integer    自定义接收方向阈值，单位为毫秒(ms)
  jitter.receivingDefault
    integer    默认接收方向阈值，单位为毫秒(ms)
  jitter.sending
    integer    自定义发送方向阈值，单位为毫秒(ms)
  jitter.sendingDefault
    integer    默认发送方向阈值，单位为毫秒(ms)
  packetLoss.receiving
    integer    自定义接收方向阈值，单位为百分比(%)
  packetLoss.receivingDefault
    integer    默认接收方向阈值，单位为百分比(%)
  packetLoss.sending
    integer    自定义发送方向阈值，单位为百分比(%)
  packetLoss.sendingDefault
    integer    默认发送方向阈值，单位为百分比(%)
  clientCpuMax.cpu
    integer    自定义的cpu阈值，单位为百分比(%)
  clientCpuMax.cpuDefault
    integer    cpu阈值默认值，单位为百分比(%)
  systemCpuMax.cpu
    integer    自定义的cpu阈值，单位为百分比(%)
  systemCpuMax.cpuDefault
    integer    cpu阈值默认值，单位为百分比(%)
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "jitter": {
    "receiving": 500,
    "receivingDefault": 800,
    "sending": 500,
    "sendingDefault": 800
  },
  "latency": {
    "receiving": 500,
    "receivingDefault": 800,
    "sending": 500,
    "sendingDefault": 800
  },
  "packetLoss": {
    "receiving": 20,
    "receivingDefault": 50,
    "sending": 20,
    "sendingDefault": 50
  }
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
