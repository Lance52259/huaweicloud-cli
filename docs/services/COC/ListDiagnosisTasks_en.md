# ListDiagnosisTasks

Query the diagnostic task records as a list.

- Service: COC (COC)
- API Version: v1
- Request: `GET /v1/diagnosis/tasks`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud COC ListDiagnosisTasks --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC ListDiagnosisTasks --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud COC ListDiagnosisTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
