# RotateAuditLog

Trigger Audit Log Rotation

- Service: RDS (RDS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/auditlog-rotate`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Parameter description:
    
    Request language type.
    
    Constraints:
    
    None.
    
    Value range:
    
    en-us
    zh-cn
    Default value:
    en-us.
  --instance_id
    required    string    path    Parameter description:
    
    Instance ID.
    
    Constraints:
    
    None.
    
    Value range:
    
    None.
    
    Default value:
    
    None.
  --instance_id
    optional    string    body    **Parameter description**:
    
    Instance ID.
    
    **Constraints**:
    
    None.
```

## Examples

```bash
hcloud RDS RotateAuditLog --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "instance_id": "ada13e26fd60414d8d01162a2c14bf21in01"
  }
]
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
