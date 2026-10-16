# ListExportTasks

This API is used to query asynchronous statistics export tasks by page.
- The records are sorted in descending order by modification time.
- If a task's status is **success**, the response will include a download link (indicated by **download_link**).

- Service: CDN (CDN)
- API Version: v2
- Request: `GET /v1/cdn/statistics/export-tasks`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --limit
    optional    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    N/A
    **Range**
    0-100
    **Default Value**
    10
  --offset
    optional    integer    query    **Definition**
    Offset.
    > It indicates the point from which the query starts.
    
    **Constraints**
    N/A
    **Range**
    The offset must be greater than or equal to 0.
    **Default Value**
    0
  --task_id
    optional    string    query    **Definition**
    Task ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --task_name
    optional    string    query    **Definition**
    Task name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. Run `hcloud CDN ListExportTasks/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CDN ListExportTasks/v2 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "limit": 1,
    "offset": 1,
    "task_id": "value",
    "task_name": "value"
  }
}
```

```bash
hcloud CDN ListExportTasks/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": [
    {
      "create_time": 1675134803874,
      "download_link": "https://www.example.com/error.html",
      "status": "success",
      "task_id": "2459be350111d2da0f8dc010e0ac4c33",
      "task_name": "user-staticties",
      "update_time": 1675134803874
    }
  ],
  "total": 1
}
```
### Error response example (HTTP default)

```json
{
  "error": {
    "error_code": "CDN.0001",
    "error_msg": "Parameter error."
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
