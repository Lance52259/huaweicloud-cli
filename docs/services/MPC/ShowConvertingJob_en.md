# ShowConvertingJob



- Service: MPC (MPC)
- API Version: v1
- Request: `GET /v1/{{project_id}}/converting/jobs/{{job_id}}`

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
  --job_id
    required    string    path    -
```

## Examples

```bash
hcloud MPC ShowConvertingJob --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    -
  user_job_id
    string    -
  state
    string    -
  start_time
    string    -
  finish_time
    string    -
  description
    string    -
  error.error_code
    string    Error code
  error.error_msg
    string    Error description
  outputs.[N].file_output.bucket
    string    OBS bucket name
  outputs.[N].file_output.location
    string    Region where an OBS bucket is located. It must be the same as the region where MPC is deployed.
  outputs.[N].file_output.object
    string    File path.
    
     - If this parameter is used for an input, a specific path must be specified.
     - If this parameter is used for an output, only the directory for storing the outputs needs to be specified.
  outputs.[N].file_output.file_name
    string    Name of an output file.
    
     - If this parameter is specified, the output object name is *object/file_name*.
     - If this parameter is not specified, the output object name is *object/xxx*, where *xxx* is allocated by MPC.
  outputs.[N].file_size
    integer    -
  outputs.[N].file_duration
    integer    -
  outputs.[N].file_format
    string    -
  request_params.inputs.[N].file_input.bucket
    string    OBS bucket name
  request_params.inputs.[N].file_input.location
    string    Region where an OBS bucket is located. It must be the same as the region where MPC is deployed.
  request_params.inputs.[N].file_input.object
    string    File path.
    
     - If this parameter is used for an input, a specific path must be specified.
     - If this parameter is used for an output, only the directory for storing the outputs needs to be specified.
  request_params.inputs.[N].file_input.file_name
    string    Name of an output file.
    
     - If this parameter is specified, the output object name is *object/file_name*.
     - If this parameter is not specified, the output object name is *object/xxx*, where *xxx* is allocated by MPC.
  request_params.inputs.[N].file_format
    string    -
  request_params.inputs.[N].file_duration
    integer    -
  request_params.inputs.[N].file_size
    integer    -
  request_params.notify_url
    string    -
  request_params.user_job_id
    string    -
  request_params.user_datas.[N]
    array<string>    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "description": "string",
  "error": {
    "error_code": "string",
    "error_msg": "string"
  },
  "finish_time": "string",
  "job_id": "string",
  "outputs": [
    {
      "file_duration": 3600,
      "file_format": "HLS",
      "file_output": {
        "bucket": "string",
        "file_name": "string",
        "location": "string",
        "object": "string"
      },
      "file_size": 10485760
    }
  ],
  "request_params": {
    "inputs": [
      {
        "file_duration": 3600,
        "file_format": "MP4",
        "file_input": {
          "bucket": "string",
          "file_name": "string",
          "location": "string",
          "object": "string"
        },
        "file_size": 10485760
      }
    ],
    "notify_url": "string",
    "user_datas": [
      "string"
    ],
    "user_job_id": "string"
  },
  "start_time": "string",
  "state": "SUCCEEDED",
  "user_job_id": "600f77a9672e6946061b4521"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
