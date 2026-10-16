# SetSecondLevelMonitor

This API is used to configure a Monitoring by Seconds policy for a DB instance. 
The policy takes effect about 5 minutes after you configure it.
Monitoring by Seconds is billed on a pay-per-use basis. The fee is charged once an hour.
Configuring a Monitoring by Seconds policy for the primary instance does not affect that of read replicas. 
Monitoring by Seconds will be automatically disabled for instances with fewer than 4 vCPUs.

- Service: RDS (RDS)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/second-level-monitor`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --instance_id
    required    string    path    Instance ID
  --switch_option
    required    boolean    body    Whether to enable Monitoring by Seconds.
     - true: Enable Monitoring by Seconds. 
     - false: Disable Monitoring by Seconds.
  --interval
    optional    integer    body    Monitoring interval, which can be 1s or 5s.
```

## Examples

1. Run `hcloud RDS SetSecondLevelMonitor --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS SetSecondLevelMonitor --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "interval": 1,
    "switch_option": true
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud RDS SetSecondLevelMonitor --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```
### Error response example (HTTP default)

```json
{
  "error_code": "DBS.200022",
  "error_msg": "The DB instance name already exists."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
