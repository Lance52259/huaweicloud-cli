# ListTaskTestCases

Querying the Test Task List Associated with a Case

- Service: Cloudtest (Cloudtest)
- API Version: v1
- Request: `POST /GT3KServer/v4/{{project_id}}/testcases/tasks/batch-query`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --end_index
    optional    integer    body    End index
  --iterator_uri
    optional    string    body    Test plan URI
  --key_word
    optional    string    body    keywords
  --page_no
    optional    integer    body    Page No.
  --page_size
    optional    integer    body    Number of pages
  --start_index
    optional    integer    body    Start index
  --test_case_uris.[N]
    optional    array<string>    body    Case URI list
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Cloudtest ListTaskTestCases --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Cloudtest ListTaskTestCases --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "end_index": 10,
    "iterator_uri": "v8010tftbpust",
    "key_word": "key_word",
    "page_no": 1,
    "page_size": 10,
    "start_index": 1,
    "test_case_uris": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Cloudtest ListTaskTestCases --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    External, success|error; internal, ok|failed
  result.total
    integer    If the number of start records is greater than the actual total number of records, the value is 0. This parameter is available only for pagination requests.
  result.value.related_case_uris.[N]
    array<string>    Associated use case uris
  result.value.not_related_case_uris.[N]
    array<string>    Unassociated use case uris
  result.value.case_task_info.[N].test_case_num
    string    Case No.
  result.value.case_task_info.[N].test_case_name
    string    Case Name
  result.value.case_task_info.[N].test_case_uri
    string    Case uri
  result.value.case_task_info.[N].task_uri
    string    Task URI
  result.value.case_task_info.[N].task_name
    string    Task Name
  result.value.case_task_info.[N].task_num
    string    Task No.
  result.value.case_task_info.[N].task_creator
    string    Task Creator
  result.reason
    string    Content of a service failure message. This parameter is available only for internal interfaces.
  result.page_size
    integer    -
  result.page_no
    integer    -
  result.has_more
    boolean    -
  error.code
    string    Error code of a service failure.
  error.reason
    string    Business failure message
  request_id
    string    The value is transferred by the interface invoking party. You are advised to use the UUID to ensure the uniqueness of the request.
  server_address
    string    This attribute is available only for internal interfaces.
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
      "case_task_info": [
        {
          "task_creator": "9952355",
          "task_name": "Task Name",
          "task_num": "Task No.",
          "task_uri": "1airjquib2",
          "test_case_name": "Case Name",
          "test_case_num": "655682",
          "test_case_uri": "1airjquib2"
        }
      ],
      "not_related_case_uris": [
        "1airjquib2"
      ],
      "related_case_uris": [
        "1airjquib2"
      ]
    }
  },
  "server_address": "string",
  "status": "string"
}
```
### Error response example (HTTP 400)

```json
{
  "code": "string",
  "reason": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "code": "string",
  "reason": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "code": "string",
  "reason": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "code": "string",
  "reason": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
