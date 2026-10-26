# SyncResourcesOfResourceView

Synchronized CMDB cross-account resource view.

- Service: COC (COC)
- API Version: v1
- Request: `POST /v1/resource/views/{{id}}/sync`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --id
    required    string    path    view id.
```

## Examples

```bash
hcloud COC SyncResourcesOfResourceView --cli-profile=profileName --id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data
    string    task id.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": "5055ea80-9e3b-45ca-ba3f-b9d0da40998e"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
