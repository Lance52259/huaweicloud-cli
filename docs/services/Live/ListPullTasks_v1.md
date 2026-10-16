# ListPullTasks

查询直播拉流转推任务。

- 云服务：Live（Live）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/pull/stream/task`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Access-Control-Allow-External
    optional    string    header    服务鉴权Token，服务开启鉴权，必须携带Access-Control-Allow-External访问服务。
  --Access-Control-Allow-Internal
    optional    string    header    服务鉴权Token，服务开启鉴权，必须携带Access-Control-Allow-Internal访问服务。
  --limit
    optional    integer    query    每页记录数
  --offset
    optional    integer    query    偏移量
  --region
    optional    string    query    任务所在区域
  --task_id
    optional    string    query    任务id
```

## 请求示例

1. 执行 `hcloud Live ListPullTasks/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Live ListPullTasks/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "region": "value",
    "task_id": "value"
  }
}
```

```bash
hcloud Live ListPullTasks/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_infos.[N].task_id
    string    任务id
  task_infos.[N].status
    string    任务状态
  task_infos.[N].create_time
    string    创建时间
  task_infos.[N].region
    string    任务执行区域
  task_infos.[N].source_type
    string    拉流源类型
    PullLivePushLive：拉转推（拉直播推直播）
    PullVodPushLive：轮播（拉点播推直播）
  task_infos.[N].source_urls.[N]
    array<string>    拉流源URL
    当 source_type 为 PullLivePushLive 时，只能填写一个URL
    当 source_type 为 PullVodPushLive 时，可以指定多个轮播源文件URL
  task_infos.[N].domain
    string    推流域名
  task_infos.[N].app_name
    string    推流app
  task_infos.[N].stream_name
    string    推流流名
  task_infos.[N].push_args
    string    推流参数
  task_infos.[N].destination_url
    string    完整的目标URL。
    如果指定此参数，domain、app_name和stream_name需要传入空字符串或不传。
  task_infos.[N].start_time
    string    任务启动时间，时间格式：
    "2006-01-02T15:04:05Z"
  task_infos.[N].end_time
    string    任务结束时间，时间格式：
    "2006-01-02T15:04:05Z"
    
    1. 结束时间必须大于开始时间；
    2. 结束时间必须大于当前时间；
    3. 结束时间 和 开始时间 间隔必须小于七天。
  task_infos.[N].callback_events.[N]
    array<string>    要回调的事件列表（不填则回调全部）
    - TaskStart：任务启动回调
    - TaskExit：任务停止回调
    - VodSourceFileStart：仅PullVodPushLive可用，文件启动切换
    - VodSourceFileFinish：仅PullVodPushLive可用，文件播放完毕
    - ResetTaskConfig：仅PullVodPushLive可用，任务更新
    - TaskAlarm：用于告警事件通知
  task_infos.[N].callback_url
    string    回调接收地址
  task_infos.[N].backup_source_type
    string    备源的类型
    - PullLivePushLive：直播
    注意事项：
    1. 仅当source_type为PullVodPushLive生效。
    2. 主直播源拉流中断时，自动使用备源进行拉流。
  task_infos.[N].backup_source_urls.[N]
    array<string>    备源URL，仅当source_type为PullVodPushLive生效。
  task_infos.[N].vod_loop_time
    string    缺省值”-1”
    -1：无限轮播，以结束时间为准；N：按文件列表播放N轮，以播放完成和结束时间先到为准。
    不传、为空（""）时按缺省值生效
  task_infos.[N].vod_start_video_index
    integer    指定播放文件的下标，从0开始表示第一个文件，最大值 len(source_urls)-1
  task_infos.[N].vod_start_video_time
    integer    指定从上述指定文件的第几秒开始播放
  task_infos.[N].vod_refresh_type
    string    修改任务时文件切换方式
    immediate_new_source：立即播放新的拉流源内容
    continue_from_file_start：从上次断流url文件重新开始推流
    continue_from_break_point：从上次断流url文件断流位置开始推流（续上）
  request_id
    string    请求id
  total
    integer    任务条目数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "85968475-e92f-42db-a754-08e627b6d8dd",
  "task_infos": [
    {
      "app_name": "live",
      "backup_source_type": "PullLivePushLive",
      "backup_source_urls": [
        "rtmp://play.example.huawei.com/live/stream1_bak"
      ],
      "callback_events": [
        "TaskStart",
        "TaskExit",
        "TaskAlarm"
      ],
      "callback_url": "callback.example.com",
      "create_time": "2018-05-19T10:00:00Z",
      "destination_url": "",
      "domain": "publish.example.huawei.com",
      "end_time": "2018-05-19T21:00:00Z",
      "push_args": "arg1=value1",
      "region": "cn-north-4",
      "source_type": "PullLivePushLive",
      "source_urls": [
        "rtmp://play.example.huawei.com/live/stream1"
      ],
      "start_time": "2018-05-19T18:00:00Z",
      "status": "suspend",
      "stream_name": "test",
      "task_id": "7864b3dc-e92f-42db-a754-08e627b6d8dd"
    }
  ],
  "total": 1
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
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "Request Illegal",
  "request_id": "85968475-e92f-42db-a754-08e627b6d8dd"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
