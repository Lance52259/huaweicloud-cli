# CreateAutopilotMaintenanceWindow

This API is used to create a cluster maintenance window.

- Service: CCE (CCE)
- API Version: v3
- Request: `POST /autopilot/v3/projects/{{project_id}}/clusters/{{cluster_id}}/maintenancewindows`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud CCE CreateAutopilotMaintenanceWindow/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CCE CreateAutopilotMaintenanceWindow/v3 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "duration_hours": 1,
    "start_time": "value",
    "upgrade_scope": "value",
    "weekly_period": "value"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CCE CreateAutopilotMaintenanceWindow/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
