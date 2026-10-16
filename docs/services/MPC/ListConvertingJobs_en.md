# ListConvertingJobs



- Service: MPC (MPC)
- API Version: v1
- Request: `GET /v1/{{project_id}}/converting/jobs`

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
  --user_job_id
    optional    string    query    -
```

## Examples

```bash
hcloud MPC ListConvertingJobs --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  jobs.[N].job_id
    string    -
  jobs.[N].user_job_id
    string    -
  jobs.[N].state
    string    -
  jobs.[N].start_time
    string    -
  jobs.[N].finish_time
    string    -
  jobs.[N].description
    string    -
  jobs.[N].error.error_code
    string    Error code
  jobs.[N].error.error_msg
    string    Error description
  jobs.[N].outputs.[N].file_output.bucket
    string    OBS bucket name
  jobs.[N].outputs.[N].file_output.location
    string    Region where an OBS bucket is located. It must be the same as the region where MPC is deployed.
  jobs.[N].outputs.[N].file_output.object
    string    File path.
    
     - If this parameter is used for an input, a specific path must be specified.
     - If this parameter is used for an output, only the directory for storing the outputs needs to be specified.
  jobs.[N].outputs.[N].file_output.file_name
    string    Name of an output file.
    
     - If this parameter is specified, the output object name is *object/file_name*.
     - If this parameter is not specified, the output object name is *object/xxx*, where *xxx* is allocated by MPC.
  jobs.[N].outputs.[N].file_size
    integer    -
  jobs.[N].outputs.[N].file_duration
    integer    -
  jobs.[N].outputs.[N].file_format
    string    -
  jobs.[N].request_params.inputs.[N].file_input.bucket
    string    OBS bucket name
  jobs.[N].request_params.inputs.[N].file_input.location
    string    Region where an OBS bucket is located. It must be the same as the region where MPC is deployed.
  jobs.[N].request_params.inputs.[N].file_input.object
    string    File path.
    
     - If this parameter is used for an input, a specific path must be specified.
     - If this parameter is used for an output, only the directory for storing the outputs needs to be specified.
  jobs.[N].request_params.inputs.[N].file_input.file_name
    string    Name of an output file.
    
     - If this parameter is specified, the output object name is *object/file_name*.
     - If this parameter is not specified, the output object name is *object/xxx*, where *xxx* is allocated by MPC.
  jobs.[N].request_params.inputs.[N].file_format
    string    -
  jobs.[N].request_params.inputs.[N].file_duration
    integer    -
  jobs.[N].request_params.inputs.[N].file_size
    integer    -
  jobs.[N].request_params.notify_url
    string    -
  jobs.[N].request_params.user_job_id
    string    -
  jobs.[N].request_params.user_datas.[N]
    array<string>    -
  total
    integer    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "jobs": [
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
  ],
  "total": 0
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
