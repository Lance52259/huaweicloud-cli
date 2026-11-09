# DeleteServiceLinkedAgencyV5

This API is used to delete a service-linked agency.

- Service: IAM (IAM)
- API Version: v5
- Request: `DELETE /v5/service-linked-agencies/{{agency_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --agency_id
    required    string    path    Agency or trust agency ID. The value contains 1 to 64 characters, including only letters, digits, and hyphens (-).
```

## Examples

```bash
hcloud IAM DeleteServiceLinkedAgencyV5/v5 --cli-profile=profileName --agency_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  deletion_task_id
    string    ID of a deleted task.
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "deletion_task_id": "task"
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
### Error response example (HTTP 409)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
