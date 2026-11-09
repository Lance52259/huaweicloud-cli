# ModifyPullTask

This API is used to modify a relay task. The modifications take effect only when source_type is set to PullVodPushLive for the task.

- Service: Live (Live)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/pull/stream/task`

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
  --task_id
    required    string    body    Task ID.
  --callback_events.[N]
    optional    array<string>    body    List of events to be called back. If this parameter is left blank, all events are called back.
    - **TaskStart**: task start callback
    - **TaskExit**: task stop callback
    - **VodSourceFileStart**: file switchover callback (available only for **PullVodPushLive** tasks)
    - **VodSourceFileFinish**: file playback completion callback (available only for **PullVodPushLive** tasks)
    - **ResetTaskConfig**: task update callback (available only for **PullVodPushLive** tasks)
    - **TaskAlarm**: alarm event notification
  --dst_area
    optional    string    body    Ingest region.
  --end_time
    optional    string    body    Task end time. The time format is as follows:
    "2006-01-02T15:04:05Z"
    The end time must be later than the start time. The maximum allowed end time is seven days after the start time.
  --source_urls.[N]
    optional    array<string>    body    Source URL for stream pull.
  --src_area
    optional    string    body    Pull region.
  --start_time
    optional    string    body    Task start time. The time format is as follows:
    "2006-01-02T15:04:05Z"
    The start time must be earlier than the end time. The default value is the current time.
  --status
    optional    string    body    **pause**: disabled; **enable**: enabled
  --vod_loop_time
    optional    string    body    The default value is **-1**. **-1**: infinite loop until the specified end time arrives; **N**: N rounds of playback based on the file list. Playback terminates when either the N rounds are completed or the specified end time is reached, whichever comes first. If this parameter is not transferred or is left empty (""), the default value takes effect.
  --vod_refresh_type
    optional    string    body    The default value is **immediate_new_source**. The options are **immediate_new_source**, **continue_from_file_start**, and **continue_from_break_point**.
  --vod_start_video_index
    optional    integer    body    Index of the file to be played. The value starts from 0, indicating the first file. The maximum value is len(source_urls) – 1. The default value is **0**.
  --vod_start_video_time
    optional    integer    body    Second from which the specified file is played. The default value is **0**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Live ModifyPullTask/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Live ModifyPullTask/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "callback_events": [
      {}
    ],
    "dst_area": "string",
    "end_time": "2018-05-19T21:00:00Z",
    "source_urls": [
      {}
    ],
    "src_area": "string",
    "start_time": "2018-05-19T18:00:00Z",
    "status": "pause",
    "task_id": "string",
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
hcloud Live ModifyPullTask/v1 --cli-profile=profileName --cli-jsonInput=request.json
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
