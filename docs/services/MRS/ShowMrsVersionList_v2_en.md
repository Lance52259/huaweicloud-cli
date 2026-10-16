# ShowMrsVersionList

This API is used to obtain MRS versions.

- Service: MRS (MRS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/metadata/versions`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud MRS ShowMrsVersionList/v2 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
"{\n    \"cluster_versions\": [\n        \"MRS 1.9.2\",\n        \"MRS 3.1.0\",\n        \"MRS 3.1.2-LTS.3\",\n        \"MRS 3.1.5\",\n        \"MRS 3.2.0-LTS.1\"\n    ]\n}"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
