# ShowApiVersionInfo

This API is used to query a specified API version.

- Service: UGO (UGO)
- API Version: v1
- Request: `GET /{{api_version}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --api_version
    required    string    path    API version to be queried.
```

## Examples

```bash
hcloud UGO ShowApiVersionInfo --cli-profile=profileName --api_version=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Version ID.
  links
    string    URL for displaying version information.
  version
    string    API microversion information.
  status
    string    Version status.
  updated
    string    Version update time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": "v1",
  "links": "",
  "status": "CURRENT",
  "updated": "2021-05-24T05:44:04Z",
  "version": ""
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
