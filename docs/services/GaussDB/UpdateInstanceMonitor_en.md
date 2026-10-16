# UpdateInstanceMonitor

Set second-level monitoring for instances, including 1-second monitoring and 5-second monitoring.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/monitor-policy`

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
  --monitor_switch
    required    boolean    body    Whether to enable Monitoring by Seconds.
    
    - **true**: yes
    - **false**: no
  --period
    optional    integer    body    Collection period. This parameter is valid only when monitor_switch is set to true. The default value is 5s. This parameter is not transferred when monitor_switch is set to false. Possible values:
    - 1: The collection period is 1s.
    - 5: The collection period is 5s.
```

## Examples

1. Run `hcloud GaussDB UpdateInstanceMonitor --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB UpdateInstanceMonitor --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "monitor_switch": true,
    "period": 1
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB UpdateInstanceMonitor --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    ID of the task for modifying Monitoring by Seconds.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "6b7dd5d4-4590-4f14-b164-a8737ce071d5"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
