# ShowHistoryTaskDetails

This API is used to query a cache refreshing or preheating task.

- Service: CDN (CDN)
- API Version: v1
- Request: `GET /v1.0/cdn/historytasks/{{history_tasks_id}}/detail`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --history_tasks_id
    required    string    path    Specifies the task ID.
  --create_time
    optional    integer    query    Specifies the time when a preheating task was created. If this parameter is not passed, tasks within the last seven days are queried by default. Data within the last 15 days can be queried.
  --enterprise_project_id
    optional    string    query    Enterprise project that the resource belongs to. This parameter is valid only when the enterprise project function is enabled. The value **all** indicates all projects. This parameter is mandatory when you use an IAM user to call this API.
    
    Obtain the enterprise project ID by calling the ListEnterpriseProject API of Enterprise Project Management Service (EPS).
  --page_number
    optional    integer    query    Specifies the number of the page to be queried. The value ranges from 1 to 65,535. Default value: **1**.
  --page_size
    optional    integer    query    Specifies the maximum number of URLs for refreshing or preheating on each page. The value ranges from 1 to 10,000. Default value: **30**. The values of **page_size** and **page_number** must be passed together.
  --status
    optional    string    query    Specifies the URL status. Possible values: **processing**, **succeed**, **failed**, **waiting**, **refreshing**, and **preheating**.
  --url
    optional    string    query    Specifies the URL address.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CDN ShowHistoryTaskDetails/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CDN ShowHistoryTaskDetails/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CDN ShowHistoryTaskDetails/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Specifies the task ID.
  task_type
    string    Task type. Possible values: **refresh** and **preheating**.
  status
    string    Task execution result. Possible values: **task_done** (successful) and **task_inprocess** (processing).
  urls.[N].id
    string    Specifies the URL ID.
  urls.[N].url
    string    Specifies the URL address.
  urls.[N].status
    string    Specifies the URL status. Possible values: **processing**, **succeed**, **failed**, **waiting**, **refreshing**, and **preheating**.
  urls.[N].create_time
    integer    Specifies the time when the URL was created. The value is the number of milliseconds since the UNIX epoch (Jan 1, 1970).
  urls.[N].task_id
    string    Specifies the task ID.
  urls.[N].task_type
    string    Specifies the task type. Possible values: **REFRESH**, **PREHEATING**, and **REFRESH_AFTER_PREHEATING**.
  create_time
    integer    Specifies the time when the task was created.
  processing
    integer    Specifies the number of URLs that are being processed.
  succeed
    integer    Specifies the number of URLs processed.
  failed
    integer    Specifies the number of URLs that failed to be processed.
  total
    integer    Specifies the total number of URLs in historical tasks.
  file_type
    string    File type. Possible values: **file** (default value) and **directory**.
```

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
