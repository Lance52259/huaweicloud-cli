# UpdateElasticResourcePoolQueue

This API is used to set scaling policy of a specified queue in an elastic resource pool.

- Service: DLI (DLI)
- API Version: v1
- Request: `PUT /v3/{{project_id}}/elastic-resource-pools/{{elastic_resource_pool_name}}/queues/{{queue_name}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --elastic_resource_pool_name
    required    string    path    Name of the elastic resource pool.
  --queue_name
    required    string    path    Queue name.
  --queue_scaling_policies.[N].impact_start_time
    required    string    body    Start time
  --queue_scaling_policies.[N].impact_stop_time
    required    string    body    End time
  --queue_scaling_policies.[N].max_cu
    required    integer    body    Maximum CUs.
  --queue_scaling_policies.[N].min_cu
    required    integer    body    Minimum CUs.
  --queue_scaling_policies.[N].priority
    required    integer    body    Priority.
  --queue_scaling_policies.[N].inherit_elastic_resource_pool_max_cu
    optional    boolean    body    Whether inherit the max cu of elastic resource pool
```

## Examples

1. Run `hcloud DLI UpdateElasticResourcePoolQueue --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI UpdateElasticResourcePoolQueue --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "queue_scaling_policies": [
      {
        "impact_start_time": "value",
        "impact_stop_time": "value",
        "inherit_elastic_resource_pool_max_cu": true,
        "max_cu": 1,
        "min_cu": 1,
        "priority": 1
      }
    ]
  },
  "path": {
    "elastic_resource_pool_name": "value",
    "project_id": "value",
    "queue_name": "value"
  }
}
```

```bash
hcloud DLI UpdateElasticResourcePoolQueue --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  is_success
    boolean    Whether the request is executed. Value true indicates that the request is successfully executed.
  message
    string    System prompt. If execution succeeds, the message may be left blank.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_success": true,
  "message": "string"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLI.0001",
  "error_msg": "Bad Request"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "DLI.0003",
  "error_msg": "Forbidden"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "DLI.0002",
  "error_msg": "Not Found"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "DLI.0999",
  "error_msg": "Internal Server Error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
