# ListRtcRealtimeNetwork

获取实时网络数据相关指标在某一时间段内每分钟的统计数据。

最大查询跨度1天。


- 云服务：CloudRTC（CloudRTC）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/rtc/realtime/network`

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
    required    string    query    查询的数据类型
    VideoUpstreamExcellentTransRate：客户端视频上行优质传输率;
    AudioUpstreamExcellentTransRate：客户端音频上行优质传输率;
    VideoExcellentTransRate：端到端视频优质传输率;
    AudioExcellentTransRate：端到端音频优质传输率;
  --sdk_type
    required    string    query    sdk类型
    - native: 非web版sdk;
    - webrtc: web版sdk;
  --end_time
    optional    string    query    查询结束时间。UTC时间，格式：YYYY-MM-DDThh:mm:ssZ，如2020-04-23T06:00:00Z，不写默认为当前时间。
  --room_id
    optional    string    query    房间ID
  --start_time
    optional    string    query    查询起始时间。UTC时间，格式：YYYY-MM-DDThh:mm:ssZ，如2020-04-23T06:00:00Z，不写默认读取过去1小时数据。
```

## 请求示例

1. 执行 `hcloud CloudRTC ListRtcRealtimeNetwork/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CloudRTC ListRtcRealtimeNetwork/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app": "value",
    "end_time": "value",
    "metric": "value",
    "room_id": "value",
    "sdk_type": "value",
    "start_time": "value"
  }
}
```

```bash
hcloud CloudRTC ListRtcRealtimeNetwork/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  network.[N].time
    string    采样时间。日期格式按照ISO8601表示法，并使用UTC时间。格式为YYYY-MM-DDThh:mm:ssZ
  network.[N].value
    number    当前时间返回参数取值
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "network": [
    {
      "time": "2020-06-04T07:00:00Z",
      "value": 0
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
