# ListEncryptTask

This API is used to query one or encryption tasks. The API has been discarded.


- Service: MPC (MPC)
- API Version: v1
- Request: `GET /v1/{{project_id}}/encryptions`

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
     - **WAITING**: pending
     - **PROCESSING**: running
     - **SUCCEEDED**: completed
     - **FAILED**: failed
     - **CANCELED**: canceled
  --task_id
    optional    array<string>    query    Task ID. A maximum of 10 task IDs are supported.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud MPC ListEncryptTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud MPC ListEncryptTask --skeleton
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
hcloud MPC ListEncryptTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  task_array.[N].task_id
    string    Task ID
  task_array.[N].status
    string    Task status.
    
     Possible values are:
     - **NO_TASK**: No tasks exist.
     - **WAITING**: pending
     - **PROCESSING**: running
     - **SUCCEEDED**: completed
     - **FAILED**: failed
     - **CANCELED**: canceled
  task_array.[N].create_time
    string    Task start time
  task_array.[N].end_time
    string    Task end time
  task_array.[N].input.bucket
    string    OBS bucket name
  task_array.[N].input.location
    string    Region where an OBS bucket is located. It must be the same as the region where MPC is deployed.
  task_array.[N].input.object
    string    File path.
    
     - If this parameter is used for an input, a specific path must be specified.
     - If this parameter is used for an output, only the directory for storing the outputs needs to be specified.
  task_array.[N].input.file_name
    string    Name of an output file.
    
     - If this parameter is specified, the output object name is *object/file_name*.
     - If this parameter is not specified, the output object name is *object/xxx*, where *xxx* is allocated by MPC.
  task_array.[N].output.bucket
    string    OBS bucket name
  task_array.[N].output.location
    string    Region where an OBS bucket is located. It must be the same as the region where MPC is deployed.
  task_array.[N].output.object
    string    File path.
    
     - If this parameter is used for an input, a specific path must be specified.
     - If this parameter is used for an output, only the directory for storing the outputs needs to be specified.
  task_array.[N].output.file_name
    string    Name of an output file.
    
     - If this parameter is specified, the output object name is *object/file_name*.
     - If this parameter is not specified, the output object name is *object/xxx*, where *xxx* is allocated by MPC.
  task_array.[N].output_file_name.[N]
    array<string>    Name of the output file. The value is of the array type and may contain multiple names.
  task_array.[N].user_data
    string    User data
  task_array.[N].description
    string    Task description. If an error occurs in a transcoding task, this field indicates the error cause.
  is_truncated
    integer    Whether the query results are truncated
  total
    integer    Total number of queried encryption tasks
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_truncated": 0,
  "task_array": [
    {
      "create_time": 20201119103952,
      "end_time": 20201119104051,
      "input": {
        "bucket": "obs-apitest-01",
        "location": "cn-north-5",
        "object": "encrypt/m3u8/index.m3u8"
      },
      "output": {
        "bucket": "obs-apitest-01",
        "location": "cn-north-5",
        "object": "out_gamma/encrypt/001"
      },
      "output_file_name": [
        "index.m3u8"
      ],
      "status": "SUCCEEDED",
      "task_id": 31207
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
