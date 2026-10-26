# CreateConvertingJob



- Service: MPC (MPC)
- API Version: v1
- Request: `POST /v1/{{project_id}}/converting/jobs`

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
  --inputs.[N].file_input.bucket
    required    string    body    OBS bucket name
  --inputs.[N].file_input.location
    required    string    body    Region where an OBS bucket is located. It must be the same as the region where MPC is deployed.
  --inputs.[N].file_input.object
    required    string    body    File path.
    
     - If this parameter is used for an input, a specific path must be specified.
     - If this parameter is used for an output, only the directory for storing the outputs needs to be specified.
  --inputs.[N].file_duration
    optional    integer    body    -
  --inputs.[N].file_format
    optional    string    body    -
  --inputs.[N].file_input.file_name
    optional    string    body    Name of an output file.
    
     - If this parameter is specified, the output object name is *object/file_name*.
     - If this parameter is not specified, the output object name is *object/xxx*, where *xxx* is allocated by MPC.
  --inputs.[N].file_size
    optional    integer    body    -
  --notify_url
    optional    string    body    -
  --user_datas.[N]
    optional    array<string>    body    -
  --user_job_id
    optional    string    body    -
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud MPC CreateConvertingJob --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud MPC CreateConvertingJob --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "inputs": [
      {
        "file_duration": 1,
        "file_format": "value",
        "file_input": {
          "bucket": "value",
          "file_name": "value",
          "location": "value",
          "object": "value"
        },
        "file_size": 1
      }
    ],
    "notify_url": "value",
    "user_datas": [
      {}
    ],
    "user_job_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud MPC CreateConvertingJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  job_id
    string    -
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "job_id": "string"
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
