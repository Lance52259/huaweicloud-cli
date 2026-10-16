# BatchCreateCIInstance

Batch create instance data

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `POST /rest/tenant-resource/v1/instances/batch/{{class-name}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --class-name
    required    string    path    resource type
```

## Examples

```bash
hcloud ManageOneOCHCS BatchCreateCIInstance --cli-profile=profileName --class-name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "idList": [
    {
      "id": 118
    },
    {
      "id": 119
    }
  ]
}
```

## Common Error Codes

No built-in error code data for this service.
