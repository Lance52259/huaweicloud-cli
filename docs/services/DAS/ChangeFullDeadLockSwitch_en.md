# ChangeFullDeadLockSwitch

Enable or disable comprehensive deadlock monitoring

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/set-fulldeadlock-switch`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language preference
  --instance_id
    required    string    path    Instance ID
  --engine_type
    required    string    body    Engine type
  --switch_on
    required    boolean    body    Switch status
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS ChangeFullDeadLockSwitch --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ChangeFullDeadLockSwitch --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "engine_type": "mysql",
    "switch_on": false
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS ChangeFullDeadLockSwitch --cli-profile=profileName --cli-jsonInput=request.json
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
  "status": 1,
  "success": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
