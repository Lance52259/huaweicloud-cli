# UpdateParams

This API is to modify database parameters.

- Service: DRS (DRS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/jobs/{{job_id}}/params`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --job_id
    required    string    path    Task ID.
  --group
    required    string    body    Category.
  --params.[N].key
    required    string    body    Database parameter name.
  --params.[N].target_value
    required    string    body    Parameter value of the destination database.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DRS UpdateParams/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS UpdateParams/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "group": "common",
    "params": [
      {
        "key": "string",
        "target_value": "string"
      }
    ]
  },
  "path": {
    "job_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DRS UpdateParams/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  success
    boolean    Whether the parameters are modified.
  should_restart
    string    Whether to restart.
  error_code
    string    Error code.
  error_msg
    string    Error message.
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "should_restart": "false",
  "success": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
