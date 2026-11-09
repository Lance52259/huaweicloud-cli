# AddIssuesToIterator

Add issues to an iterator

- Service: Cloudtest (Cloudtest)
- API Version: v1
- Request: `POST /v4/{{project_uuid}}/iterators/{{iterator_uri}}/issues`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --iterator_uri
    required    string    path    Iterator URI
  --project_uuid
    required    string    path    Project ID
  --workitem_list.[N].has_child
    required    boolean    body    Sub-requirement
  --workitem_list.[N].is_open
    required    boolean    body    Whether to Expand
  --workitem_list.[N].work_item_id
    required    string    body    Work Item Number
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Cloudtest AddIssuesToIterator --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Cloudtest AddIssuesToIterator --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "workitem_list": [
      {
        "has_child": false,
        "is_open": false,
        "work_item_id": "2356888"
      }
    ]
  },
  "path": {
    "iterator_uri": "value",
    "project_uuid": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Cloudtest AddIssuesToIterator --cli-profile=profileName --cli-jsonInput=request.json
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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
