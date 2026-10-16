# ShowWarmPool

Query Warm Pool Information

- Service: AS (AS)
- API Version: v1
- Request: `GET /autoscaling-api/{{project_id}}/scaling-groups/{{scaling_group_id}}/warm-pool`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --scaling_group_id
    required    string    path    Scaling Group ID
```

## Examples

```bash
hcloud AS ShowWarmPool --cli-profile=profileName --project_id=value --scaling_group_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  warm_pool.min_capacity
    integer    Minimum capacity of the warm pool
  warm_pool.max_capacity
    integer    Maximum capacity of the warm pool
  warm_pool.instance_init_wait_time
    integer    Waiting time for instance initialization
  warm_pool.status
    string    Warm Pool State
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "warm_pool": {
    "instance_init_wait_time": 30,
    "max_capacity": 1,
    "min_capacity": 1,
    "status": "ACTIVE"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
