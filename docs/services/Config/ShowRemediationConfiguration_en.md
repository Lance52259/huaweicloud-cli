# ShowRemediationConfiguration

This API is used to query remediation configurations.

- Service: Config (Config)
- API Version: v1
- Request: `GET /v1/resource-manager/domains/{{domain_id}}/policy-assignments/{{policy_assignment_id}}/remediation-configuration`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    Specifies the domain ID.
  --policy_assignment_id
    required    string    path    Specifies the policy assignment ID.
```

## Examples

```bash
hcloud Config ShowRemediationConfiguration --cli-profile=profileName --domain_id=value --policy_assignment_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "auth_type": "agency",
  "auth_value": "agency_for_remediation",
  "automatic": false,
  "created_at": "2024-01-17T09:39:19Z",
  "created_by": "custom",
  "maximum_attempts": 5,
  "resource_parameter": [
    {
      "resource_id": "file_prefix"
    }
  ],
  "retry_attempt_seconds": 60,
  "static_parameter": [
    {
      "var_key": "kms_id",
      "var_value": "kms12345678"
    }
  ],
  "target_id": "urn:fss:region_id:project_id:function:default:function_name:latest",
  "target_type": "fgs",
  "updated_at": "2024-01-17T09:39:19Z"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
