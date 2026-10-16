# ListBridgeVersions

This API is used to query the available ServiceBridge version.

- Service: FunctionGraph (FunctionGraph)
- API Version: v2
- Request: `GET /v2/{{project_id}}/fgs/servicebridge/version`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --type
    required    string    query    ServiceBridge type. The value can be rds, mqs, or cache.
```

## Examples

```bash
hcloud FunctionGraph ListBridgeVersions --cli-profile=profileName --project_id=value --type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  [N].name
    string    Code package name.
  [N].version
    string    Code version.
  [N].code_url
    string    OBS path where the code is stored.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "code_url": "xxx",
    "name": "xxx",
    "version": "xxx"
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
