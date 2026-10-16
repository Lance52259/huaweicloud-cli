# ShowPermissionItems

Querying the License Control Item List

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /rest/permission/v1/sdk/items`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --filter
    optional    string    query    Filtering conditions
```

## Examples

```bash
hcloud ManageOneOCHCS ShowPermissionItems --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "LDC1MOL08": 1,
  "LDC1OCDL80": 100,
  "LDC1OCL66": 1,
  "LDC1SCL80": 100
}
```

## Common Error Codes

No built-in error code data for this service.
