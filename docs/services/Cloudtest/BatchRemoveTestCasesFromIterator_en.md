# BatchRemoveTestCasesFromIterator

Removing cases from iterations in batches

- Service: Cloudtest (Cloudtest)
- API Version: v1
- Request: `DELETE /GT3KServer/v4/iterators/{{iterator_id}}/testcases/batch-delete`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --iterator_id
    required    string    path    Iteration URI
  --case_list.[N].id
    optional    string    body    Case ID.
  --case_list.[N].type
    optional    string    body    Case type, corresponding to ServiceType.
  --iterator_uri
    optional    string    body    Iteration Uri
  --project_uuid
    optional    string    body    Project ID.
  --remove_associate_issue
    optional    boolean    body    Whether to remove associated issues
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Cloudtest BatchRemoveTestCasesFromIterator --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Cloudtest BatchRemoveTestCasesFromIterator --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "case_list": [
      {
        "id": "v8010tftcv88v",
        "type": "0"
      }
    ],
    "iterator_uri": "v8010tftcv88v",
    "project_uuid": "ab7e0beacc35468da8e265b43404296e",
    "remove_associate_issue": false
  },
  "path": {
    "iterator_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Cloudtest BatchRemoveTestCasesFromIterator --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    External, success|error; internal, ok|failed
  result.total
    integer    If the number of start records is greater than the actual total number of records, the value is 0. This parameter is available only for pagination requests.
  result.value.id
    string    Operation ID, which consists of projectUuid + - + iteratorUri + - + caseId.
  result.value.name
    string    Operation name.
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
      "id": "ce2c1a8678dd4d59b9e00dee5611cdc8-001tbaq6a32-003tb50sf43......",
      "name": "removeCaseByIdBatchTask"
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
