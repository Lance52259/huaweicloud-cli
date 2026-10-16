# SetSlowLogSwitchNew

set slow log switch

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/slow-log/set-slow-log-switch`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
  --engine_type
    required    string    body    database engine type
  --retention_hours
    required    integer    body    retention duration
  --switch_on
    required    boolean    body    whether enabled
```

## Examples

1. Run `hcloud DAS SetSlowLogSwitchNew --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS SetSlowLogSwitchNew --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "engine_type": "value",
    "retention_hours": 1,
    "switch_on": true
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DAS SetSlowLogSwitchNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  success
    boolean    whether successful
  switch_on
    boolean    switch status
  retention_hours
    integer    retention duration
  retry
    boolean    whether retry is required
  error_msg
    string    error information
  can_open
    boolean    whether can be enabled
  cant_open_msg
    string    reason for unable to enable
  max_time_range
    integer    maximum viewable time range
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "can_open": true,
  "cant_open_msg": "string",
  "error_msg": "string",
  "max_time_range": 0,
  "retention_hours": 0,
  "retry": true,
  "success": true,
  "switch_on": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
