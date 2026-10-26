# ShowSummary

This API is used to query the total capacity and used capacity of all vaults of a tenant.

- Service: CBR (CBR)
- API Version: v1
- Request: `GET /v3/{{project_id}}/vaults/summary`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud CBR ShowSummary --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  size
    integer    Total capacity
  used_size
    integer    Total used capacity
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "size": 27670,
  "used_size": 43
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
