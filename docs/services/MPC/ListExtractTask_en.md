# ListExtractTask

This API is used to query the status and results of one or more video parsing tasks.


- Service: MPC (MPC)
- API Version: v1
- Request: `GET /v1/{{project_id}}/extract-metadata`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Project_Id
    optional    string    header    Project ID. This parameter is mandatory when AK/SK-based authentication is used. It is same as the project ID in path parameters.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory when AK/SK-based authentication is used.
  --x-language
    optional    string    header    Client language.
  --end_time
    optional    string    query    End time. If **task_id** is specified, this parameter is invalid. Its format is yyyymmddhhmmss. The value must be a UTC time irrelevant to the time zone.
  --page
    optional    integer    query    Page number. If **task_id** is specified, this parameter is invalid.
    
     Default value: **0**.
  --size
    optional    integer    query    Number of records on each page. If **task_id** is specified, this parameter is invalid.
    
     The value ranges from 1 to 100.
    
     Default value: **10**
  --start_time
    optional    string    query    Start time. If **task_id** is specified, this parameter is invalid. Its format is yyyymmddhhmmss. The value must be a UTC time irrelevant to the time zone.
  --status
    optional    string    query    Task status.
    
     Possible values are:
     - **INIT**: initialization
     - **WAITING**: pending
     - **PROCESSING**: running
     - **SUCCEED**: completed
     - **FAILED**: failed
     - **CANCELED**: canceled
  --task_id
    optional    array<string>    query    Task ID. A maximum of 10 task IDs can be queried at a time.
```

## Examples

1. Run `hcloud MPC ListExtractTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud MPC ListExtractTask --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "end_time": "value",
    "page": 1,
    "size": 1,
    "start_time": "value",
    "status": "value",
    "task_id": [
      "value1"
    ]
  }
}
```

```bash
hcloud MPC ListExtractTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of tasks
  tasks.[N]
    array<string>    Task list
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "tasks": [
    {
      "create_time": 20201119103821,
      "description": "The task has completed.",
      "end_time": 20201119103827,
      "input": {
        "bucket": "obs-apitest-01",
        "location": "cn-north-5",
        "object": "mp4/4k.mp4"
      },
      "metadata": {
        "audio": [
          {
            "bitrate": 124,
            "bitrate_bps": 127992,
            "channels": 2,
            "codec": "AAC",
            "sample": 48000
          }
        ],
        "bitrate": 5605,
        "duration": 60,
        "duration_ms": 60.186,
        "format": "MP4",
        "size": 43231240,
        "video": [
          {
            "bitrate": 5481,
            "bitrate_bps": 5613152,
            "codec": "H.265",
            "frame_rate": 23,
            "height": 2152,
            "width": 3824
          }
        ]
      },
      "output": {
        "bucket": "obs-apitest-01",
        "file_name": "video_001.txt",
        "location": "cn-north-5",
        "object": "out_gamma/extract/"
      },
      "start_time": 20201119103822,
      "status": "SUCCEED",
      "task_id": 7967
    }
  ],
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "MPC.10202",
  "error_msg": "Invalid request parameter."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
