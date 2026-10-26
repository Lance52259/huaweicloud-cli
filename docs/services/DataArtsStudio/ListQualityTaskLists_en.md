# ListQualityTaskLists

This API is used to obtain the list of quality jobs.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v1/{{project_id}}/quality/rules`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --category_id
    optional    integer    query    category id
  --end_time
    optional    string    query    End time (search)
  --limit
    optional    integer    query    Number of records displayed on each page
  --offset
    optional    integer    query    Pagination offset
  --order
    optional    string    query    Sort order
  --page_size
    optional    integer    query    page size
  --result_status
    optional    integer    query    Latest run result. 0: Running; 1: Abnormal; 2: Alert; 3: Normal
  --rule_name
    optional    string    query    rule name
  --schedule_period
    optional    integer    query    schedule period
  --schedule_status
    optional    integer    query    schedule status
  --sort
    optional    string    query    Sort field
  --start
    optional    integer    query    start number
  --start_time
    optional    string    query    Start time (search)
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ListQualityTaskLists --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ListQualityTaskLists --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "category_id": 1,
    "end_time": "value",
    "limit": 1,
    "offset": 1,
    "order": "value",
    "page_size": 1,
    "result_status": 1,
    "rule_name": "value",
    "schedule_period": 1,
    "schedule_status": 1,
    "sort": "value",
    "start": 1,
    "start_time": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ListQualityTaskLists --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  error_code
    string    Error code, for example, **DQC.0000** which indicates that the request was successfully processed
  error_msg
    string    Error message
  data
    object    Returned data
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": [
    {
      "num": 100,
      "page_search_result": [
        {
          "calc_offset_time": "2022-11-17T10:51:59+08:00",
          "create_offset_time": "2022-11-17T10:23:12+08:00",
          "creator": "test-user",
          "db_name": "",
          "dw_name": "",
          "id": "1042745498940891137",
          "modify_offset_time": "2022-11-17T10:23:46+08:00",
          "name": "rule-name",
          "schedule_status": 1
        }
      ]
    }
  ],
  "error_code": "DLG.2722",
  "error_msg": "DQC page query succeeded"
}
```
### Error response example (HTTP 400)

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
