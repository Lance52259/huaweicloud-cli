# UpdateDeviceChannelStrategy

该接口用于设置GB/T28181设备的视频接入策略。用户可以通过设置接入策略定时自动进行设备的接入。

定时接入策略分为随机接入和连续接入两种采集类型。

- 随机接入：在开始时间和结束时间内，随机采集总时长为total_length参数值的视频。

- 连续接入：从开始时间连续采集时长为total_length参数值的视频。

- 云服务：VIS（VIS）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/devices/{{device_id}}/channels/{{channel_id}}/access-strategy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Project-Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --channel_id
    required    string    path    通道ID
  --device_id
    required    string    path    设备ID
  --end_time
    optional    string    body    一天中视频接入的结束时间，时间格式为HH:MM，取值范围是00:10～23:50。分钟数值须为10的倍数，如23:10、23:20等。end_time必须晚于start_time。第一次设置视频采集类型为RANDOM时，该参数必填。后续更新接入策略时，该参数可选采集类型为CONSECUTIVE时，该参数被忽略。
  --periodicity
    optional    string    body    采集周期，可选值如下。
    - ONCE：表示采集一次。
    - DAY：表示每天执行。
    
    默认值为DAY，不区分大小写。
  --random_strategy
    optional    string    body    视频采集类型，可选值如下。
    - RANDOM：表示使用随机采集方法。在开始时间和结束时间内，随机采集总时长为total_length参数值的视频。
    
      随机策略说明：
    
      一天内从start_time到end_time的时间，会随机分成若干个时间分片（总分片个数不超过6个），每个时间分片最短为10min，最长不超过total_length时间，每两个时间分片之间的间隔至少为20min。时间分片之间的间隔即视频起始时间的间隔，例如中间断开10min，也就是间隔至少20min。
    
    
      如果设置为每天执行采集（即“periodicity”为“DAY”），每天的时间分片会重新随机生成，以保证每天接入的时间分片不同。
    
    
      如果更新了接入策略（例如修改了start_time、total_length等参数），并且当前接入策略运行状态为ACTIVE，则会重新生成分片，其中分片开始时间早于当前时间的不会在当天执行，分片开始时间晚于当前时间的会在当天执行。
    
    - CONSECUTIVE：表示从开始时间连续采集时长为total_length参数值的视频。
    
    默认值为RANDOM，不区分大小写。
  --start_time
    optional    string    body    一天中视频接入的开始时间，时间格式为HH:MM，取值范围是00:10～23:40。分钟数值须为10的倍数，例如10:10、10:20、10:30等。第一次设置接入测略时，该参数必填。后续更新接入策略时，该参数可选。
  --state
    optional    string    body    视频接入状态，可选值如下。
    - ACTIVE：表示激活当前视频接入策略。
    - STOPPED：表示停止当前视频接入策略。
    
    默认值为STOPPED，不区分大小写。
  --total_length
    optional    integer    body    视频接入总采集时长，单位：分钟。参数值须为10的倍数，最小值为10分钟，最大值根据用户的配额决定。不同的视频采集类型，total_length有不同的配额设置：采集类型为RANDOM时，start_time加上total_length后的时间不能超过end_time。采集类型为CONSECUTIVE时，start_time加上total_length后的时间不能超过24:00，即采集时长不允许跨天。第一次设置接入测试略时，该参数必填。后续更新接入策略时，该参数可选。
```

## 请求示例

1. 执行 `hcloud VIS UpdateDeviceChannelStrategy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VIS UpdateDeviceChannelStrategy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "end_time": "value",
    "periodicity": "value",
    "random_strategy": "value",
    "start_time": "value",
    "state": "value",
    "total_length": 1
  },
  "path": {
    "channel_id": "value",
    "device_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud VIS UpdateDeviceChannelStrategy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result
    string    处理成功时返回
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": "success"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "VIS.0302",
  "error_msg": "Failed to find the device."
}
```

## 常见错误码

该云服务暂无内置错误码数据。
