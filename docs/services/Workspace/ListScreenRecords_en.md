# ListScreenRecords

Queries screen recording records.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/screen-records`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --desktop_id
    optional    string    query    Filters results by desktop ID.
  --desktop_names
    optional    string    query    Desktop name list. Use commas (,) to separate multiple desktop names. A maximum of 100 desktop names are supported.
  --end_time
    optional    string    query    End time. The format is yyyy-MM-dd HH:mm:ss (UTC time. If this parameter is not specified, data of the last 15 days is queried by default).
  --limit
    optional    integer    query    Limits the quantity of returned desktops in pagination query. The value ranges from 0 to 100. The default value is **10**.
  --offset
    optional    integer    query    Where the pagination query starts. The value starts from **0**.
  --sort_field
    optional    string    query    Field used for sorting the query results. The value is the **start_time** field of the screen recording attribute.
  --sort_type
    optional    string    query    Whether the query results are sorted in ascending or descending order. Its value can be **desc** or **asc**. This parameter is used together with **sort_field**.
  --start_time
    optional    string    query    Start time. The format is yyyy-MM-dd HH:mm:ss (UTC time. If this parameter is not specified, data of the last 15 days is queried by default).
  --status
    optional    string    query    Screen recording status.
    - **RECORDING**: being recorded
    - **REC_COMPLETED**: recording completed
    - **UPLOADING**: recording being uploaded
    - **UPLOAD_COMPLETED**: upload completed
  --type
    optional    string    query    Screen recording type.
    - **FULL**: continuous screen recording
    - **INTERVAL**: interval-based screen recording
    - **OPERATION**: screen recording triggered by a specific user operation
    - **SESSION**: screen recording of the session lifecycle
  --username
    optional    string    query    Filters results by username.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ListScreenRecords --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListScreenRecords --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "desktop_id": "value",
    "desktop_names": "value",
    "end_time": "value",
    "limit": 1,
    "offset": 1,
    "sort_field": "value",
    "sort_type": "value",
    "start_time": "value",
    "status": "value",
    "type": "value",
    "username": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ListScreenRecords --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  screen_records.[N].id
    string    Primary key UUID.
  screen_records.[N].desktop_id
    string    Desktop ID.
  screen_records.[N].desktop_name
    string    Desktop name.
  screen_records.[N].desktop_pool_id
    string    Desktop pool ID.
  screen_records.[N].username
    string    Username.
  screen_records.[N].size
    integer    File size, in bytes.
  screen_records.[N].type
    string    Screen recording type.
    - **FULL**: continuous screen recording
    - **INTERVAL**: interval-based screen recording
    - **OPERATION**: screen recording triggered by a specific user operation
    - **SESSION**: screen recording of the session lifecycle
  screen_records.[N].status
    string    Screen recording status.
    - **RECORDING**: being recorded
    - **REC_COMPLETED**: recording completed
    - **REC_FAILED**: recording failed
    - **UPLOADING**: recording being uploaded
    - **UPLOAD_COMPLETED**: upload completed
    - **UPLOAD_FAILED**: upload failed
  screen_records.[N].policy_id
    string    Specifies the policy ID.
  screen_records.[N].obs_bucket
    string    OBS bucket name.
  screen_records.[N].file_directory
    string    File directory.
  screen_records.[N].video_filename
    string    Screen recording file name.
  screen_records.[N].video_file_sha256
    string    SHA-256 of a screen recording file.
  screen_records.[N].event_filename
    string    Event file name.
  screen_records.[N].event_file_sha256
    string    SHA-256 of an event file.
  screen_records.[N].start_time
    string    Start time (2024-10-15T10:04:41.263Z).
  screen_records.[N].end_time
    string    End time (2024-10-15T11:04:41.263Z).
  screen_records.[N].update_time
    string    Update time (2024-10-15T11:04:41.263Z).
  screen_records.[N].duration
    integer    Video duration, in seconds.
  screen_records.[N].upload_type
    string    Upload type.
  screen_records.[N].site_type
    string    Site type.
  total_count
    integer    Total number.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "screen_records": [
    {
      "desktop_id": "7f1ac068-xxxx-xxxx-xxxx-535f4b315958",
      "desktop_name": "desktop01",
      "desktop_pool_id": "3cjh2068-xxxx-xxxx-xxxx-535f4b315364",
      "duration": 3000,
      "end_time": "2024-03-12 12:52:01",
      "event_filename": "video_089b2f9a3d80d3062f24c00ca4ed5cbd_wanghaha_xxxxx.mp4",
      "id": "8ac225c2781f230a01781f29b2e7xxxx",
      "size": 546,
      "start_time": "2024-03-12 12:02:01",
      "status": "Uploaded",
      "type": "Continuous screen recording",
      "update_time": "2024-03-12 12:58:34",
      "username": "chenxxx",
      "video_filename": "video_089b2f9a3d80d3062f24c00ca4ed5cbd_wanghaha_xxxxx.mp4"
    },
    {
      "desktop_id": "7f1ac068-xxxx-xxxx-xxxx-535f4b315959",
      "desktop_name": "desktop02",
      "desktop_pool_id": "d3b82068-xxxx-xxxx-xxxx-535f4b315f3j",
      "duration": 3620,
      "end_time": "2024-09-30 12:02:26",
      "event_filename": "video_089b2f9a3d80d3062f24c00ca4ed5cbd_wanghaha_yyyyy.mp4",
      "id": "8ac225c2781edb0d01781edde3f4xxxx",
      "size": 639,
      "start_time": "2024-09-30 11:02:06",
      "status": "Uploaded",
      "type": "Interval-based screen recording",
      "update_time": "2024-09-30 13:06:12",
      "username": "wanghaha",
      "video_filename": "video_089b2f9a3d80d3062f24c00ca4ed5cbd_wanghaha_yyyyy.mp4"
    }
  ],
  "total_count": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
