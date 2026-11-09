# ListElasticResourcePoolQueues

This API is used to querying the queue to which an elastic resource pool belongs.

- Service: DLI (DLI)
- API Version: v1
- Request: `GET /v3/{{project_id}}/elastic-resource-pools/{{elastic_resource_pool_name}}/queues`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --elastic_resource_pool_name
    required    string    path    Name of the elastic resource pool.
  --limit
    optional    integer    query    The default value is 100.
  --offset
    optional    integer    query    The default value is 0.
  --queue_name
    optional    string    query    You can filter data by queueName.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DLI ListElasticResourcePoolQueues --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI ListElasticResourcePoolQueues --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "elastic_resource_pool_name": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "queue_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DLI ListElasticResourcePoolQueues --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Number of queues bound to the elastic resource pool.
  is_success
    boolean    Whether the request is successful.
  message
    string    Request messages.
  queues.[N].create_time
    integer    Created
  queues.[N].engine
    string    Engine type.
  queues.[N].enterprise_project_id
    string    Enterprise project ID.
  queues.[N].owner
    string    Owner.
  queues.[N].queue_name
    string    Queue name.
  queues.[N].queue_scaling_policies.[N].impact_start_time
    string    Start time
  queues.[N].queue_scaling_policies.[N].impact_stop_time
    string    End time
  queues.[N].queue_scaling_policies.[N].inherit_elastic_resource_pool_max_cu
    boolean    Whether inherit the max cu of elastic resource pool
  queues.[N].queue_scaling_policies.[N].max_cu
    integer    Maximum CUs.
  queues.[N].queue_scaling_policies.[N].min_cu
    integer    Minimum CUs.
  queues.[N].queue_scaling_policies.[N].priority
    integer    Priority.
  queues.[N].queue_type
    string    Queue usage.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "is_success": true,
  "message": "",
  "queues": [
    {
      "enterprise_project_id": "0",
      "queue_name": "lhm_sql",
      "queue_scaling_policies": [
        {
          "impact_start_time": "00:00",
          "impact_stop_time": "24:00",
          "inherit_elastic_resource_pool_max_cu": false,
          "max_cu": 16,
          "min_cu": 16,
          "priority": 50
        },
        {
          "impact_start_time": "00:00",
          "impact_stop_time": "12:00",
          "inherit_elastic_resource_pool_max_cu": false,
          "max_cu": 64,
          "min_cu": 32,
          "priority": 100
        },
        {
          "impact_start_time": "12:00",
          "impact_stop_time": "24:00",
          "inherit_elastic_resource_pool_max_cu": false,
          "max_cu": 32,
          "min_cu": 16,
          "priority": 50
        }
      ],
      "queue_type": "sql"
    }
  ]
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
