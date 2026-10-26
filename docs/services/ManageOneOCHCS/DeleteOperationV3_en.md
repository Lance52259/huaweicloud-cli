# DeleteOperationV3

API for delete operation V3.

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `DELETE /rest/moautoops/v3/operations/{{operationId}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --operationId
    required    string    path    operation id.
```

## Examples

```bash
hcloud ManageOneOCHCS DeleteOperationV3 --cli-profile=profileName --operationId=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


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
