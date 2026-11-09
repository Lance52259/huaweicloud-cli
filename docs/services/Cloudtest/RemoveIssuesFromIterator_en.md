# RemoveIssuesFromIterator

Removing Requirements from an Iteration

- Service: Cloudtest (Cloudtest)
- API Version: v1
- Request: `DELETE /GT3KServer/v4/{{project_id}}/iterators/{{iterator_id}}/issues`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --iterator_id
    required    string    path    Iteration URI
  --workitem_list.[N].has_child
    required    boolean    body    Sub-requirement
  --workitem_list.[N].is_open
    required    boolean    body    Whether to Expand
  --workitem_list.[N].work_item_id
    required    string    body    Work Item Number
  --is_delete_case
    optional    boolean    body    Whether to delete the case associated with the requirement
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Cloudtest RemoveIssuesFromIterator --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Cloudtest RemoveIssuesFromIterator --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "is_delete_case": true,
    "workitem_list": [
      {
        "has_child": false,
        "is_open": false,
        "work_item_id": "2356888"
      }
    ]
  },
  "path": {
    "iterator_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Cloudtest RemoveIssuesFromIterator --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    External, success|error; internal, ok|failed
  result.value
    string    -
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
    "value": "string"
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
