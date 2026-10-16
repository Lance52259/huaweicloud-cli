# ListRtcHistoryQuality

查询质量指标过去每天的体验数据，可查询最近31天的数据。当天未结束，无法查询到当天的体验数据。

最大查询跨度31天。


- 云服务：CloudRTC（CloudRTC）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/rtc/history/quality`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Project-Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息，与路径参数中的项目ID相同。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --app
    required    string    query    应用标识
  --metric
    required    array<string>    query    查询的数据类型
    - JoinSuccessRate：加入房间成功率
    - JoinSuccess5SecsRate：5秒加入成功率
    - VideoFreezeRate：视频卡顿率
    - AudioFreezeRate：音频卡顿率
    - FirstVideoRecvTime：首帧视频接收耗时
    - FirstAudioRecvTime：首帧音频接收耗时
    - PullStreamSuccessRate：拉流成功率
    - PushStreamSuccessRate：推流成功率
    - VideoUpstreamExcellentTransRate：客户端视频上行优质传输率
    - AudioUpstreamExcellentTransRate：客户端音频上行优质传输率
    - VideoExcellentTransRate：端到端视频优质传输率
    - AudioExcellentTransRate：端到端音频优质传输率
    - VideoTransDelay：端到端视频网络时，单位为毫秒，取当天所有用户网络延迟的中位数
    - AudioTransDelay：端到端音频网络时延，单位为毫秒，取当天所有用户网络延迟的中位数
  --end_date
    optional    string    query    查询结束时间。UTC时间，格式：YYYY-MM-DD，如2020-04-23
  --start_date
    optional    string    query    查询起始时间。UTC时间，格式：YYYY-MM-DD，如2020-04-23，不写默认读取过去1天数据数据。
```

## 请求示例

1. 执行 `hcloud CloudRTC ListRtcHistoryQuality/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CloudRTC ListRtcHistoryQuality/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app": "value",
    "end_date": "value",
    "metric": [
      "value1"
    ],
    "start_date": "value"
  }
}
```

```bash
hcloud CloudRTC ListRtcHistoryQuality/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  quality.[N].date
    string    采样时间。日期格式按照ISO8601表示法，并使用UTC时间。格式为YYYY-MM-DD
  quality.[N].join_success_rate
    number    加入房间成功率参数取值，取值为1代表成功率100%
  quality.[N].join_success_in5secs_rate
    number    5s内加入房间成功率参数取值，取值为1代表成功率100%
  quality.[N].video_freeze_rate
    number    视频卡顿率参数取值，取值为1代表卡顿率100%
  quality.[N].audio_freeze_rate
    number    音频卡顿率参数取值，取值为1代表卡顿率100%
  quality.[N].first_video_recv_time
    integer    首帧视频接收耗时，单位毫秒
  quality.[N].first_audio_recv_time
    integer    首帧音频接收耗时，单位毫秒
  quality.[N].pull_stream_success_rate
    number    拉流成功率参数取值，取值为1代表成功率100%
  quality.[N].push_stream_success_rate
    number    推流成功率参数取值，取值为1代表成功率100%
  quality.[N].video_upstream_excellent_trans_rate
    number    客户端视频上行优质传输率，取值为1代表传输率100%
  quality.[N].audio_upstream_excellent_trans_rate
    number    客户端音频上行优质传输率，取值为1代表传输率100%
  quality.[N].video_excellent_trans_rate
    number    端到端视频优质传输率，取值为1代表传输率100%
  quality.[N].audio_excellent_trans_rate
    number    端到端音频优质传输率，取值为1代表传输率100%
  quality.[N].video_trans_delay
    number    端到端视频网络时延，单位为毫秒，取当天所有用户网络延迟的中位数。
  quality.[N].audio_trans_delay
    number    端到端音频网络时延，单位为毫秒，取当天所有用户网络延迟的中位数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "quality": [
    {
      "date": "2020-06-04T00:00:00Z",
      "join_success_rate": 0.99
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DATA.100011001",
  "error_msg": "Required String parameter 'app' is not present"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
