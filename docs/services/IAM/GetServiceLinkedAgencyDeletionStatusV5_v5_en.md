# GetServiceLinkedAgencyDeletionStatusV5

This API is used to obtain the deletion status of a service-linked agency.

- Service: IAM (IAM)
- API Version: v5
- Request: `GET /v5/service-linked-agencies/deletion-task/{{deletion_task_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --deletion_task_id
    required    string    path    ID of a deleted task.
```

## Examples

```bash
hcloud IAM GetServiceLinkedAgencyDeletionStatusV5/v5 --cli-profile=profileName --deletion_task_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    Status of a deleted task.
  reason
    string    Cause of the deletion failure.
  agency_usage_list.[N].region
    string    Region name.
  agency_usage_list.[N].resources.[N]
    array<string>    Uniform resource name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "status": "succeeded"
}
```
### Error response example (HTTP 403)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
