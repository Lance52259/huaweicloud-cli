# ListRtcClientQosDetails

查询用户通话质量指标数据。

可查询5天内的数据，mid 不为null，查询实时数据时，查询起止时间不超过24个小时，每次查询单个用户时，支持跨天查询。


- 云服务：CloudRTC（CloudRTC）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/rtc/client/qos/details`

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
  --app_id
    required    string    query    应用id
  --end_time
    required    string    query    查询结束时间。UTC时间，格式：yyyy-mm-ddThh:mm:ssZ，如2020-04-23T07:00:00Z
  --mid
    required    string    query    需查询的指标，填all则返回所有指标。多个指标使用','分割
    - appcpu：端侧APP CPU使用率（appCpu）
    - syscpu：端侧系统 CPU使用率（deviceCpu）
    - abit：端侧音频码率kpbs（bitrate）
    - vbit：端侧视频码率kbps（bitRate）
    - dbit：端侧辅流码率kbps（bitRate）
    - vfps：端侧视频帧率fps（actFrameRate）
    - dfps：端侧辅流帧率fps（actFrameRate）
    - vblock：端侧视频卡顿率（统计大于等于600ms视频卡顿）
    - dblock：端侧辅流卡顿率（统计大于等于600ms辅流卡顿）
    - aloss：端侧音频丢包率（pktLoss）
    - vloss：端侧视频丢包率（pktLoss）
    - dloss：端侧辅流丢包率（pktLoss）
    - vwidth：端侧视频分辨率宽（actPicW）
    - vheight：端侧视频分辨率高（actPicH）
    - dwidth：端侧辅流分辨率宽（actPicW）
    - dheight：端侧辅流分辨率高（actPicH）
    - ajitter：端侧音频抖动率（jitter）
    - artt：端侧音频时延（rtt）
    - vjitter：端侧视频抖动率（jitter）
    - vrtt：端侧视频时延（rtt）
    - djitter：端侧辅流抖动率（jitter）
    - drtt：端侧辅流时延（rtt）
  --room_id
    required    string    query    房间ID
  --start_time
    required    string    query    查询起始时间。UTC时间，格式：yyyy-mm-ddThh:mm:ssZ，如2020-04-23T06:00:00Z
  --direction
    optional    string    query    判断上下行数据
  --domain
    optional    string    query    域名
  --limit
    optional    integer    query    查询结果限制
  --offset
    optional    integer    query    查询偏移量
  --peer_id
    optional    string    query    需查询接收端用户id
  --stream_id
    optional    string    query    流号
  --time_type
    optional    string    query    查询的时间类型取值：stime 数据库打点时间，不填默认ctime查询
  --user_id
    optional    string    query    发送端用户
```

## 请求示例

1. 执行 `hcloud CloudRTC ListRtcClientQosDetails/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CloudRTC ListRtcClientQosDetails/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app_id": "value",
    "direction": "value",
    "domain": "value",
    "end_time": "value",
    "limit": 1,
    "mid": "value",
    "offset": 1,
    "peer_id": "value",
    "room_id": "value",
    "start_time": "value",
    "stream_id": "value",
    "time_type": "value",
    "user_id": "value"
  }
}
```

```bash
hcloud CloudRTC ListRtcClientQosDetails/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  room_id
    string    房间ID
  data.[N].uid
    string    用户id
  data.[N].peerid
    string    对端的用户ID，为0时表示本端上行数据
  data.[N].mid
    string    指标ID
  data.[N].data.[N].time
    string    采样时间。日期格式按照ISO8601表示法，并使用UTC时间。格式为YYYY-MM-DDThh:mm:ssZ
  data.[N].data.[N].value
    number    当前时间返回参数取值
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
  "error_msg": "Required String parameter 'app_id' is not present"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
