# DeleteRule

This API is used to delete a permission policy.

- Service: UCS (UCS)
- API Version: v1
- Request: `DELETE /v1/permissions/rules/{{ruleid}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --ruleid
    required    string    path    Permission policy ID
```

## Examples

```bash
hcloud UCS DeleteRule --cli-profile=profileName --ruleid=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
