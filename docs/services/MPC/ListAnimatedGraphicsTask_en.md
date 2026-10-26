# ListAnimatedGraphicsTask

This API is used to query one or more animated GIF tasks.


- Service: MPC (MPC)
- API Version: v1
- Request: `GET /v1/{{project_id}}/animated-graphics`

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud MPC ListAnimatedGraphicsTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud MPC ListAnimatedGraphicsTask --skeleton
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
hcloud MPC ListAnimatedGraphicsTask --cli-profile=profileName --cli-jsonInput=request.json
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
      "create_time": 20201119103652,
      "description": "The task has completed.",
      "end_time": 20201119103708,
      "input": {
        "bucket": "obs-apitest-01",
        "location": "cn-north-5",
        "object": "mp4/4k.mp4"
      },
      "output": {
        "bucket": "obs-apitest-01",
        "file_name": "file_001.gif",
        "location": "cn-north-5",
        "object": "out_gamma/gif_file/"
      },
      "output_param": {
        "end": 10000,
        "format": "gif",
        "frame_rate": 15,
        "height": 50,
        "start": 0,
        "width": 100
      },
      "start_time": 20201119103653,
      "status": "SUCCEED",
      "task_id": 30647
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
