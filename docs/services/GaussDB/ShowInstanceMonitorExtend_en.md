# ShowInstanceMonitorExtend

This API is used to query second-level monitoring information about an instance.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/monitor-policy`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --instance_id
    required    string    path    Instance ID.
```

## Examples

```bash
hcloud GaussDB ShowInstanceMonitorExtend --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  monitor_switch
    boolean    Whether Monitoring by Seconds is enabled.
    
    - **true**: yes
    - **false**: no
  period
    integer    Collection period. This parameter is returned only when monitor_switch is set to true.
    - 1: The collection period is 1s.
    - 5: The collection period is 5s.
  allow
    boolean    **Definition**
    
    Whether Monitoring by Seconds can be enabled.
    
    **Range**
    - **true**: Yes.
    - **false**: No. Monitoring by Seconds cannot be enabled for instances with less than 8 vCPUs.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "allow": true,
  "monitor_switch": true,
  "period": "1"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
