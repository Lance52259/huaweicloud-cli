# GetCallerIdentity

This API is used to obtain the identity information of a caller (such as a user or agency).

- Service: STS (STS)
- API Version: v1
- Request: `GET /v5/caller-identity`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Security-Token
    optional    string    header    **Definition**:
    **security_token** field of a temporary security credential.
    
    **Constraints**:
    When an API is called using a temporary security credential, the HTTP header **X-Security-Token** must be provided.
    
    **Range**:
    N/A
    
    **Default Value**:
    N/A
```

## Examples

```bash
hcloud STS GetCallerIdentity --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "account_id": "27680d67da6b47eb82d00a1a118be145",
  "principal_id": "user-id",
  "principal_urn": "iam::27680d67da6b47eb82d00a1a118be145:user:user-name"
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
