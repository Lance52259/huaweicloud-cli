# ListRtcHistoryScale

查询指标过去每天的规模数量，可查询最近31天的数据。当天未结束，无法查到当天的房间数与用户数。

最大查询跨度31天。


- 云服务：CloudRTC（CloudRTC）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/rtc/history/scale`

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
    - UserCount：通话人数，不同频道中的相同用户ID计为多人;
    - SessionCount：通话人次，用户每次加入频道计为一个通话人次;
    - RoomCount：房间数，从有用户加入房间到所有用户离开房间计为一个通话房间;
    - MaxOnlineUserCount：最大同时在线人数;
    - MaxOnlineRoomCount：最大同时在线房间数;
    - CommunicationDuration：音视频通话总时长;
    - VideoCommunicationDuration：视频通话总时长;
    - AudioCommunicationDuration：音频通话总时长;
  --end_date
    optional    string    query    查询结束时间。UTC时间，格式：YYYY-MM-DD，如2020-04-23
  --start_date
    optional    string    query    查询起始时间。UTC时间，格式：YYYY-MM-DD，如2020-04-23，不写默认读取过去1天数据数据。
```

## 请求示例

1. 执行 `hcloud CloudRTC ListRtcHistoryScale/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CloudRTC ListRtcHistoryScale/v1 --skeleton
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
hcloud CloudRTC ListRtcHistoryScale/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  scale.[N].date
    string    采样时间。日期格式按照ISO8601表示法，并使用UTC时间。格式为YYYY-MM-DD
  scale.[N].user_count
    integer    通话人数，指总的uid个数
  scale.[N].session_count
    integer    通话人次，指总的session个数
  scale.[N].room_count
    integer    房间数
  scale.[N].max_online_user_count
    integer    最大同时在线人数
  scale.[N].max_online_room_count
    integer    最大同时在线房间数
  scale.[N].communication_duration
    integer    音视频通话总时长，单位秒
  scale.[N].video_communication_duration
    integer    视频通话总时长，单位秒
  scale.[N].audio_communication_duration
    integer    音频通话总时长，单位秒
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "scale": [
    {
      "session_count": 1,
      "time": "2020-06-04T00:00:00Z",
      "user_count": 1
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
