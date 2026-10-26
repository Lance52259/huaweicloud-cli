# ListPullTasks

This API is used to query a relay task.

- Service: Live (Live)
- API Version: v1
- Request: `GET /v1/{{project_id}}/pull/stream/task`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Access-Control-Allow-External
    optional    string    header    Service authentication token. If authentication is enabled for a service, **Access-Control-Allow-External** must be carried to access the service.
  --Access-Control-Allow-Internal
    optional    string    header    Service authentication token. If authentication is enabled for a service, **Access-Control-Allow-Internal** must be carried to access the service.
  --limit
    optional    integer    query    Number of records on each page.
  --offset
    optional    integer    query    Offset.
  --region
    optional    string    query    Task region.
  --task_id
    optional    string    query    Task ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Live ListPullTasks/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Live ListPullTasks/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Live ListPullTasks/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  task_infos.[N].task_id
    string    Task ID.
  task_infos.[N].status
    string    Task status.
  task_infos.[N].create_time
    string    Creation time.
  task_infos.[N].region
    string    Region where the task is executed.
  task_infos.[N].source_type
    string    Source type for stream pull
    **PullLivePushLive**: live-to-live
    **PullVodPushLive**: VOD-to-live
  task_infos.[N].source_urls.[N]
    array<string>    Source stream URL.
    If **source_type** is set to **PullLivePushLive**, only one URL can be entered.
    If **source_type** is set to **PullVodPushLive**, you can specify multiple source file URLs.
  task_infos.[N].domain
    string    Ingest domain name.
  task_infos.[N].app_name
    string    Application name.
  task_infos.[N].stream_name
    string    Stream name.
  task_infos.[N].push_args
    string    Stream push parameter.
  task_infos.[N].destination_url
    string    Complete target URL.
    If this parameter is specified, **domain**, **app_name**, and **stream_name** must be empty or not transferred.
  task_infos.[N].start_time
    string    Task start time. The time format is as follows:
    "2006-01-02T15:04:05Z"
  task_infos.[N].end_time
    string    Task end time. The time format is as follows:
    "2006-01-02T15:04:05Z"
    
    1. The end time must be later than the start time.
    2. The end time must be later than the current time.
    3. The interval between the end time and start time must be less than seven days.
  task_infos.[N].callback_events.[N]
    array<string>    List of callback events. If this parameter is left blank, callbacks are sent for all events.
    - **TaskStart**: task start callback
    - **TaskExit**: task stop callback
    - **VodSourceFileStart**: file switchover callback (available only for **PullVodPushLive** tasks)
    - **VodSourceFileFinish**: file playback completion callback (available only for **PullVodPushLive** tasks)
    - **ResetTaskConfig**: task update callback (available only for **PullVodPushLive** tasks)
    - **TaskAlarm**: alarm notifications
  task_infos.[N].callback_url
    string    Callback URL.
  task_infos.[N].backup_source_type
    string    Type of the standby source.
    - **PullLivePushLive**: livestreaming
    Note:
    1. This parameter is valid only when **source_type** is set to **PullVodPushLive**.
    2. When the primary source stream is interrupted, the system automatically switches to the standby source stream.
  task_infos.[N].backup_source_urls.[N]
    array<string>    Standby source URL. This parameter is valid only when **source_type** is set to **PullVodPushLive**.
  task_infos.[N].vod_loop_time
    string    The default value is **-1**.
    **-1**: infinite loop until the specified end time arrives; **N**: N rounds of playback based on the file list. Playback terminates when either the N rounds are completed or the specified end time is reached, whichever comes first.
    If this parameter is not transferred or is left empty (""), the default value takes effect.
  task_infos.[N].vod_start_video_index
    integer    Index of the file to be played. The value starts from 0, indicating the first file. The maximum value is len(source_urls) – 1.
  task_infos.[N].vod_start_video_time
    integer    Second from which the specified file is played.
  task_infos.[N].vod_refresh_type
    string    File switching mode when a task is modified.
    **immediate_new_source**: plays the content from the new source immediately.
    **continue_from_file_start**: resumes streaming from the beginning of the last interrupted URL/file.
    **continue_from_break_point**: resumes streaming from the exact breakpoint of the last interrupted URL/file (seamless continuation).
  request_id
    string    Request ID.
  total
    integer    Number of tasks.
```

## Output Examples

### Successful response example (HTTP 200)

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
### Error response example (HTTP 400)

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "Request Illegal",
  "request_id": "85968475-e92f-42db-a754-08e627b6d8dd"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "Request Illegal",
  "request_id": "85968475-e92f-42db-a754-08e627b6d8dd"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
