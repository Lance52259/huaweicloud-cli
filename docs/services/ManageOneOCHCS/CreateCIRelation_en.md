# CreateCIRelation

Create CI relationship data

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `POST /rest/tenant-resource/v1/instances/relations/{{relation-name}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --relation-name
    required    string    path    resource relation name
```

## Examples

```bash
hcloud ManageOneOCHCS CreateCIRelation --cli-profile=profileName --relation-name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Indicates the ID of the CI class, which is unique.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": "string"
}
```

## Common Error Codes

No built-in error code data for this service.
