# ShowHistoryTaskDetails

This API is used to query a cache refreshing or preheating task.

- Service: CDN (CDN)
- API Version: v2
- Request: `GET /v1.0/cdn/historytasks/{{history_tasks_id}}/detail`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --history_tasks_id
    required    string    path    Task ID.
  --create_time
    optional    integer    query    Time when a preheating task was created. If this parameter is not passed, tasks within the last seven days are queried by default. Data within the last 15 days can be queried.
  --enterprise_project_id
    optional    string    query    ID of the enterprise project to which the resource belongs. This parameter is valid only when the enterprise project function is enabled. The value **all** indicates all projects. This parameter is mandatory when you use an IAM user to call this API.
    
    Obtain the enterprise project ID by calling the ListEnterpriseProject API of Enterprise Project Management Service (EPS).
  --page_number
    optional    integer    query    Number of the page to be queried. The value ranges from 1 to 65,535. Default value: **1**.
  --page_size
    optional    integer    query    Maximum number of URLs for refreshing and preheating on each page. The value ranges from 1 to 10,000. Both **page_size** and **page_number** must be set. Default value: **30**.
  --status
    optional    string    query    URL status. Possible values: **processing**, **succeed**, **failed**, **waiting**, **refreshing**, and **preheating**.
  --url
    optional    string    query    URL.
```

## Examples

1. Run `hcloud CDN ShowHistoryTaskDetails/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CDN ShowHistoryTaskDetails/v2 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "history_tasks_id": "value"
  },
  "query": {
    "create_time": 1,
    "enterprise_project_id": "value",
    "page_number": 1,
    "page_size": 1,
    "status": "value",
    "url": "value"
  }
}
```

```bash
hcloud CDN ShowHistoryTaskDetails/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_time": 1532867923942,
  "failed": 0,
  "file_type": "file",
  "id": "ff80808xxxxxxxxx64797",
  "processing": 2,
  "status": "task_inprocess",
  "succeed": 0,
  "task_type": "preheating",
  "total": 2,
  "urls": [
    {
      "create_time": 1532867923942,
      "id": "ff80808264exxxxxxxxx60c4fe74798",
      "status": "processing",
      "task_id": "ff80808xxxxxxxxx64797",
      "task_type": "PREHEATING",
      "url": "http://www.example1.example2.com/index.html"
    },
    {
      "create_time": 1532867923942,
      "id": "ff80808*******************4799",
      "status": "processing",
      "task_id": "ff80808xxxxxxxxx64797",
      "task_type": "PREHEATING",
      "url": "http://www.example1.example2.com/web"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
