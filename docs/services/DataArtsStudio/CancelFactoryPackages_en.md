# CancelFactoryPackages

This API is used to cancel task packages.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v2/{{project_id}}/factory/release-packages/unpack`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    optional    string    header    Workplace ID
  --package_ids.[N]
    optional    array<string>    body    Publish package ID list information
```

## Examples

1. Run `hcloud DataArtsStudio CancelFactoryPackages --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio CancelFactoryPackages --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "package_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio CancelFactoryPackages --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "DLF.20990",
  "error_msg": "Cannot perform the operation because the release package has been released."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
