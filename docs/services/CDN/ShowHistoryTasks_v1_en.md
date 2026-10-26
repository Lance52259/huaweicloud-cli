# ShowHistoryTasks

This API is used to query cache refreshing and preheating tasks.

- Service: CDN (CDN)
- API Version: v1
- Request: `GET /v1.0/cdn/historytasks`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --end_date
    optional    integer    query    Specifies the query end time. The value is the number of milliseconds since the UNIX epoch (Jan 1, 1970).
  --enterprise_project_id
    optional    string    query    Enterprise project that the resource belongs to. This parameter is valid only when the enterprise project function is enabled. The value **all** indicates all projects. This parameter is mandatory when you use an IAM user to call this API.
    
    Obtain the enterprise project ID by calling the ListEnterpriseProject API of Enterprise Project Management Service (EPS).
  --file_type
    optional    string    query    Specifies the content type. The default value is **file**. Possible values: **file** and **directory**.
  --order_field
    optional    string    query    Field used for sorting. Supported fields include **task_type** (task type), **total** (total number of URLs), **processing** (number of URLs that are being processed), **succeed** (number of successful URLs), **failed** (number of failed URLs), and **create_time** (task creation time). Both **order_field** and **order_type** must be set. Otherwise, the default values **create_time** and **desc** are used.
  --order_type
    optional    string    query    **desc**: descending order; **asc**: ascending order. Default value: **decs**.
  --page_number
    optional    integer    query    Specifies the number of the page to be queried. The value ranges from 1 to 65,535. Default value: **1**.
  --page_size
    optional    integer    query    Specifies the maximum number of records on each page. The value ranges from 1 to 10,000. Default value: **30**. The values of **page_size** and **page_number** must be passed together.
  --start_date
    optional    integer    query    Specifies the query start time. The value is the number of milliseconds since the UNIX epoch (Jan 1, 1970).
  --status
    optional    string    query    Specifies the task status. Possible values:
    **task_inprocess**: The task is being processed.
    **task_done**: The task is completed.
  --task_type
    optional    string    query    Specifies the task type. Possible values: **refresh** and **preheating**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CDN ShowHistoryTasks/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CDN ShowHistoryTasks/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CDN ShowHistoryTasks/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Specifies the total number of tasks.
  tasks.[N].id
    string    Specifies the task ID.
  tasks.[N].task_type
    string    Task type. Possible values: **refresh** and **preheating**.
  tasks.[N].status
    string    Specifies the refreshing task result. Possible values:
    **task_done**: The task is completed.
    **task_inprocess**: The task is being processed.
  tasks.[N].processing
    integer    Specifies the number of URLs that are being processed.
  tasks.[N].succeed
    integer    Specifies the number of URLs processed.
  tasks.[N].failed
    integer    Specifies the number of URLs that failed to be processed.
  tasks.[N].total
    integer    Specifies the total number of URLs in the task.
  tasks.[N].create_time
    integer    Specifies the time when the task was created. The value is the number of milliseconds since the UNIX epoch (Jan 1, 1970).
  tasks.[N].file_type
    string    Specifies the content type. The default value is **file**. Possible values: **file** and **directory**.
```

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
