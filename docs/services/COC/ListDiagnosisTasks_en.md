# ListDiagnosisTasks

Query the diagnostic task records as a list.

- Service: COC (COC)
- API Version: v1
- Request: `GET /v1/diagnosis/tasks`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --creator
    optional    string    query    The creator of the diagnostic work order
  --end_time
    optional    integer    query    The execution end time of the diagnostic work order
  --limit
    optional    integer    query    The page size of pagination query
  --offset
    optional    integer    query    Page index of paginated query
  --page_index
    optional    integer    query    Page index of paginated query
  --page_size
    optional    integer    query    The page size of pagination query
  --region
    optional    string    query    The region where the diagnosed instance is located
  --start_time
    optional    integer    query    The start execution time of the diagnostic work order
  --status
    optional    string    query    The execution status of the diagnostic task
  --task_id
    optional    string    query    Diagnostic task work order ID
  --type
    optional    string    query    Instance categories that allow the execution of diagnostic tasks
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud COC ListDiagnosisTasks --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC ListDiagnosisTasks --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "creator": "value",
    "end_time": 1,
    "limit": 1,
    "offset": 1,
    "page_index": 1,
    "page_size": 1,
    "region": "value",
    "start_time": 1,
    "status": "value",
    "task_id": "value",
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud COC ListDiagnosisTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  error_code
    string    error_code
  error_msg
    string    error_msg
  data.total
    integer    total count of data
  data.data.[N]
    array<string>    Diagnosis record object
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "data": [
      {
        "code": "string",
        "domain_id": "string",
        "end_time": "string",
        "id": "string",
        "instance_id": "string",
        "instance_name": "string",
        "instance_num": 0,
        "os_type": "string",
        "progress": 0,
        "project_id": "string",
        "region": "string",
        "start_time": "string",
        "status": "string",
        "type": "string",
        "user_id": "string",
        "user_name": "string",
        "work_order_id": "string"
      }
    ],
    "total": 0
  },
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
