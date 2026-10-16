# ListSmartLive

该接口用于查询某个智能直播间的直播任务列表。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/smart-live-rooms/{{room_id}}/smart-live-jobs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-App-UserId
    optional    string    header    第三方用户ID。不允许输入中文。
  --X-Project-Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
    
    格式为(YYYYMMDD'T'HHMMSS'Z')。
  --room_id
    required    string    path    直播间ID。
  --create_since
    optional    string    query    过滤创建时间>=输入时间的记录。
  --create_until
    optional    string    query    过滤创建时间<=输入时间的记录。
  --limit
    optional    integer    query    每页显示的条目数量。
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询。
  --sort_dir
    optional    string    query    排序方式。
    * asc：升序
    * desc：降序
    
    默认asc升序。
  --sort_key
    optional    string    query    排序字段，支持的排序方式有：
    - 按创建时间排序：create_time
    - 按更新时间排序：update_time
    - 按资产排序：asset_order
  --state
    optional    string    query    任务状态，默认所有状态。
    
    可多个状态查询，使用英文逗号分隔。
    
    如state=CREATING,PUBLISHED
```

## 请求示例

1. 执行 `hcloud MetaStudio ListSmartLive --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio ListSmartLive --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "room_id": "value"
  },
  "query": {
    "create_since": "value",
    "create_until": "value",
    "limit": 1,
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value",
    "state": "value"
  }
}
```

```bash
hcloud MetaStudio ListSmartLive --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    **参数解释**：
    数字人直播任务总数。
  smart_live_jobs.[N].job_id
    string    数字人直播任务ID。
  smart_live_jobs.[N].room_id
    string    直播间ID
  smart_live_jobs.[N].room_name
    string    直播间名称
  smart_live_jobs.[N].state
    string    数字人直播任务的状态。
    * WAITING: 等待
    * PROCESSING: 处理中
    * SUCCEED: 成功
    * FAILED: 失败
    * BLOCKED: 封禁
  smart_live_jobs.[N].duration
    number    **参数解释**：
    数字人直播时长，单位秒。
  smart_live_jobs.[N].start_time
    string    数字人直播任务开始时间。格式遵循：RFC 3339 如“2021-01-10T08:43:17Z”。
  smart_live_jobs.[N].end_time
    string    数字人直播任务结束时间。格式遵循：RFC 3339 如“2021-01-10T08:43:17Z”。
  smart_live_jobs.[N].error_info.error_code
    string    错误码。
  smart_live_jobs.[N].error_info.error_msg
    string    错误描述。
  smart_live_jobs.[N].create_time
    string    数字人直播任务创建时间。格式遵循：RFC 3339 如“2021-01-10T08:43:17Z”。
  smart_live_jobs.[N].lastupdate_time
    string    数字人直播任务最后更新时间。格式遵循：RFC 3339 如“2021-01-10T08:43:17Z”。
  smart_live_jobs.[N].rtc_room_info.app_id
    string    RTC应用ID。
  smart_live_jobs.[N].rtc_room_info.room_id
    string    RTC房间ID。
  smart_live_jobs.[N].rtc_room_info.users.[N].user_type
    string    用户类型。
    * CAPTURE: 直播助手，将摄像头获取视频流推送到RTC房间
    * ANIMATION: VDS服务，从RTC房间拉视频流生成动作数据
    * RENDER: 渲染服务，将动作数据渲染成数字人动画
    * PLAYER: 普通观看方，可选择原始视频流或者数字人动画视频流观看
    * INFERENCE_USER: 数字人推理端用户。从RTC房间接收音频流，并推送视频流到RTC房间
    * END_USER: 端侧用户。从推送音频流到RTC房间，并从RTC房间接收视频流
  smart_live_jobs.[N].rtc_room_info.users.[N].user_id
    string    RTC用户ID。
  smart_live_jobs.[N].rtc_room_info.users.[N].signature
    string    RTC鉴权token。
  smart_live_jobs.[N].rtc_room_info.users.[N].ctime
    integer    有效期。时间戳，单位：秒。
  smart_live_jobs.[N].live_event_report_url
    string    直播事件上报地址。用户将自行获取的直播间事件上报到此地址，用于触发智能互动，自动回复话术。
  smart_live_jobs.[N].live_event_callback_config.live_event_type_callback_url
    string    **参数解释**：
    直播事件回调地址，为https地址。
    **约束限制**：
    不涉及。
    **取值范围**：
    字符长度0-2048位。
    **默认取值**：
    不涉及。
  smart_live_jobs.[N].live_event_callback_config.auth_type
    string    **参数解释**：
    认证类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    * NONE：URL中自带认证。
    * MSS_A：HMACSHA256签名模式，在URL中追加参数hwSecret、hwTime。
      取值方式：hwSecret=hmac_sha256(Key, URI（live_event_callback_url）+ hwTime)&hwTime=hex(timestamp)
    * MSS_A_HEAD：HMACSHA256签名模式，参数hwSecret、hwTime放置在Head中。
      取值方式：x-hw-mss-secret=hmac_sha256(Key, URI（live_event_callback_url）+ hwTime)
        x-hw-mss-time=hex(timestamp)
    * MEITUAN_DEFAULT：仅用于美团平台调用回调使用。
  smart_live_jobs.[N].live_event_callback_config.key
    string    **参数解释**：
    密钥Key。
    **约束限制**：
    不涉及。
    **取值范围**：
    字符长度0-32位。
    **默认取值**：
    不涉及。
  smart_live_jobs.[N].live_event_callback_config.callback_event_type.[N]
    array<string>    回调的直播事件类型
    * SHOOT_SCRIPT_SWITCH，剧本段落切换事件
    * RTMP_STREAM_STATE_CHANGE，RTMP链接发生变化回调事件
    * REPLY_COMMAND_FINISH，回复播放完成通知
  smart_live_jobs.[N].rtc_callback_config.rtc_callback_event_type.[N]
    array<string>    回调的直播事件类型
    * LIVE_PROGRESS，直播剧本进度通知
    * REPLY_COMMAND_FINISH， 回复播放完成通知
  smart_live_jobs.[N].stream_duration
    number    **参数解释**：
    数字人直播推流时长，单位秒。
  smart_live_jobs.[N].block_reason
    string    封禁信息
  smart_live_jobs.[N].cover_url
    string    直播间封面图URL
  smart_live_jobs.[N].co_streamer_config.voice_config.voice_asset_id
    string    **参数解释**：
    音色资产ID，可以从资产库中查询。
    音色ID的查询操作，详见[查询预置音色ID](metastudio_02_0054.xml)。
    **约束限制**：
    不涉及。
    **取值范围**：
    字符长度1-256位。
    **默认取值**：
    不涉及。
  smart_live_jobs.[N].co_streamer_config.voice_config.speed
    integer    **参数解释**：
    语速。50表示0.5倍语速，100表示正常语速，200表示2倍语速。
    当取值为“100”时，表示一个成年人的正常语速，约为250字/分钟。
    
    **约束限制**：
    不涉及。
  smart_live_jobs.[N].co_streamer_config.voice_config.pitch
    integer    **参数解释**：
    音高。
    **约束限制**：
    不涉及。
  smart_live_jobs.[N].co_streamer_config.voice_config.volume
    integer    **参数解释**：
    音量。
    **约束限制**：
    不涉及。
  smart_live_jobs.[N].co_streamer_config.streamer_action
    string    **参数解释**：
    助播出声时主播行为设置。
    **约束限制**：
    不涉及
    **取值范围**：
    * SILENCE：静默
    * VOLUME_DOWN：音量降低
    
    **默认取值**：
    不涉及。
  smart_live_jobs.[N].live_job_log.interaction_records_url
    string    直播互动记录文件地址
  smart_live_jobs.[N].live_job_log.job_config_records_url
    string    任务配置记录文件地址
  smart_live_jobs.[N].live_job_log.scripts_records_url
    string    剧本播放记录文件地址
  smart_live_jobs.[N].live_job_log.command_reviced_records_url
    string    命令接受记录文件地址
  smart_live_jobs.[N].live_job_log.command_exec_records_url
    string    命令执行记录文件地址
  smart_live_jobs.[N].relation_live_platform_info.platform_id
    string    直播平台ID。
  smart_live_jobs.[N].relation_live_platform_info.platform
    string    直播平台。美团填写meituan
  smart_live_jobs.[N].relation_live_platform_info.account
    string    授权账号信息。
    美团平台对应：opBizCode
  smart_live_jobs.[N].relation_live_platform_info.live_id
    string    直播ID。如果配置，则段落切换回调中会携带该信息。
    美团对应liveId
  smart_live_jobs.[N].used_resource_type
    string    使用的资源类型。
    * PERIOD：包周期资源
    * ONDEMAND：按需资源
    * ONE_TIME：一次性资源
    * UNKNOW：未知资源类型。
  smart_live_jobs.[N].is_ai_mark_on
    boolean    AI标识开关
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "smart_live_jobs": [
    {
      "duration": 60,
      "end_time": "2022-01-18T16:30:36Z",
      "job_id": "26f06524-4f75-4b3a-a853-b649a21aaf66",
      "start_time": "2022-01-18T16:29:36Z",
      "state": "WAITING"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "MSS.00000003",
  "error_msg": "Invalid parameter"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "MSS.00000001",
  "error_msg": "Unauthorized"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "MSS.00000004",
  "error_msg": "Internal Error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
