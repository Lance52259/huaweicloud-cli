# DeleteTestReportCustomDetailByUri

Delete the test report customization module.

- Service: Cloudtest (Cloudtest)
- API Version: v1
- Request: `DELETE /v4/{{project_id}}/versions/{{version_uri}}/test-reports/{{report_uri}}/custom-infos/{{custom_info_uri}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --custom_info_uri
    required    string    path    Test Report Customization Module Uri
  --report_uri
    required    string    path    Test Report Uri
  --version_uri
    required    string    path    Plan URI
```

## Examples

```bash
hcloud Cloudtest DeleteTestReportCustomDetailByUri --cli-profile=profileName --project_id=value --custom_info_uri=value --report_uri=value --version_uri=value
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
