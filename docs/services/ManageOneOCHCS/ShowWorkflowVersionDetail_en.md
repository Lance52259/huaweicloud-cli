# ShowWorkflowVersionDetail

query workflow id and version by user identity

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /rest/moautoops/v1/workflows/{{userIdentity}}/versions`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --userIdentity
    required    string    path    user id.
```

## Examples

```bash
hcloud ManageOneOCHCS ShowWorkflowVersionDetail --cli-profile=profileName --userIdentity=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "details": [
    {
      "id": "0F46116056654CFEB2496AFEC21D1B28",
      "version": 1
    },
    {
      "id": "C5B72D1287354E738EF1F20731CE2A98",
      "version": 2
    },
    {
      "id": "2F2528B6B6404859973BB9E67B724B2A",
      "version": 3
    },
    {
      "id": "25A98D62C29540B4812BF24ED9D3C66B",
      "version": 4
    }
  ],
  "total": 4
}
```

## Common Error Codes

No built-in error code data for this service.
