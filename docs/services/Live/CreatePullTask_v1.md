# CreatePullTask

根据租户指定的拉流源以及拉流任务信息创建直播拉流转推任务

- 云服务：Live（Live）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/pull/stream/task`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Access-Control-Allow-External
    optional    string    header    服务鉴权Token，服务开启鉴权，必须携带Access-Control-Allow-External访问服务。
  --Access-Control-Allow-Internal
    optional    string    header    服务鉴权Token，服务开启鉴权，必须携带Access-Control-Allow-Internal访问服务。
  --source_type
    required    string    body    拉流源类型
    PullLivePushLive：拉转推（拉直播推直播）
    PullVodPushLive：轮播（拉点播推直播）
  --source_urls.[N]
    required    array<string>    body    拉流源URL
    当 source_type 为 PullLivePushLive 时，只能填写一个URL
    当 source_type 为 PullVodPushLive 时，可以指定多个轮播源文件URL
  --app_name
    optional    string    body    推流app
  --backup_source_type
    optional    string    body    备源的类型
    - PullLivePushLive：直播
    注意事项：
    1. 仅当source_type为PullVodPushLive生效。
    2. 主直播源拉流中断时，自动使用备源进行拉流。
  --backup_source_urls.[N]
    optional    array<string>    body    备源URL，仅当source_type为PullVodPushLive生效。
  --callback_events.[N]
    optional    array<string>    body    要回调的事件列表（不填则回调全部）
    - TaskStart：任务启动回调
    - TaskExit：任务停止回调
    - VodSourceFileStart：仅PullVodPushLive可用，文件启动切换
    - VodSourceFileFinish：仅PullVodPushLive可用，文件播放完毕
    - ResetTaskConfig：仅PullVodPushLive可用，任务更新
    - TaskAlarm：用于告警事件通知
  --callback_url
    optional    string    body    回调接收地址
  --destination_url
    optional    string    body    完整的目标URL。
    如果指定此参数，domain、app_name和stream_name需要传入空字符串或不传。
  --domain
    optional    string    body    推流域名
  --dst_area
    optional    string    body    指定推流就近区域
  --end_time
    optional    string    body    任务结束时间，时间格式：
    "2006-01-02T15:04:05Z"
    必须大于开始时间，至多为开始时间+7天
  --push_args
    optional    string    body    推流参数
  --region
    optional    string    body    任务执行区域，如果指定推流域名，则region需要与推流域名直播源站一致，缺省为租户归属region
  --src_area
    optional    string    body    指定拉流就近区域
  --start_time
    optional    string    body    任务启动时间，时间格式：
    "2006-01-02T15:04:05Z"
    必须小于结束时间，缺省为当前时间
  --stream_name
    optional    string    body    推流流名
  --vod_loop_time
    optional    string    body    轮播播放次数，仅当source_type为PullVodPushLive生效。缺省值”-1”。-1：无限轮播，以结束时间为准；N：按文件列表播放N轮，以播放完成和结束时间先到的为准。不传、为空（""）时按缺省值生效
  --vod_refresh_type
    optional    string    body    轮播文件播放形式，仅当source_type为PullVodPushLive生效。缺省值immediate_new_source
    immediate_new_source：立即播放新的文件源
    continue_from_file_start：从上次断流URL文件重新播放（更新任务时有效）
    continue_from_break_point：从上次断流URL文件断流位置重新播放（更新任务时有效）
  --vod_start_video_index
    optional    integer    body    指定播放文件的下标，仅当source_type为PullVodPushLive生效。缺省值 0，从0开始表示第一个文件，最大值 len(source_urls)-1
  --vod_start_video_time
    optional    integer    body    缺省值 0，指定从上述指定文件的第几秒开始播放，仅当source_type为PullVodPushLive生效
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Live CreatePullTask/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Live CreatePullTask/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "app_name": "live",
    "backup_source_type": "PullLivePushLive",
    "backup_source_urls": [
      {}
    ],
    "callback_events": [
      {}
    ],
    "callback_url": "callback.example.com",
    "destination_url": "rtmp://publish.example.com/live/test",
    "domain": "publish.example.huawei.com",
    "dst_area": "cn-north",
    "end_time": "2018-05-19T21:00:00Z",
    "push_args": "arg1=value1",
    "region": "cn-north-4",
    "source_type": "PullLivePushLive",
    "source_urls": [
      {}
    ],
    "src_area": "cn-north",
    "start_time": "2018-05-19T18:00:00Z",
    "stream_name": "test",
    "vod_loop_time": -1,
    "vod_refresh_type": "immediate_new_source",
    "vod_start_video_index": 0,
    "vod_start_video_time": 0
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Live CreatePullTask/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    string    任务id
  request_id
    string    请求id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "85968475-e92f-42db-a754-08e627b6d8dd",
  "task_id": "7864b3dc-e92f-42db-a754-08e627b6d8dd"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "Request Illegal",
  "request_id": "85968475-e92f-42db-a754-08e627b6d8dd"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
