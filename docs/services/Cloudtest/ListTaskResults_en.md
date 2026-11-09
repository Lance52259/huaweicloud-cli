# ListTaskResults

Queries the execution history of a test task based on the task URI.

- Service: Cloudtest (Cloudtest)
- API Version: v1
- Request: `GET /v4/{{project_uuid}}/tasks/{{task_uri}}/results`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_uuid
    required    string    path    project id
  --task_uri
    required    string    path    task URI
  --page_no
    required    string    query    page no
  --page_size
    required    string    query    page size
  --iterator_uri
    optional    string    query    test plan id
  --release_dev
    optional    string    query    release dev
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Cloudtest ListTaskResults --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Cloudtest ListTaskResults --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_uuid": "value",
    "task_uri": "value"
  },
  "query": {
    "iterator_uri": "value",
    "page_no": "value",
    "page_size": "value",
    "release_dev": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Cloudtest ListTaskResults --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    success|error
  result.total
    integer    If the number of start records is greater than the actual total number of records, the value is 0. This parameter is available only for pagination requests.
  result.reason
    string    Content of a service failure message. This parameter is available only for internal interfaces.
  result.page_size
    integer    -
  result.page_no
    integer    -
  result.value.[N].uri
    string    RESULT URI
  result.value.[N].name
    string    task name
  result.value.[N].task_uri
    string    task uri
  result.value.[N].description
    string    description
  result.value.[N].owner
    string    owner
  result.value.[N].owner_name
    string    owner name
  result.value.[N].release_dev
    string    Release Version Number
  result.value.[N].version_uri
    string    Branch/Iteration URI
  result.value.[N].creator
    string    Creator Id
  result.value.[N].creator_name
    string    Creator Name
  result.value.[N].create_time
    string    Creation time
  result.value.[N].create_time_timestamp
        Create Timestamp
  result.value.[N].updator
    string    Updated by
  result.value.[N].updator_name
    string    Updated by
  result.value.[N].update_time
    string    Updated by
  result.value.[N].update_time_timestamp
        Update Timestamp
  result.value.[N].start_time
    string    Start Time
  result.value.[N].start_time_timestamp
        Start Timestamp
  result.value.[N].end_time
    string    end time
  result.value.[N].end_time_timestamp
        end timestamp
  result.value.[N].result_code
        result code
  result.value.[N].result_name
    string    result name
  result.value.[N].finish_flg
        Indicates whether the test task is complete. The options are as follows 0 not complete 1 complete.
  result.value.[N].project_uuid
    string    project id
  error.code
    string    Error code of a service failure.
  error.reason
    string    Business failure message
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error": {
    "code": "string",
    "reason": "string"
  },
  "result": {
    "page_no": 0,
    "page_size": 0,
    "reason": "string",
    "total": 0,
    "value": [
      {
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
    ]
  },
  "status": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
