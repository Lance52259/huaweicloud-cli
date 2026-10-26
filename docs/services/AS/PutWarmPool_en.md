# PutWarmPool

Enable and modify the warm pool parameters

- Service: AS (AS)
- API Version: v1
- Request: `PUT /autoscaling-api/{{project_id}}/scaling-groups/{{scaling_group_id}}/warm-pool`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AS PutWarmPool --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AS PutWarmPool --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AS PutWarmPool --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
