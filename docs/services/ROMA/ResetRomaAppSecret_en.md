# ResetRomaAppSecret

This API is used to reset an application secret.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/instances/{{instance_id}}/apps/{{app_id}}/secret`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --app_id
    required    string    path    Application ID.
  --instance_id
    required    string    path    Instance ID.
  --secret
    optional    string    body    Application authentication access secret. If this field does not exist or the value is null, a random value is generated.
     - Characters allowed: letters, digits, and the following special characters: ! @#$%+=.-/
     - Complexity: a combination of uppercase letters, lowercase letters, digits, and special characters. Complexity check is not required.
```

## Examples

```bash
hcloud ROMA ResetRomaAppSecret --cli-profile=profileName --project_id=value --app_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Application ID.
  secret
    string    Application authentication access secret. If this field does not exist or the value is null, a random value is generated.
     - Characters allowed: letters, digits, and the following special characters: ! @#$%+=.-/
     - Complexity: a combination of uppercase letters, lowercase letters, digits, and special characters. Complexity check is not required.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": "b2e6b145-4f3f-4a80-aa45-f4b8029f95a3",
  "secret": "JNs1VK3vLdTT9Djd"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "ROMA.00000101",
  "error_details": "some error details here",
  "error_msg": "error summary",
  "request_id": "13760c1fe8655e61209b75665e9bef43"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
