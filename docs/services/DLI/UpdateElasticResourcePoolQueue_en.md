# UpdateElasticResourcePoolQueue

This API is used to set scaling policy of a specified queue in an elastic resource pool.

- Service: DLI (DLI)
- API Version: v1
- Request: `PUT /v3/{{project_id}}/elastic-resource-pools/{{elastic_resource_pool_name}}/queues/{{queue_name}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DLI UpdateElasticResourcePoolQueue --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI UpdateElasticResourcePoolQueue --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "queue_scaling_policies": [
      {
        "impact_start_time": "00:00",
        "impact_stop_time": "24:00",
        "inherit_elastic_resource_pool_max_cu": false,
        "max_cu": 16,
        "min_cu": 16,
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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DLI UpdateElasticResourcePoolQueue --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
