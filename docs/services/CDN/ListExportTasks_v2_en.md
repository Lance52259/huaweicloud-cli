# ListExportTasks

This API is used to query asynchronous statistics export tasks by page.
- The records are sorted in descending order by modification time.
- If a task's status is **success**, the response will include a download link (indicated by **download_link**).

- Service: CDN (CDN)
- API Version: v2
- Request: `GET /v1/cdn/statistics/export-tasks`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CDN ListExportTasks/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CDN ListExportTasks/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "limit": 10,
    "offset": 1,
    "task_id": "value",
    "task_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CDN ListExportTasks/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    **Definition**
    Total number of export tasks.
    **Range**
    N/A
  data.[N].task_id
    string    **Definition**
    Export task ID.
    **Range**
    N/A
  data.[N].task_name
    string    **Definition**
    Export task name.
    **Range**
    N/A
  data.[N].status
    string    **Definition**
    Task status.
    **Constraints**
    N/A
    **Range**
    - **success**: successful
    - **fail**: failed
    
    **Default Value**
    N/A
  data.[N].download_link
    string    **Definition**
    Download link.
    **Range**
    N/A
  data.[N].create_time
    integer    **Definition**
    Creation time.
    **Range**
    N/A
  data.[N].update_time
    integer    **Definition**
    Last update time.
    **Range**
    N/A
```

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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
