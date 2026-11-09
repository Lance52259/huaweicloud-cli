# CreatePullTask

This API is used to create a relay task for pulling a stream from an external source and pushing it based on the settings specified by the tenant.

- Service: Live (Live)
- API Version: v1
- Request: `POST /v1/{{project_id}}/pull/stream/task`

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
  --source_type
    required    string    body    Source stream type.
    **PullLivePushLive**: live-to-live
    **PullVodPushLive**: VOD-to-live
  --source_urls.[N]
    required    array<string>    body    Source stream URL.
    If **source_type** is set to **PullLivePushLive**, only one URL can be entered.
    If **source_type** is set to **PullVodPushLive**, you can specify multiple source file URLs.
  --app_name
    optional    string    body    Application name.
  --backup_source_type
    optional    string    body    Type of the standby source.
    - **PullLivePushLive**: livestreaming
    Note:
    1. This parameter is valid only when **source_type** is set to **PullVodPushLive**.
    2. When the primary source stream is interrupted, the system automatically switches to the standby source stream.
  --backup_source_urls.[N]
    optional    array<string>    body    Standby source URL. This parameter is valid only when **source_type** is set to **PullVodPushLive**.
  --callback_events.[N]
    optional    array<string>    body    List of callback events. If this parameter is left blank, callbacks are sent for all events.
    - **TaskStart**: task start callback
    - **TaskExit**: task stop callback
    - **VodSourceFileStart**: file switchover callback (available only for **PullVodPushLive** tasks)
    - **VodSourceFileFinish**: file playback completion callback (available only for **PullVodPushLive** tasks)
    - **ResetTaskConfig**: task update callback (available only for **PullVodPushLive** tasks)
    - **TaskAlarm**: alarm notifications
  --callback_url
    optional    string    body    Callback URL.
  --destination_url
    optional    string    body    Complete target URL.
    If this parameter is specified, **domain**, **app_name**, and **stream_name** must be empty or not transferred.
  --domain
    optional    string    body    Ingest domain name.
  --dst_area
    optional    string    body    Ingest region.
  --end_time
    optional    string    body    Task end time. The time format is as follows:
    "2006-01-02T15:04:05Z"
    The end time must be later than the start time. The maximum allowed end time is seven days after the start time.
  --push_args
    optional    string    body    Stream push parameter.
  --region
    optional    string    body    Task execution region. If an ingest domain name is specified, use the region of the origin server of the ingest domain name. The default value is the region that the tenant belongs to.
  --src_area
    optional    string    body    Pull region.
  --start_time
    optional    string    body    Task start time. The time format is as follows:
    "2006-01-02T15:04:05Z"
    The start time must be earlier than the end time. The default value is the current time.
  --stream_name
    optional    string    body    Stream name.
  --vod_loop_time
    optional    string    body    Number of playback rounds. This parameter is valid only when **source_type** is set to **PullVodPushLive**. The default value is **-1**. **-1**: plays the file list on an infinite loop until the specified end time arrives; **N**: plays the file list for N rounds. Playback stops when the round count is exhausted or the end time is reached, whichever comes first. If this parameter is not transferred or is left empty (""), the default value takes effect.
  --vod_refresh_type
    optional    string    body    Playback mode of source files. This parameter is valid only when **source_type** is set to **PullVodPushLive**. Default value: **immediate_new_source**
    **immediate_new_source: immediately starts playback from a new file.
    **continue_from_file_start**: resumes playback from the start of the last file that was streamed. This option is valid only for task updates.
    continue_from_break_point: resumes playback from the exact breakpoint of the last file that was streamed. This option is valid only for task updates.
  --vod_start_video_index
    optional    integer    body    Index of the file to be played. This parameter is valid only when **source_type** is set to **PullVodPushLive**. The default value is **0**, indicating that the playback starts from the first file. The maximum value is len(source_urls) – 1.
  --vod_start_video_time
    optional    integer    body    The default value is **0**. This parameter indicates the second from which the specified file is played. This parameter is valid only when **source_type** is set to **PullVodPushLive**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Live CreatePullTask/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Live CreatePullTask/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Live CreatePullTask/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  task_id
    string    Task ID.
  request_id
    string    Request ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "85968475-e92f-42db-a754-08e627b6d8dd",
  "task_id": "7864b3dc-e92f-42db-a754-08e627b6d8dd"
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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
