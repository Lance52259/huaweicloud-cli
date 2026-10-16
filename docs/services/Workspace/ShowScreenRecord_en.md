# ShowScreenRecord

Queries screen recording details.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/screen-records/{{record_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --record_id
    required    string    path    UUID of a screen recording record.
```

## Examples

```bash
hcloud Workspace ShowScreenRecord --cli-profile=profileName --project_id=value --record_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Primary key UUID.
  desktop_id
    string    Desktop ID.
  desktop_name
    string    Desktop name.
  desktop_pool_id
    string    Desktop pool ID.
  username
    string    Username.
  size
    integer    File size, in bytes.
  type
    string    Screen recording type.
    - **FULL**: continuous screen recording
    - **INTERVAL**: interval-based screen recording
    - **OPERATION**: screen recording triggered by a specific user operation
    - **SESSION**: screen recording of the session lifecycle
  status
    string    Screen recording status.
    - **RECORDING**: being recorded
    - **REC_COMPLETED**: recording completed
    - **REC_FAILED**: recording failed
    - **UPLOADING**: recording being uploaded
    - **UPLOAD_COMPLETED**: upload completed
    - **UPLOAD_FAILED**: upload failed
  policy_id
    string    Specifies the policy ID.
  obs_bucket
    string    OBS bucket name.
  file_directory
    string    File directory.
  video_filename
    string    Screen recording file name.
  video_file_sha256
    string    SHA-256 of a screen recording file.
  event_filename
    string    Event file name.
  event_file_sha256
    string    SHA-256 of an event file.
  start_time
    string    Start time (2024-10-15T10:04:41.263Z).
  end_time
    string    End time (2024-10-15T11:04:41.263Z).
  update_time
    string    Update time (2024-10-15T11:04:41.263Z).
  duration
    integer    Video duration, in seconds.
  upload_type
    string    Upload type.
  site_type
    string    Site type.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "desktop_id": "7f1ac068-xxxx-xxxx-xxxx-535f4b315959",
  "desktop_name": "desktop01",
  "desktop_pool_id": "3cjh2068-xxxx-xxxx-xxxx-535f4b315364",
  "duration": 1826,
  "end_time": "2024-03-12 12:52:01",
  "event_filename": "video_089b2f9a3d80d3062f24c00ca4ed5cbd_wanghaha_yyyxx.mp4",
  "id": "8ac225c2781f230a01781f29b2e7xxxx",
  "size": 4262,
  "start_time": "2024-03-12 12:02:01",
  "status": "RECORDING",
  "type": "FULL",
  "update_time": "2024-03-12 12:52:01",
  "username": "chenxxx",
  "video_filename": "video_089b2f9a3d80d3062f24c00ca4ed5cbd_wanghaha_yyyyy.mp4"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
