# SetTaskResult

Set test suite results

- Service: Cloudtest (Cloudtest)
- API Version: v1
- Request: `POST /v4/{{project_uuid}}/tasks/{{task_uri}}/results`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_uuid
    required    string    path    project id
  --task_uri
    required    string    path    task uri
  --description
    optional    string    body    description
  --release_dev
    optional    string    body    Release version number
  --result_code
    optional    string    body    result code
  --status_code
    optional    string    body    status code
  --test_result_uri
    optional    string    body    test result uri
  --version_uri
    optional    string    body    branch/iterator uri
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Cloudtest SetTaskResult --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Cloudtest SetTaskResult --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "description",
    "release_dev": "version01",
    "result_code": "1",
    "status_code": "1",
    "test_result_uri": "4sdawdfsd82e",
    "version_uri": "4123123sfsd82e"
  },
  "path": {
    "project_uuid": "value",
    "task_uri": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Cloudtest SetTaskResult --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    success|error;
  result.total
    integer    Number of all records that meet the criteria
  result.value.uri
    string    RESULT URI
  result.value.name
    string    task name
  result.value.task_uri
    string    task uri
  result.value.description
    string    description
  result.value.owner
    string    owner
  result.value.owner_name
    string    owner name
  result.value.release_dev
    string    Release Version Number
  result.value.version_uri
    string    Branch/Iteration URI
  result.value.creator
    string    Creator Id
  result.value.creator_name
    string    Creator Name
  result.value.create_time
    string    Creation time
  result.value.create_time_timestamp
        Create Timestamp
  result.value.updator
    string    Updated by
  result.value.updator_name
    string    Updated by
  result.value.update_time
    string    Updated by
  result.value.update_time_timestamp
        Update Timestamp
  result.value.start_time
    string    Start Time
  result.value.start_time_timestamp
        Start Timestamp
  result.value.end_time
    string    end time
  result.value.end_time_timestamp
        end timestamp
  result.value.result_code
        result code
  result.value.result_name
    string    result name
  result.value.finish_flg
        Indicates whether the test task is complete. The options are as follows 0 not complete 1 complete.
  result.value.project_uuid
    string    project id
  result.reason
    string    Error message
  result.page_size
    integer    page size
  result.page_no
    integer    page number
  result.has_more
    boolean    has more
  error.code
    string    Error code of a service failure.
  error.reason
    string    Business failure message
  request_id
    string    Provided by the interface caller. It is recommended to use UUID to ensure the uniqueness of the request.
  server_address
    string    server address
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error": {
    "code": "string",
    "reason": "string"
  },
  "request_id": "string",
  "result": {
    "has_more": true,
    "page_no": 0,
    "page_size": 0,
    "reason": "string",
    "total": 0,
    "value": {
      "create_time": "2021-01-01T00:00:00Z",
      "create_time_timestamp": 1660617231016,
      "creator": "b088303066476b9eaefdb44aa23bca",
      "creator_name": "b088303066476b9eaefdb44aa23bca",
      "description": "description",
      "end_time": "2021-01-01T00:00:00Z",
      "end_time_timestamp": 1660617231016,
      "finish_flg": 1,
      "name": "task name",
      "owner": "owner",
      "owner_name": "owner name",
      "project_uuid": "klasier2dfj3qaw4jedfts",
      "release_dev": "Release Version Number",
      "result_code": 1,
      "result_name": "success",
      "start_time": "2021-01-01T00:00:00Z",
      "start_time_timestamp": 1660617231016,
      "task_uri": "001s16gt6q5",
      "update_time": "b088303066476b9eaefdb44aa23bca",
      "update_time_timestamp": 1660617231016,
      "updator": "Updated by",
      "updator_name": "b088303066476b9eaefdb44aa23bca",
      "uri": "001s91rs7kr",
      "version_uri": "b9eaw1es2fdb12"
    }
  },
  "server_address": "string",
  "status": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
