# ShowDetailOfEventTrace

事件轨迹详情，展示事件源到投递目标的投递情况。

- 云服务：EG（EG）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/events/trace/detail/{{trace_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --trace_id
    required    string    path    事件唯一标识
  --channel_id
    required    string    query    通道id
```

## 请求示例

```bash
hcloud EG ShowDetailOfEventTrace --cli-profile=profileName --project_id=value --trace_id=value --channel_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  eventId
    string    事件ID
  eventSource
    string    事件源
  eventType
    string    事件类型
  receiveTime
    string    接收时间
  channelId
    string    通道ID
  channelName
    string    通道名称
  deliverList.[N].subscriptionId
    string    订阅ID，全局唯一
  deliverList.[N].subscriptionName
    string    订阅名称
  deliverList.[N].successCounts
    integer    成功目标个数
  deliverList.[N].failCounts
    integer    失败目标个数
  deliverList.[N].allDeliverTimes
    integer    共投递次数
  deliverList.[N].deliverTargetList.[N].deliverTargetId
    string    投递目标ID，即事件目标ID
  deliverList.[N].deliverTargetList.[N].deliverTargetName
    string    投递目标名称，及事件目标名称
  deliverList.[N].deliverTargetList.[N].deliverStatus
    string    投递状态         SUCCESS Or  FAILED
  deliverList.[N].deliverTargetList.[N].deliverDetailList.[N].deliverTime
    string    投递时间   格式 yyyy/mm/dd xx:yy:zz
  deliverList.[N].deliverTargetList.[N].deliverDetailList.[N].deliverStatus
    string    投递状态     SUCCESS Or  FAILED
  deliverList.[N].deliverTargetList.[N].deliverDetailList.[N].deliverConsuming
    string    投递耗时，单位ms
  deliverList.[N].deliverTargetList.[N].deliverDetailList.[N].deliverRspCode
    string    投递响应码
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "channelId": "65688f41-81d4-479f-bd8f-9727e7595128",
  "channelName": "default",
  "deliverList": [
    {
      "allDeliverTimes": 7,
      "deliverTargetList": [
        {
          "deliverDetailList": [
            {
              "deliverConsuming": 1679049458706,
              "deliverRspCode": "",
              "deliverStatus": "FAILED",
              "deliverTime": "2023-03-17 18:37:38"
            },
            {
              "deliverConsuming": 0,
              "deliverRspCode": "",
              "deliverStatus": "FAILED",
              "deliverTime": "2023-03-17 18:37:38"
            },
            {
              "deliverConsuming": 0,
              "deliverRspCode": "",
              "deliverStatus": "FAILED",
              "deliverTime": "2023-03-17 18:37:38"
            },
            {
              "deliverConsuming": 0,
              "deliverRspCode": "",
              "deliverStatus": "FAILED",
              "deliverTime": "2023-03-17 18:37:38"
            },
            {
              "deliverConsuming": 0,
              "deliverRspCode": "",
              "deliverStatus": "FAILED",
              "deliverTime": "2023-03-17 18:37:38"
            },
            {
              "deliverConsuming": 0,
              "deliverRspCode": "",
              "deliverStatus": "FAILED",
              "deliverTime": "2023-03-17 18:37:38"
            },
            {
              "deliverConsuming": 0,
              "deliverRspCode": "",
              "deliverStatus": "FAILED",
              "deliverTime": "2023-03-17 18:37:38"
            }
          ],
          "deliverStatus": "fail",
          "deliverTargetId": "2ae78b38-46c5-4f64-a1d3-0fc6b0b9324e",
          "deliverTargetName": "HC.FunctionGraph"
        }
      ],
      "failCounts": 1,
      "subscriptionId": "83799a5c-4e3e-49e5-b2cf-a5aa38758ee0",
      "subscriptionName": "subscription-03us",
      "successCounts": 0
    }
  ],
  "eventId": "21637dd2-c4af-46e9-a4ba-f21b71deaa82",
  "eventSource": null,
  "eventType": null,
  "receiveTime": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
