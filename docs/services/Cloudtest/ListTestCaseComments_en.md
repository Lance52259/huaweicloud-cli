# ListTestCaseComments

Querying Case Comments

- Service: Cloudtest (Cloudtest)
- API Version: v1
- Request: `GET /GT3KServer/v4/{{project_id}}/testcases/{{testcase_id}}/comments`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --testcase_id
    required    string    path    Case uri
  --page_no
    required    integer    query    Number of Pages
  --page_size
    required    integer    query    Page Size
  --version_uri
    optional    string    query    Branch or test plan URI
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Cloudtest ListTestCaseComments --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Cloudtest ListTestCaseComments --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value",
    "testcase_id": "value"
  },
  "query": {
    "page_no": 1,
    "page_size": 1,
    "version_uri": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Cloudtest ListTestCaseComments --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    External, success|error; internal, ok|failed
  result.total
    integer    If the number of start records is greater than the total number of records, the value is 0. This parameter is valid only for pagination requests.
  result.value.[N].uri
    string    -
  result.value.[N].creator
    string    -
  result.value.[N].comment
    string    -
  result.value.[N].notifier.[N]
    array<string>    -
  result.value.[N].test_case_uri
    string    -
  result.value.[N].create_time
    string    -
  result.value.[N].create_time_timestamp
    integer    Creation Time Timestamp
  result.value.[N].update_time
    string    -
  result.value.[N].update_time_timestamp
    integer    Update Time Timestamp
  result.value.[N].project_uuid
    string    -
  result.value.[N].version_uri
    string    -
  result.value.[N].display_name
    string    -
  result.reason
    string    Business failure message. This parameter is valid only for internal interfaces.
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
        "comment": "string",
        "create_time": "string",
        "create_time_timestamp": 1660617231016,
        "creator": "string",
        "display_name": "string",
        "notifier": [
          "string"
        ],
        "project_uuid": "string",
        "test_case_uri": "string",
        "update_time": "string",
        "update_time_timestamp": 1660617231016,
        "uri": "string",
        "version_uri": "string"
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
