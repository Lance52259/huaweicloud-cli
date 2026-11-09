# ListTaskAssignCases

Obtaining Details About Test Cases Associated with a Test Suite

- Service: Cloudtest (Cloudtest)
- API Version: v1
- Request: `POST /GT3KServer/v4/{{project_id}}/tasks/{{task_id}}/testcases/batch-query`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --task_id
    required    string    path    Task URI
  --associated_issue
    optional    boolean    body    Is it associated with demand? (null, not limited; false, not associated; true, associated)
  --feature_uri
    optional    string    body    Property Directory URI
  --is_available
    optional    boolean    body    Whether the case is available
  --is_script_exist
    optional    boolean    body    Whether the case script field has a value
  --issue_id
    optional    string    body    Requirement ID
  --key_word
    optional    string    body    keywords
  --owners.[N]
    optional    array<string>    body    Handler Filter Array
  --page_no
    optional    integer    body    Page No.
  --page_size
    optional    integer    body    Number of Pages
  --rank_ids.[N]
    optional    array<integer>    body    Case Level ID Set
  --release_dev
    optional    string    body    Specifies the task version filter criteria, which affects the result query of associated tasks. You can query the latest test case result of the current task version
  --results.[N]
    optional    array<string>    body    Result Filtering
  --select_all_pages
    optional    boolean    body    Do you want to select all pages? (null, not select all; false, not select all; true, select all), which is used for the batch task execution result function. Only the case URI is returned
  --sort_field
    optional    string    body    Sort Field
  --sort_type
    optional    string    body    Sorting Method
  --stage
    optional    integer    body    Phase of a test case in a task
  --status.[N]
    optional    array<string>    body    Status Filtering
  --task_result_uri
    optional    string    body    Test suite result URI
  --version_uri
    optional    string    body    branch/iteration uri
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Cloudtest ListTaskAssignCases --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Cloudtest ListTaskAssignCases --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "associated_issue": true,
    "feature_uri": "004s6kfel2q",
    "is_available": true,
    "is_script_exist": true,
    "issue_id": "Requirement ID",
    "key_word": "Name / Number",
    "owners": [
      {}
    ],
    "page_no": 1,
    "page_size": 15,
    "rank_ids": [
      {}
    ],
    "release_dev": "1",
    "results": [
      {}
    ],
    "select_all_pages": true,
    "sort_field": "creationDate",
    "sort_type": "DESC",
    "stage": 1,
    "status": [
      {}
    ],
    "task_result_uri": "004s6kfel2q",
    "version_uri": "912312pbu6aaf"
  },
  "path": {
    "project_id": "value",
    "task_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Cloudtest ListTaskAssignCases --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    External, success|error; internal, ok|failed
  result.total
    integer    If the number of start records is greater than the total number of records, the value is 0. This parameter is valid only for pagination requests
  result.value.[N].uri
    string    Association URI
  result.value.[N].sort
    integer    Sort Order
  result.value.[N].owner
    string    Owner ID
  result.value.[N].stage
    integer    Test Phase
  result.value.[N].project_uuid
    string    Project ID.
  result.value.[N].task_uri
    string    Task URI
  result.value.[N].update_time
    string    Update Time
  result.value.[N].updator_name
    string    Updated By
  result.value.[N].updator
    string    Updater ID
  result.value.[N].case_uri
    string    Case uri
  result.value.[N].is_available
    integer    Available or not
  result.value.[N].test_case_name
    string    Case Name
  result.value.[N].feature_uri
    string    Case Directory Uri
  result.value.[N].test_case_number
    string    Case No.
  result.value.[N].svn_script_path
    string    Script Path
  result.value.[N].status_code
    string    Statuses
  result.value.[N].status_name
    string    State Name
  result.value.[N].result_code
    string    Result ID
  result.value.[N].result_name
    string    Result Name
  result.value.[N].owner_name
    string    Owner Name
  result.value.[N].execute_latest_time
    string    Latest Execution Time
  result.value.[N].execute_duration
    string    Execution Duration
  result.value.[N].is_keyword
    integer    Key Case
  result.value.[N].net_work_script_name
    string    Script Name
  result.value.[N].rank_id
    integer    Case Level
  result.reason
    string    Business failure message. This parameter is valid only for internal interfaces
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
    "value": [
      {
        "case_uri": "89kjdkfikddkuvy",
        "execute_duration": "100",
        "execute_latest_time": "string",
        "feature_uri": "89kjdkfikddkuvy",
        "is_available": 1,
        "is_keyword": 1,
        "net_work_script_name": "Script Name 01",
        "owner": "j90k05576nb2e",
        "owner_name": "User name 01",
        "project_uuid": "kju8b8990bde515fmj0kg4",
        "rank_id": 2,
        "result_code": "j90k05576nb2e",
        "result_name": "The result",
        "sort": 1,
        "stage": 1,
        "status_code": "Statuses",
        "status_name": "8uh576nb1412e",
        "svn_script_path": "Script Path",
        "task_uri": "awd7j909kmaw00fmghi45j",
        "test_case_name": "Name 01",
        "test_case_number": "NO.01",
        "update_time": "string",
        "updator": "awd54dfgs78th6rig",
        "updator_name": "User name 01",
        "uri": "kiun9511ljlkdsuyd"
      }
    ]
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
