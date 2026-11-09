# UpdateIndividualStreamJob

Modifies a single stream recording job.

The job can be modified only in some scenarios.

- Service: CloudRTC (CloudRTC)
- API Version: v2
- Request: `PUT /v2/apps/{{app_id}}/individual-stream-jobs/{{job_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Project-Id
    optional    string    header    Project ID. This parameter is mandatory when AK/SK-based authentication is used.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory for AK/SK authentication.
  --app_id
    required    string    path    Application ID
  --job_id
    required    string    path    Task ID
  --record_param.record_rule_id
    optional    string    body    Recording rule ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CloudRTC UpdateIndividualStreamJob/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CloudRTC UpdateIndividualStreamJob/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "record_param": {
      "record_rule_id": "string"
    }
  },
  "path": {
    "app_id": "value",
    "job_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CloudRTC UpdateIndividualStreamJob/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Job ID.
  stream_name
    string    Stream name.
  app_id
    string    Application ID.
  room_id
    string    Room ID.
  user_id
    string    ID of the user who is selected. The ID must be unique in a single recording job.
  is_record_audio
    boolean    Whether to record audios.
    
    - true: Audios are recorded.
    - false: Audios are not recorded.
    
    The default value is true.
  video_type
    string    Video stream type. The options are camera stream and screen sharing stream. If this parameter is not specified, the video is not recorded.
    
    - CAMERASTREAM: camera video stream
    - SCREENSTREAM: screen sharing video stream
    
    The default value is CAMERASTREAM.
  select_stream_type
    string    Resolution level for pulling a window.
    
    - LD
    - SD
    - HD
    - FHD
    
    The default value is FHD.
  max_idle_time
    integer    Maximum duration of an idle channel.
    
    The value ranges from 5 to 43200. The default value is 30.
    
    Unit: second
    
    If the channel is not connected for a period longer than the value of this parameter, the recording program automatically exits. If the start request is called again after the exit, a new recording task is generated.
    
    The co-host refers to a joiner or publisher.
  record_param.record_rule_id
    string    Recording rule ID.
  create_time
    string    Creation time, for example, 2006-01-02T15:04:05.075Z. The time zone is UTC.
  update_time
    string    Update time, for example, 2006-01-02T15:04:05.075Z. The time zone is UTC.
  state
    string    Job status.
    
    - INIT: The job is being initialized.
    - RUNNING: The job is running.
    - STOPPED: The job has been stopped.
  stop_reason
    string    Job termination cause.
  description
    string    Detailed description of the job status.
  start_time
    string    Time when a job starts, for example, 2006-01-02T15:04:05.075Z. The time zone is UTC.
  stop_time
    string    Time when a job ends, for example, 2006-01-02T15:04:05.075Z. The time zone is UTC.
```

## Output Examples

### Successful response example (HTTP 200)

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
### Error response example (HTTP 400)

```json
{
  "error_code": "RTC.00001003",
  "error_msg": "InvalidParameterValue"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "RTC.00001003",
  "error_msg": "InvalidParameterValue"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "RTC.00002xxx",
  "error_msg": "InternalError"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
