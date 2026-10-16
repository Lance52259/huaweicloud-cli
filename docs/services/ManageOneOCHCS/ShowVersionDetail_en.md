# ShowVersionDetail

query operation id and version by user identity

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /rest/moautoops/v1/operations/{{userIdentity}}/versions`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --userIdentity
    required    string    path    user identity.
```

## Examples

```bash
hcloud ManageOneOCHCS ShowVersionDetail --cli-profile=profileName --userIdentity=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  details
    array    Indicates the returned id and version.
  details.id
    string    id.
  details.version
    integer    version.
  total
    integer    Indicates the total size of returned data.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "details": [
    {
      "id": "string",
      "version": 0
    }
  ],
  "total": 0
}
```

## Common Error Codes

No built-in error code data for this service.
