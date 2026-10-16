# PutWarmPool

Enable and modify the warm pool parameters

- Service: AS (AS)
- API Version: v1
- Request: `PUT /autoscaling-api/{{project_id}}/scaling-groups/{{scaling_group_id}}/warm-pool`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --scaling_group_id
    required    string    path    Scaling Group ID
  --instance_init_wait_time
    optional    integer    body    Instance initialization waiting time, unit: seconds
  --max_capacity
    optional    integer    body    The maximum capacity of the warm pool must be filled out, and the minimum and maximum capacities must either be filled out simultaneously or not at all. When filling out the minimum and maximum capacities of the warm pool, they must be equal.
  --min_capacity
    optional    integer    body    The minimum capacity of the warm pool must be filled out simultaneously with the maximum capacity, or neither should be filled out. When filling out the minimum and maximum capacities of the warm pool, they must be equal.
```

## Examples

1. Run `hcloud AS PutWarmPool --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AS PutWarmPool --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "instance_init_wait_time": 1,
    "max_capacity": 1,
    "min_capacity": 1
  },
  "path": {
    "project_id": "value",
    "scaling_group_id": "value"
  }
}
```

```bash
hcloud AS PutWarmPool --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
