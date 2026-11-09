# SetLockBlockingSwitch

Set the lock blocking switch and retention hours. Only SQL Server DB instances are supported.

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/lock-blocking/switch`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --engine_type
    required    string    body    Engine type
  --instance_id
    required    string    body    Instance ID
  --switch_on
    required    boolean    body    Turn on or off
  --retention_hours
    optional    integer    body    Retention period in hours
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS SetLockBlockingSwitch --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS SetLockBlockingSwitch --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "engine_type": "sqlserver",
    "instance_id": "string",
    "retention_hours": 168,
    "switch_on": false
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS SetLockBlockingSwitch --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  success
    boolean    Whether the operation was successful
  status
    integer    Status code, 1-success, 2-failure (no polling needed), 3-failure (polling required)
  error_msg
    string    Error message (only shown when status is 2)
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error_msg": "string",
  "status": 1,
  "success": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
