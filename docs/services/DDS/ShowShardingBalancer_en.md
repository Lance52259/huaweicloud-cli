# ShowShardingBalancer

This API is used to query the data balancing settings of a DDS cluster, including whether balancing is enabled and the time window of balancing activities. The balancing activity time window information is returned only in DDS 4.0 and later versions.

- Service: DDS (DDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/balancer`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Specifies the instance ID, which can be obtained by calling the API for querying instances and details. If you do not have an instance, you can call the API used for creating an instance.
```

## Examples

```bash
hcloud DDS ShowShardingBalancer --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  is_open
    boolean    Indicates that whether cluster balancing is enabled.
  active_window.start_time
    string    Indicates the start time of the activity time window.
  active_window.stop_time
    string    Indicates the end time of the activity time window.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "active_window": {
    "start_time": "01:00",
    "stop_time": "03:00"
  },
  "is_open": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
