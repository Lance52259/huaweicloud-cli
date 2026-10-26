# ListRemuxTask

This API is used to query one or more packaging tasks.


- Service: MPC (MPC)
- API Version: v1
- Request: `GET /v1/{{project_id}}/remux`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Project_Id
    optional    string    header    Project ID. This parameter is mandatory when AK/SK-based authentication is used. It is same as the project ID in path parameters.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory when AK/SK-based authentication is used.
  --end_time
    optional    string    query    End time. If **task_id** is specified, this parameter is invalid. Its format is yyyymmddhhmmss. The value must be a UTC time irrelevant to the time zone.
  --input_bucket
    optional    string    query    Input bucket
  --input_object
    optional    string    query    Input object name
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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud MPC ListRemuxTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud MPC ListRemuxTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "end_time": "value",
    "input_bucket": "value",
    "input_object": "value",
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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud MPC ListRemuxTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
      "complete_ratio": 100,
      "create_time": 20201117021558,
      "description": "The task has completed.",
      "end_time": 20201117021559,
      "input": {
        "bucket": "obs-apitest-01",
        "location": "cn-north-5",
        "object": "flv/flv.flv"
      },
      "output": {
        "bucket": "obs-apitest-01",
        "file_name": "bf00ba898a3dfb3560a292fd87f790db.mp4",
        "location": "cn-north-5",
        "object": "out_gamma/remux/ucAMb.mp4"
      },
      "output_metadata": {
        "audio": [
          {
            "bitrate": 0,
            "bitrate_bps": 0,
            "channels": 2,
            "sample": 48000
          }
        ],
        "bitrate": 977,
        "duration": 25,
        "duration_ms": 25.48,
        "format": "mp4",
        "size": 3189068,
        "video": [
          {
            "bitrate": 977,
            "bitrate_bps": 1001277,
            "codec": "H.264",
            "frame_rate": 25,
            "height": 1080,
            "width": 1920
          }
        ]
      },
      "output_param": {
        "format": "MP4",
        "remove_meta": false,
        "segment_duration": 5
      },
      "start_time": 20201117021558,
      "status": "SUCCEED",
      "task_id": 10743,
      "user_data": 1795687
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
