# ListResourcePools

Querying the Resource Pool List

- Service: Cloudtest (Cloudtest)
- API Version: v1
- Request: `GET /testexecutor/v4/{{project_id}}/resource-pools`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud Cloudtest ListResourcePools --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    success|error
  result.total
    integer    If the number of start records is greater than the actual total number of records, the value is 0. This parameter is available only for pagination requests.
  result.value.[N].id
    string    Resource pool ID.
  result.value.[N].name
    string    Resource Pool Name
  result.value.[N].type
    string    Resource pool type（VM/DOCKER）
  result.value.[N].selected
    string    Is it selected
  result.value.[N].active_state
    string    Resource pool status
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
        "active_state": "ACTIVE",
        "id": "0eb4f7ed85d84576ad43bcbaabf9fb42",
        "name": "test_pistar",
        "selected": "true",
        "type": "DOCKER"
      }
    ]
  },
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
