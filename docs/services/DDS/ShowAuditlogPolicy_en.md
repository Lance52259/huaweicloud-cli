# ShowAuditlogPolicy

This API is used to query the policy for SQL audit logs.

- Service: DDS (DDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/auditlog-policy`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Specifies the language.
  --instance_id
    required    string    path    Specifies the instance ID, which can be obtained by calling the API for querying instances and details. If you do not have an instance, you can call the API used for creating an instance.
```

## Examples

```bash
hcloud DDS ShowAuditlogPolicy --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  keep_days
    integer    Indicates the number of days for storing audit logs. The value is 0 when SQL audit is disabled.
  audit_scope
    string    Indicates the audit scope.
  audit_types.[N]
    array<string>    Indicates the audit type.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "audit_scope": "all",
  "audit_types": [
    "insert",
    "update"
  ],
  "keep_days": 7
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
