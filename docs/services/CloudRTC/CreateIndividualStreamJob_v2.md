# CreateIndividualStreamJob

调用此接口接口启动单流任务。

API触发单流录制流名规则：{jobtype}\_{jobid}\_{roomid}\_{userid}

jobtype取值为's'代表单流录制。


- 云服务：CloudRTC（CloudRTC）
- 接口版本：v2
- 请求方式：`POST /v2/apps/{{app_id}}/individual-stream-jobs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Project-Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --app_id
    required    string    path    应用id
  --room_id
    required    string    body    房间id
  --user_id
    required    string    body    选看的用户id，单个录制任务内保证唯一
  --is_record_audio
    optional    boolean    body    是否录制音频。
    
    - true：录制音频
    - false：不录制音频
    
    缺省为true。
  --max_idle_time
    optional    integer    body    最长空闲频道时间。
    
    取值范围：[5，43200]，默认值为30。
    
    单位：秒。
    
    如果频道内无连麦方的状态持续超过该时间，录制程序会自动退出。退出后，再次调用start请求，会产生新的录制任务。
    
    连麦方指：joiner或者publisher的用户。
  --record_param.record_rule_id
    optional    string    body    录制规则id。
  --select_stream_type
    optional    string    body    指定窗口拉取的分辨率档位。
    
    - LD
    - SD
    - HD
    - FHD
    
    缺省为FHD。
  --video_type
    optional    string    body    标识视频流的类型，可选摄像头流或者屏幕分享流，未填写表示不录制视频。
    
    - CAMERASTREAM：摄像头视频流
    - SCREENSTREAM：屏幕分享视频流
    
    默认为CAMERASTREAM。
```

## 请求示例

1. 执行 `hcloud CloudRTC CreateIndividualStreamJob/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CloudRTC CreateIndividualStreamJob/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "is_record_audio": true,
    "max_idle_time": 1,
    "record_param": {
      "record_rule_id": "value"
    },
    "room_id": "value",
    "select_stream_type": "value",
    "user_id": "value",
    "video_type": "value"
  },
  "path": {
    "app_id": "value"
  }
}
```

```bash
hcloud CloudRTC CreateIndividualStreamJob/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  job_id
    string    任务编号
  stream_name
    string    流名
  app_id
    string    应用id
  room_id
    string    房间id
  user_id
    string    选看的用户id，单个录制任务内保证唯一
  is_record_audio
    boolean    是否录制音频。
    
    - true：录制音频
    - false：不录制音频
    
    缺省为true。
  video_type
    string    标识视频流的类型，可选摄像头流或者屏幕分享流，未填写表示不录制视频。
    
    - CAMERASTREAM：摄像头视频流
    - SCREENSTREAM：屏幕分享视频流
    
    默认为CAMERASTREAM。
  select_stream_type
    string    指定窗口拉取的分辨率档位。
    
    - LD
    - SD
    - HD
    - FHD
    
    缺省为FHD。
  max_idle_time
    integer    最长空闲频道时间。
    
    取值范围：[5，43200]，默认值为30。
    
    单位：秒。
    
    如果频道内无连麦方的状态持续超过该时间，录制程序会自动退出。退出后，再次调用start请求，会产生新的录制任务。
    
    连麦方指：joiner或者publisher的用户。
  record_param.record_rule_id
    string    录制规则id。
  create_time
    string    创建时间，形如“2006-01-02T15:04:05.075Z”，时区为：UTC
  update_time
    string    更新时间，形如“2006-01-02T15:04:05.075Z”，时区为：UTC
  state
    string    任务状态。
    
    - INIT：任务正在初始化
    - RUNNING：任务正在运行
    - STOPPED：任务已停止
  stop_reason
    string    任务结束原因
    - TENANT_STOP
    - EXCEED_MAX_IDLE_TIME
    - INTERNAL_ERROR
  description
    string    针对任务状态的详细信息描述
  start_time
    string    任务开始时间，形如“2006-01-02T15:04:05.075Z”，时区为：UTC
  stop_time
    string    任务完成时间，形如“2006-01-02T15:04:05.075Z”，时区为：UTC
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "app_id": 1,
  "create_time": "2006-01-02T15:04:05.075Z",
  "is_record_audio": true,
  "job_id": 1,
  "max_idle_time": 30,
  "record_param": {
    "record_rule_id": "5f5e172b9016ed5b0961a43"
  },
  "room_id": 100,
  "select_stream_type": "FHD",
  "start_time": "2006-01-02T15:04:05.075Z",
  "user_id": "user001",
  "video_type": "CAMERASTREAM"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "RTC.00001003",
  "error_msg": "InvalidParameterValue"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "RTC.00001003",
  "error_msg": "InvalidParameterValue"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "RTC.00002xxx",
  "error_msg": "InternalError"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
