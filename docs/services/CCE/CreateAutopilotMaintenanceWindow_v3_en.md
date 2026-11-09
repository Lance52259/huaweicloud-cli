# CreateAutopilotMaintenanceWindow

This API is used to create a cluster maintenance window.

- Service: CCE (CCE)
- API Version: v3
- Request: `POST /autopilot/v3/projects/{{project_id}}/clusters/{{cluster_id}}/maintenancewindows`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID. For details about how to obtain the value, see [How to Obtain Parameters in the API URI](cce_02_0271.xml).
  --duration_hours
    required    integer    body    Upgrade duration
  --start_time
    required    string    body    When the upgrade starts (UTC time)
  --weekly_period
    required    string    body    Upgrade period. You can select a value from Monday, Tuesday, Wednesday, Thursday, Friday, Saturday, and Sunday and use commas (,) to separate multiple values.
    Example: **Friday,Saturday**
  --upgrade_scope
    optional    string    body    Upgrade version range. Only minor versions can be automatically upgraded.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CCE CreateAutopilotMaintenanceWindow/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CCE CreateAutopilotMaintenanceWindow/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "duration_hours": 0,
    "start_time": "string",
    "upgrade_scope": "string",
    "weekly_period": "string"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CCE CreateAutopilotMaintenanceWindow/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  weekly_period
    string    Upgrade period. You can select a value from Monday, Tuesday, Wednesday, Thursday, Friday, Saturday, and Sunday and use commas (,) to separate multiple values.
    Example: **Friday,Saturday**
  start_time
    string    When the upgrade starts (UTC time)
  duration_hours
    integer    Upgrade duration
  upgrade_scope
    string    Upgrade version range. Only minor versions can be automatically upgraded.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "duration_hours": 3,
  "start_time": "16:00:00",
  "upgrade_scope": "OnlyPatchVersion",
  "weekly_period": "Friday"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
