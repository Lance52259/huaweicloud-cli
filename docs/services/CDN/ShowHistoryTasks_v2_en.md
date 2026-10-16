# ShowHistoryTasks

This API is used to query cache refreshing and preheating tasks.

- Service: CDN (CDN)
- API Version: v2
- Request: `GET /v1.0/cdn/historytasks`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --end_date
    optional    integer    query    Query end time. The value is the number of milliseconds since the UNIX epoch (Jan 1, 1970).
  --enterprise_project_id
    optional    string    query    ID of the enterprise project to which the resource belongs. This parameter is valid only when the enterprise project function is enabled. The value **all** indicates all projects. This parameter is mandatory when you use an IAM user to call this API.
    
    Obtain the enterprise project ID by calling the ListEnterpriseProject API of Enterprise Project Management Service (EPS).
  --file_type
    optional    string    query    Content type. The default value is **file**. Possible values: **file** and **directory**.
  --order_field
    optional    string    query    Field used for sorting. Supported fields include **task_type** (task type), **total** (total number of URLs), **processing** (number of URLs that are being processed), **succeed** (number of successful URLs), **failed** (number of failed URLs), and **create_time** (task creation time). Both **order_field** and **order_type** must be set. Otherwise, the default values **create_time** and **desc** are used.
  --order_type
    optional    string    query    **desc**: descending order; **asc**: ascending order. Default value: **decs**.
  --page_number
    optional    integer    query    Number of the page to be queried. The value ranges from 1 to 65,535. Default value: **1**.
  --page_size
    optional    integer    query    Maximum number of records on each page. The value ranges from 1 to 10,000. Both **page_size** and **page_number** must be set. Default value: **30**.
  --start_date
    optional    integer    query    Query start time. The value is the number of milliseconds since the UNIX epoch (Jan 1, 1970).
  --status
    optional    string    query    Task status **task_inprocess**: The task is being processed. **task_done**: The task is completed.
  --task_type
    optional    string    query    Specifies the task type. Possible values: **refresh** and **preheating**.
```

## Examples

1. Run `hcloud CDN ShowHistoryTasks/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CDN ShowHistoryTasks/v2 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "end_date": 1,
    "enterprise_project_id": "value",
    "file_type": "value",
    "order_field": "value",
    "order_type": "value",
    "page_number": 1,
    "page_size": 1,
    "start_date": 1,
    "status": "value",
    "task_type": "value"
  }
}
```

```bash
hcloud CDN ShowHistoryTasks/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "tasks": [
    {
      "create_time": 1534240233215,
      "failed": 0,
      "file_type": "file",
      "id": "ff8080xxxxxxxxxxxxd816ff0128",
      "processing": 2,
      "status": "task_inprocess",
      "succeed": 0,
      "task_type": "refresh",
      "total": 2
    },
    {
      "create_time": 1534240219944,
      "failed": 0,
      "file_type": "file",
      "id": "ff8080xxxxxxxxxxx4fe64797",
      "processing": 1,
      "status": "task_inprocess",
      "succeed": 0,
      "task_type": "refresh",
      "total": 1
    }
  ],
  "total": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
