# ListElasticResourcePoolScaleRecords

This API is used to query historical scaling records of an elastic resource pool.

- Service: DLI (DLI)
- API Version: v1
- Request: `GET /v3/{{project_id}}/elastic-resource-pools/{{elastic_resource_pool_name}}/scale-records`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --elastic_resource_pool_name
    required    string    path    Name of the elastic resource pool.
  --end_time
    optional    integer    query    End time of a historical scaling record. The time cannot be earlier than the start time or later than the current time. The value is a UNIX timestamp, in milliseconds.
    1. If **end_time** is left empty, data generated since **start_time** is queried.
    2. Query data generated in the past 15 days (both **start_time** and **end_time** are empty).
  --limit
    optional    integer    query    Number of records on the current page.
  --offset
    optional    integer    query    Offset.
  --start_time
    optional    integer    query    Start time of a historical scaling record. The time must be 30 days later than the current time and earlier than **end_time**. The value is a UNIX timestamp, in milliseconds.1. If **start_time** is left empty, data generated seven days before **end_time** to **end_time** is queried. The value of **end_time** cannot be 30 days later than the current time.2. Query data generated in the past 15 days (both **start_time** and **end_time** are empty).
  --status
    optional    string    query    Scaling status of the elastic resource pool.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DLI ListElasticResourcePoolScaleRecords --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI ListElasticResourcePoolScaleRecords --skeleton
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
    "end_time": 1,
    "limit": 1,
    "offset": 1,
    "start_time": 1,
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DLI ListElasticResourcePoolScaleRecords --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Number of elements in the array.
  items.[N].current_cu
    integer    Scaled number of CUs
  items.[N].fail_reason
    string    Failure cause
  items.[N].max_cu
    integer    Maximum CUs
  items.[N].min_cu
    integer    Minimum CUs
  items.[N].origin_cu
    integer    Original number of CUs
  items.[N].record_time
    integer    Operation completion time
  items.[N].status
    string    Scaling status, which can be success or failure
  items.[N].target_cu
    integer    Target number of CUs
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "items": [
    {
      "current_cu": 16,
      "fail_reason": "Internal error, please contact technical support.",
      "max_cu": 64,
      "min_cu": 16,
      "origin_cu": 16,
      "record_time": 1650784624000,
      "status": "fail",
      "target_cu": 16
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLI.0001",
  "error_msg": "endTime cannot be greater than 30 days from beginTime"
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
  "error_msg": "Exception thrown in awaitResult: "
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
