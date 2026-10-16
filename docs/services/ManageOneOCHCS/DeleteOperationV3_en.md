# DeleteOperationV3

API for delete operation V3.

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `DELETE /rest/moautoops/v3/operations/{{operationId}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --operationId
    required    string    path    operation id.
```

## Examples

```bash
hcloud ManageOneOCHCS DeleteOperationV3 --cli-profile=profileName --operationId=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": "0",
  "message": null,
  "success": true
}
```

## Common Error Codes

No built-in error code data for this service.
